package service

import (
	"context"
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"strings"
	"time"

	pb "helloworld/api/auth/v1"
	"helloworld/internal/biz"
	"helloworld/internal/data/ent"
	"helloworld/internal/pkg/excel"

	"helloworld/internal/job"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
	"github.com/hibiken/asynq"
)

type UserService struct {
	pb.UnimplementedUserServer

	uc        *biz.UserUsecase
	casbinUc  *biz.CasbinUsecase
	asynq     *asynq.Client
	inspector *asynq.Inspector
	log       *log.Helper
}

func NewUserService(uc *biz.UserUsecase, casbinUc *biz.CasbinUsecase, asynqClient *asynq.Client, inspector *asynq.Inspector, logger log.Logger) *UserService {
	return &UserService{
		uc:        uc,
		casbinUc:  casbinUc,
		asynq:     asynqClient,
		inspector: inspector,
		log:       log.NewHelper(logger),
	}
}

func (s *UserService) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserReply, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.BadRequest("INVALID_ARGUMENT", err.Error())
	}
	u := &biz.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
	}
	res, err := s.uc.Create(ctx, u)
	if err != nil {
		return nil, err
	}
	var phone string
	if res.Phone != nil {
		phone = *res.Phone
	}
	return &pb.CreateUserReply{
		User: &pb.UserInfo{
			Id:        res.ID,
			Name:      res.Name,
			Email:     res.Email,
			Phone:     phone,
			CreatedAt: res.CreatedAt.Format(time.RFC3339),
			UpdatedAt: res.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}
func (s *UserService) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*pb.UpdateUserReply, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.BadRequest("INVALID_ARGUMENT", err.Error())
	}
	u := &biz.User{
		ID:    req.Id,
		Name:  req.Name,
		Email: req.Email,
	}
	res, err := s.uc.Update(ctx, u)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("USER_NOT_FOUND", "user not found")
		}
		return nil, err
	}
	var phone string
	if res.Phone != nil {
		phone = *res.Phone
	}
	return &pb.UpdateUserReply{
		User: &pb.UserInfo{
			Id:        res.ID,
			Name:      res.Name,
			Email:     res.Email,
			Phone:     phone,
			CreatedAt: res.CreatedAt.Format(time.RFC3339),
			UpdatedAt: res.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}
func (s *UserService) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*pb.DeleteUserReply, error) {
	err := s.uc.Delete(ctx, req.Id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("USER_NOT_FOUND", "user not found")
		}
		return nil, err
	}
	return &pb.DeleteUserReply{}, nil
}
func (s *UserService) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.GetUserReply, error) {
	u, err := s.uc.Get(ctx, req.Id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("USER_NOT_FOUND", "user not found")
		}
		return nil, err
	}
	var phone string
	if u.Phone != nil {
		phone = *u.Phone
	}

	// Get user roles
	roles, err := s.casbinUc.GetRolesForUser(ctx, fmt.Sprintf("%d", u.ID))
	if err != nil {
		s.log.Errorf("Failed to get roles for user %d: %v", u.ID, err)
		// Continue without roles rather than failing the request
		roles = []string{}
	}

	return &pb.GetUserReply{
		User: &pb.UserInfo{
			Id:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			Phone:     phone,
			CreatedAt: u.CreatedAt.Format(time.RFC3339),
			UpdatedAt: u.UpdatedAt.Format(time.RFC3339),
			Roles:     roles,
		},
	}, nil
}

func (s *UserService) ListUser(ctx context.Context, req *pb.ListUserRequest) (*pb.ListUserReply, error) {
	params := &biz.ListUserParams{
		ListParams: biz.ListParams{
			Page:     req.Page,
			PageSize: req.PageSize,
		},
		Name: req.Name,
	}
	params.SetDefaults()
	users, total, err := s.uc.List(ctx, params)
	if err != nil {
		return nil, err
	}

	// Prepare user IDs for batch role fetching
	userIDs := make([]string, 0, len(users))
	for _, u := range users {
		userIDs = append(userIDs, fmt.Sprintf("%d", u.ID))
	}

	// Batch get roles for all users
	rolesMap := make(map[string][]string)
	if len(userIDs) > 0 {
		var err error
		rolesMap, err = s.casbinUc.GetRolesForUsers(ctx, userIDs)
		if err != nil {
			s.log.Errorf("Failed to get roles for users: %v", err)
			// Continue without roles rather than failing the request
		}
	}

	results := make([]*pb.UserInfo, 0, len(users))
	for _, u := range users {
		var phone string
		if u.Phone != nil {
			phone = *u.Phone
		}

		userIDStr := fmt.Sprintf("%d", u.ID)
		var roles []string
		if r, ok := rolesMap[userIDStr]; ok {
			roles = r
		}

		results = append(results, &pb.UserInfo{
			Id:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			Phone:     phone,
			CreatedAt: u.CreatedAt.Format(time.RFC3339),
			UpdatedAt: u.UpdatedAt.Format(time.RFC3339),
			Roles:     roles,
		})
	}
	return &pb.ListUserReply{
		Results: results,
		Total:   total,
	}, nil
}

func (s *UserService) Login(ctx context.Context, req *pb.LoginRequest) (*pb.LoginReply, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.BadRequest("INVALID_ARGUMENT", err.Error())
	}
	token, err := s.uc.Login(ctx, req.Email, req.Password)
	if err != nil {
		return nil, err
	}
	return &pb.LoginReply{
		Token: token,
	}, nil
}

func (s *UserService) ExportUsers(w nethttp.ResponseWriter, r *nethttp.Request) {
	ctx := r.Context()
	params := &biz.ListUserParams{
		ListParams: biz.ListParams{
			Page:     1,
			PageSize: 10000, // Export a large number of users
		},
	}
	params.SetDefaults()
	users, _, err := s.uc.List(ctx, params)
	if err != nil {
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}

	headers := []string{"ID", "Name", "Email", "Phone", "Created At", "Updated At"}
	data := make([][]any, 0, len(users))
	for _, u := range users {
		var phone string
		if u.Phone != nil {
			phone = *u.Phone
		}
		data = append(data, []any{
			u.ID,
			u.Name,
			u.Email,
			phone,
			u.CreatedAt.Format(time.RFC3339),
			u.UpdatedAt.Format(time.RFC3339),
		})
	}

	err = excel.ExportExcel(w, "users.xlsx", "Users", headers, data)
	if err != nil {
		s.log.Errorf("failed to export users to excel: %v", err)
	}
}

func (s *UserService) TriggerDefaultTask(w nethttp.ResponseWriter, r *nethttp.Request) {
	tags := r.URL.Query().Get("tags")
	var tagList []string
	if tags != "" {
		for _, t := range strings.Split(tags, ",") {
			tagList = append(tagList, strings.TrimSpace(t))
		}
	} else {
		tagList = []string{"user", "demo"}
	}

	task, err := job.NewDefaultTask(1, "Hello from Asynq!", tagList...)
	if err != nil {
		s.log.Errorf("failed to create task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	info, err := s.asynq.Enqueue(task, asynq.Retention(24*time.Hour))
	if err != nil {
		s.log.Errorf("failed to enqueue task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	s.log.Infof("enqueued task: id=%s queue=%s", info.ID, info.Queue)
	w.WriteHeader(nethttp.StatusOK)
	w.Write([]byte(fmt.Sprintf("Task enqueued: %s", info.ID)))
}

func (s *UserService) TriggerCriticalTask(w nethttp.ResponseWriter, r *nethttp.Request) {
	tags := r.URL.Query().Get("tags")
	var tagList []string
	if tags != "" {
		for _, t := range strings.Split(tags, ",") {
			tagList = append(tagList, strings.TrimSpace(t))
		}
	} else {
		tagList = []string{"user", "urgent"}
	}

	task, err := job.NewCriticalTask(1, "Critical Task", tagList...)
	if err != nil {
		s.log.Errorf("failed to create task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	// Specify the queue explicitly
	info, err := s.asynq.Enqueue(task, asynq.Queue("critical"), asynq.Retention(24*time.Hour))
	if err != nil {
		s.log.Errorf("failed to enqueue task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	s.log.Infof("enqueued critical task: id=%s queue=%s", info.ID, info.Queue)
	w.WriteHeader(nethttp.StatusOK)
	w.Write([]byte(fmt.Sprintf("Critical task enqueued: %s", info.ID)))
}

func (s *UserService) TriggerLowTask(w nethttp.ResponseWriter, r *nethttp.Request) {
	tags := r.URL.Query().Get("tags")
	var tagList []string
	if tags != "" {
		for _, t := range strings.Split(tags, ",") {
			tagList = append(tagList, strings.TrimSpace(t))
		}
	} else {
		tagList = []string{"user", "low-priority"}
	}

	task, err := job.NewLowTask(1, "Low Task", tagList...)
	if err != nil {
		s.log.Errorf("failed to create task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	// Specify the queue explicitly
	info, err := s.asynq.Enqueue(task, asynq.Queue("low"), asynq.Retention(24*time.Hour))
	if err != nil {
		s.log.Errorf("failed to enqueue task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	s.log.Infof("enqueued low task: id=%s queue=%s", info.ID, info.Queue)
	w.WriteHeader(nethttp.StatusOK)
	w.Write([]byte(fmt.Sprintf("Low task enqueued: %s", info.ID)))
}

type TaskSearchMatch struct {
	ID    string   `json:"id"`
	Type  string   `json:"type"`
	Queue string   `json:"queue"`
	State string   `json:"state"`
	Tags  []string `json:"tags"`
}

func (s *UserService) SearchAsynqTasks(w nethttp.ResponseWriter, r *nethttp.Request) {
	tag := r.URL.Query().Get("tag")
	if tag == "" {
		nethttp.Error(w, "tag query parameter is required", nethttp.StatusBadRequest)
		return
	}

	queues, err := s.inspector.Queues()
	if err != nil {
		s.log.Errorf("failed to get queues: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}

	var matches []TaskSearchMatch
	// For simplicity, we search Active, Pending, Scheduled, Retry, Archived and Completed tasks.
	// This can be heavy on a large system, but asynq inspector provides these methods.
	for _, q := range queues {
		// Search in different states. We'll check Pending and Completed as examples.
		states := []struct {
			name string
			list func(string, ...asynq.ListOption) ([]*asynq.TaskInfo, error)
		}{
			{"Pending", s.inspector.ListPendingTasks},
			{"Active", s.inspector.ListActiveTasks},
			{"Scheduled", s.inspector.ListScheduledTasks},
			{"Retry", s.inspector.ListRetryTasks},
			{"Archived", s.inspector.ListArchivedTasks},
			{"Completed", s.inspector.ListCompletedTasks},
		}

		for _, st := range states {
			// Get first 100 tasks for each state to avoid excessive load in this sample.
			tasks, err := st.list(q, asynq.PageSize(100))
			if err != nil {
				s.log.Errorf("failed to list %s tasks for queue %s: %v", st.name, q, err)
				continue
			}

			for _, t := range tasks {
				var p job.DefaultTaskPayload
				if err := json.Unmarshal(t.Payload, &p); err != nil {
					continue
				}
				for _, ttag := range p.Tags {
					if ttag == tag {
						matches = append(matches, TaskSearchMatch{
							ID:    t.ID,
							Type:  t.Type,
							Queue: t.Queue,
							State: t.State.String(),
							Tags:  p.Tags,
						})
						break
					}
				}
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(matches)
}
