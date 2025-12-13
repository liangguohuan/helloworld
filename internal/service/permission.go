package service

import (
	"context"
	"fmt"
	"strings"

	pb "helloworld/api/auth/v1"
	"helloworld/internal/biz"

	"github.com/go-kratos/kratos/v2/errors"
)

type PermissionService struct {
	pb.UnimplementedPermissionServer
	uc     *biz.CasbinUsecase
	roleUc *biz.RoleUsecase
}

func NewPermissionService(uc *biz.CasbinUsecase, roleUc *biz.RoleUsecase) *PermissionService {
	return &PermissionService{
		uc:     uc,
		roleUc: roleUc,
	}
}

func (s *PermissionService) AddRoleForUser(ctx context.Context, req *pb.AddRoleForUserRequest) (*pb.AddRoleForUserReply, error) {
	if err := biz.ValidatePolicyItem(req.UserId, biz.TypeSubject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.Role, biz.TypeObject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	success, err := s.uc.AddRoleForUser(ctx, req.UserId, req.Role)
	if err != nil {
		return nil, errors.InternalServer("ADD_ROLE_FAILED", err.Error())
	}
	if !success {
		return nil, errors.Conflict("ROLE_ALREADY_EXISTS", "role already assigned to user")
	}
	return &pb.AddRoleForUserReply{Success: success}, nil
}

func (s *PermissionService) DeleteRoleForUser(ctx context.Context, req *pb.DeleteRoleForUserRequest) (*pb.DeleteRoleForUserReply, error) {
	if err := biz.ValidatePolicyItem(req.UserId, biz.TypeSubject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.Role, biz.TypeObject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	success, err := s.uc.DeleteRoleForUser(ctx, req.UserId, req.Role)
	if err != nil {
		return nil, errors.InternalServer("DELETE_ROLE_FAILED", err.Error())
	}
	if !success {
		return nil, errors.NotFound("ROLE_NOT_FOUND", "role assignment not found")
	}
	return &pb.DeleteRoleForUserReply{Success: success}, nil
}

func (s *PermissionService) GetRolesForUser(ctx context.Context, req *pb.GetRolesForUserRequest) (*pb.GetRolesForUserReply, error) {
	roles, err := s.uc.GetRolesForUser(ctx, req.UserId)
	if err != nil {
		return nil, errors.InternalServer("GET_ROLES_FAILED", err.Error())
	}
	return &pb.GetRolesForUserReply{Roles: roles}, nil
}

func (s *PermissionService) AddPolicy(ctx context.Context, req *pb.AddPolicyRequest) (*pb.AddPolicyReply, error) {
	if err := biz.ValidatePolicyItem(req.Subject, biz.TypeSubject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.Object, biz.TypeObject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.Action, biz.TypeAction); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	success, err := s.uc.AddPolicy(ctx, req.Subject, req.Object, req.Action)
	if err != nil {
		return nil, errors.InternalServer("ADD_POLICY_FAILED", err.Error())
	}
	if !success {
		return nil, errors.Conflict("POLICY_ALREADY_EXISTS", "policy rule already exists")
	}
	return &pb.AddPolicyReply{Success: success}, nil
}

func (s *PermissionService) DeletePolicy(ctx context.Context, req *pb.DeletePolicyRequest) (*pb.DeletePolicyReply, error) {
	if err := biz.ValidatePolicyItem(req.Subject, biz.TypeSubject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.Object, biz.TypeObject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.Action, biz.TypeAction); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	success, err := s.uc.DeletePolicy(ctx, req.Subject, req.Object, req.Action)
	if err != nil {
		return nil, errors.InternalServer("DELETE_POLICY_FAILED", err.Error())
	}
	if !success {
		return nil, errors.NotFound("POLICY_NOT_FOUND", "policy rule not found")
	}
	return &pb.DeletePolicyReply{Success: success}, nil
}

func (s *PermissionService) GetPolicies(ctx context.Context, req *pb.GetPoliciesRequest) (*pb.GetPoliciesReply, error) {
	policies, _, err := s.uc.GetPolicy(ctx, req.Page, req.PageSize)
	if err != nil {
		return nil, errors.InternalServer("GET_POLICIES_FAILED", err.Error())
	}

	var result []*pb.PolicyRule
	searchLower := ""
	if req.Search != "" {
		searchLower = strings.ToLower(req.Search)
	}

	for _, policy := range policies {
		if len(policy) >= 3 {
			// Apply search filter if provided (searches subject, object, or action)
			if searchLower != "" {
				subject := strings.ToLower(policy[0])
				object := strings.ToLower(policy[1])
				action := strings.ToLower(policy[2])

				if !strings.Contains(subject, searchLower) &&
					!strings.Contains(object, searchLower) &&
					!strings.Contains(action, searchLower) {
					continue
				}
			}

			result = append(result, &pb.PolicyRule{
				Subject: policy[0],
				Object:  policy[1],
				Action:  policy[2],
			})
		}
	}

	return &pb.GetPoliciesReply{
		Policies: result,
		Total:    int32(len(result)), // Update total to reflect filtered count
	}, nil
}

func (s *PermissionService) ReloadPolicy(ctx context.Context, req *pb.ReloadPolicyRequest) (*pb.ReloadPolicyReply, error) {
	fmt.Println("DEBUG: ReloadPolicy called")
	err := s.uc.ReloadPolicy(ctx)
	if err != nil {
		fmt.Printf("DEBUG: ReloadPolicy failed: %v\n", err)
		return nil, errors.InternalServer("RELOAD_POLICY_FAILED", err.Error())
	}
	fmt.Println("DEBUG: ReloadPolicy success")
	return &pb.ReloadPolicyReply{Success: true}, nil
}

func (s *PermissionService) UpdatePolicy(ctx context.Context, req *pb.UpdatePolicyRequest) (*pb.UpdatePolicyReply, error) {
	// Validate Old Policy
	if err := biz.ValidatePolicyItem(req.OldSubject, biz.TypeSubject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.OldObject, biz.TypeObject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.OldAction, biz.TypeAction); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	// Validate New Policy
	if err := biz.ValidatePolicyItem(req.NewSubject, biz.TypeSubject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.NewObject, biz.TypeObject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.NewAction, biz.TypeAction); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	success, err := s.uc.UpdatePolicy(ctx, req.OldSubject, req.OldObject, req.OldAction, req.NewSubject, req.NewObject, req.NewAction)
	if err != nil {
		return nil, errors.InternalServer("UPDATE_POLICY_FAILED", err.Error())
	}
	if !success {
		return nil, errors.NotFound("POLICY_NOT_FOUND", "old policy rule not found")
	}
	return &pb.UpdatePolicyReply{Success: success}, nil
}

func (s *PermissionService) ListRoles(ctx context.Context, req *pb.ListRolesRequest) (*pb.ListRolesReply, error) {
	roles, total, err := s.roleUc.List(ctx, &biz.ListRoleParams{
		Page:     int(req.Page),
		PageSize: int(req.PageSize),
		Search:   req.Search,
	})
	if err != nil {
		return nil, err
	}
	list := make([]*pb.RoleInfo, 0)
	for _, v := range roles {
		list = append(list, &pb.RoleInfo{
			Id:          int32(v.ID),
			Name:        v.Name,
			Description: v.Description,
			CreatedAt:   v.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   v.UpdatedAt.Format("2006-01-02 15:04:05"),
		})
	}
	return &pb.ListRolesReply{
		Roles: list,
		Total: int32(total),
	}, nil
}

func (s *PermissionService) CreateRole(ctx context.Context, req *pb.CreateRoleRequest) (*pb.CreateRoleReply, error) {
	role, err := s.roleUc.Create(ctx, &biz.Role{
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}
	return &pb.CreateRoleReply{
		Role: &pb.RoleInfo{
			Id:          int32(role.ID),
			Name:        role.Name,
			Description: role.Description,
			CreatedAt:   role.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   role.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}

func (s *PermissionService) UpdateRole(ctx context.Context, req *pb.UpdateRoleRequest) (*pb.UpdateRoleReply, error) {
	role, err := s.roleUc.Update(ctx, &biz.Role{
		ID:          int64(req.Id),
		Name:        req.Name,
		Description: req.Description,
	})
	if err != nil {
		return nil, err
	}
	return &pb.UpdateRoleReply{
		Role: &pb.RoleInfo{
			Id:          int32(role.ID),
			Name:        role.Name,
			Description: role.Description,
			CreatedAt:   role.CreatedAt.Format("2006-01-02 15:04:05"),
			UpdatedAt:   role.UpdatedAt.Format("2006-01-02 15:04:05"),
		},
	}, nil
}

func (s *PermissionService) DeleteRole(ctx context.Context, req *pb.DeleteRoleRequest) (*pb.DeleteRoleReply, error) {
	err := s.roleUc.Delete(ctx, int64(req.Id))
	if err != nil {
		return nil, err
	}
	return &pb.DeleteRoleReply{Success: true}, nil
}
