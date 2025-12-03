package service

import (
	"context"

	pb "helloworld/api/user/v1"
	"helloworld/app/user/internal/biz"

	"github.com/go-kratos/kratos/v2/errors"
)

type PermissionService struct {
	pb.UnimplementedPermissionServer
	uc *biz.CasbinUsecase
}

func NewPermissionService(uc *biz.CasbinUsecase) *PermissionService {
	return &PermissionService{uc: uc}
}

func (s *PermissionService) AddRoleForUser(ctx context.Context, req *pb.AddRoleForUserRequest) (*pb.AddRoleForUserReply, error) {
	if err := biz.ValidatePolicyItem(req.UserId, biz.TypeSubject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	if err := biz.ValidatePolicyItem(req.Role, biz.TypeObject); err != nil {
		return nil, errors.BadRequest("INVALID_INPUT", err.Error())
	}
	success, err := s.uc.AddRoleForUser(req.UserId, req.Role)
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
	success, err := s.uc.DeleteRoleForUser(req.UserId, req.Role)
	if err != nil {
		return nil, errors.InternalServer("DELETE_ROLE_FAILED", err.Error())
	}
	if !success {
		return nil, errors.NotFound("ROLE_NOT_FOUND", "role assignment not found")
	}
	return &pb.DeleteRoleForUserReply{Success: success}, nil
}

func (s *PermissionService) GetRolesForUser(ctx context.Context, req *pb.GetRolesForUserRequest) (*pb.GetRolesForUserReply, error) {
	roles, err := s.uc.GetRolesForUser(req.UserId)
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
	success, err := s.uc.AddPolicy(req.Subject, req.Object, req.Action)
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
	success, err := s.uc.DeletePolicy(req.Subject, req.Object, req.Action)
	if err != nil {
		return nil, errors.InternalServer("DELETE_POLICY_FAILED", err.Error())
	}
	if !success {
		return nil, errors.NotFound("POLICY_NOT_FOUND", "policy rule not found")
	}
	return &pb.DeletePolicyReply{Success: success}, nil
}

func (s *PermissionService) GetPolicies(ctx context.Context, req *pb.GetPoliciesRequest) (*pb.GetPoliciesReply, error) {
	policies, total, err := s.uc.GetPolicy(req.Page, req.PageSize)
	if err != nil {
		return nil, errors.InternalServer("GET_POLICIES_FAILED", err.Error())
	}
	var result []*pb.PolicyRule
	for _, policy := range policies {
		if len(policy) >= 3 {
			result = append(result, &pb.PolicyRule{
				Subject: policy[0],
				Object:  policy[1],
				Action:  policy[2],
			})
		}
	}
	return &pb.GetPoliciesReply{
		Policies: result,
		Total:    total,
	}, nil
}

func (s *PermissionService) ReloadPolicy(ctx context.Context, req *pb.ReloadPolicyRequest) (*pb.ReloadPolicyReply, error) {
	err := s.uc.ReloadPolicy()
	if err != nil {
		return nil, errors.InternalServer("RELOAD_POLICY_FAILED", err.Error())
	}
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
	success, err := s.uc.UpdatePolicy(req.OldSubject, req.OldObject, req.OldAction, req.NewSubject, req.NewObject, req.NewAction)
	if err != nil {
		return nil, errors.InternalServer("UPDATE_POLICY_FAILED", err.Error())
	}
	if !success {
		return nil, errors.NotFound("POLICY_NOT_FOUND", "old policy rule not found")
	}
	return &pb.UpdatePolicyReply{Success: success}, nil
}
