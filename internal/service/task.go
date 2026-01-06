package service

import (
	"encoding/json"
	"fmt"
	nethttp "net/http"
	"strings"

	"helloworld/internal/conf"
	"helloworld/internal/job"

	"github.com/go-kratos/kratos/v2/log"
	kratoshttp "github.com/go-kratos/kratos/v2/transport/http"
	"github.com/hibiken/asynq"
	"github.com/hibiken/asynqmon"
)

type TaskService struct {
	asynq     *asynq.Client
	inspector *asynq.Inspector
	conf      *conf.Asynq
	log       *log.Helper
}

func NewTaskService(asynqClient *asynq.Client, inspector *asynq.Inspector, c *conf.Asynq, logger log.Logger) *TaskService {
	return &TaskService{
		asynq:     asynqClient,
		inspector: inspector,
		conf:      c,
		log:       log.NewHelper(logger),
	}
}

// EnqueueTask enqueues a task with default options from config, merged with passed options.
func (s *TaskService) EnqueueTask(task *asynq.Task, opts ...asynq.Option) (*asynq.TaskInfo, error) {
	var options []asynq.Option

	// Apply defaults from config
	if s.conf != nil {
		if s.conf.Retention != nil {
			options = append(options, asynq.Retention(s.conf.Retention.AsDuration()))
		}
		if s.conf.MaxRetry > 0 {
			options = append(options, asynq.MaxRetry(int(s.conf.MaxRetry)))
		}
		if s.conf.Timeout != nil {
			options = append(options, asynq.Timeout(s.conf.Timeout.AsDuration()))
		}
	}

	// Append passed options (they override defaults if Asynq handles order correctly,
	// checking Asynq docs/source: newer options usually override or persist.
	// Asynq processTaskOptions iterates and last one wins for scalar values)
	options = append(options, opts...)

	return s.asynq.Enqueue(task, options...)
}

func (s *TaskService) TriggerDefaultTask(w nethttp.ResponseWriter, r *nethttp.Request) {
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
	info, err := s.EnqueueTask(task)
	if err != nil {
		s.log.Errorf("failed to enqueue task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	s.log.Infof("enqueued task: id=%s queue=%s", info.ID, info.Queue)
	w.WriteHeader(nethttp.StatusOK)
	w.Write([]byte(fmt.Sprintf("Task enqueued: %s", info.ID)))
}

func (s *TaskService) TriggerCriticalTask(w nethttp.ResponseWriter, r *nethttp.Request) {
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
	info, err := s.EnqueueTask(task, asynq.Queue("critical"))
	if err != nil {
		s.log.Errorf("failed to enqueue task: %v", err)
		nethttp.Error(w, err.Error(), nethttp.StatusInternalServerError)
		return
	}
	s.log.Infof("enqueued critical task: id=%s queue=%s", info.ID, info.Queue)
	w.WriteHeader(nethttp.StatusOK)
	w.Write([]byte(fmt.Sprintf("Critical task enqueued: %s", info.ID)))
}

func (s *TaskService) TriggerLowTask(w nethttp.ResponseWriter, r *nethttp.Request) {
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
	info, err := s.EnqueueTask(task, asynq.Queue("low"))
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

func (s *TaskService) SearchAsynqTasks(w nethttp.ResponseWriter, r *nethttp.Request) {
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

func RegisterTaskHTTPServer(s *kratoshttp.Server, srv *TaskService, redisAddr string) {
	s.HandleFunc("/asynq/trigger", srv.TriggerDefaultTask)
	s.HandleFunc("/asynq/critical", srv.TriggerCriticalTask)
	s.HandleFunc("/asynq/low", srv.TriggerLowTask)
	s.HandleFunc("/asynq/search", srv.SearchAsynqTasks)
	s.HandleFunc("/asynq/search_ui", func(w nethttp.ResponseWriter, r *nethttp.Request) {
		nethttp.ServeFile(w, r, "web/asynq_search.html")
	})

	// Register Asynqmon UI
	h := asynqmon.New(asynqmon.Options{
		RootPath: "/asynqmon",
		RedisConnOpt: asynq.RedisClientOpt{
			Addr: redisAddr,
		},
		PayloadFormatter: asynqmon.PayloadFormatterFunc(func(taskType string, payload []byte) string {
			return string(payload)
		}),
	})
	s.HandlePrefix("/asynqmon/", h)
}
