package biz

import (
	"context"

	"github.com/casbin/casbin/v2"
	"github.com/go-kratos/kratos/v2/log"
)

// CasbinRepo is the interface for Casbin operations
type CasbinRepo interface {
	Enforce(ctx context.Context, sub, obj, act string) (bool, error)
	AddRoleForUser(ctx context.Context, user, role string) (bool, error)
	DeleteRoleForUser(ctx context.Context, user, role string) (bool, error)
	GetRolesForUser(ctx context.Context, user string) ([]string, error)
	GetRolesForUsers(ctx context.Context, users []string) (map[string][]string, error)
	AddPolicy(ctx context.Context, sub, obj, act string) (bool, error)
	DeletePolicy(ctx context.Context, sub, obj, act string) (bool, error)
	GetPolicy(ctx context.Context) ([][]string, error)
	GetFilteredPolicy(ctx context.Context, page, pageSize int32, search string) ([][]string, int32, error)
	GetEnforcer() *casbin.Enforcer
	ReloadPolicy(ctx context.Context) error
	UpdatePolicy(ctx context.Context, oldSub, oldObj, oldAct, newSub, newObj, newAct string) (bool, error)
	DeleteRole(ctx context.Context, role string) (bool, error)
}

// CasbinUsecase manages Casbin operations
type CasbinUsecase struct {
	repo CasbinRepo
	log  *log.Helper
}

// NewCasbinUsecase creates a new Casbin usecase
func NewCasbinUsecase(repo CasbinRepo, logger log.Logger) *CasbinUsecase {
	return &CasbinUsecase{
		repo: repo,
		log:  log.NewHelper(logger),
	}
}

func (uc *CasbinUsecase) Enforce(ctx context.Context, sub, obj, act string) (bool, error) {
	return uc.repo.Enforce(ctx, sub, obj, act)
}

func (uc *CasbinUsecase) AddRoleForUser(ctx context.Context, user, role string) (bool, error) {
	return uc.repo.AddRoleForUser(ctx, user, role)
}

func (uc *CasbinUsecase) DeleteRoleForUser(ctx context.Context, user, role string) (bool, error) {
	return uc.repo.DeleteRoleForUser(ctx, user, role)
}

func (uc *CasbinUsecase) GetRolesForUser(ctx context.Context, user string) ([]string, error) {
	return uc.repo.GetRolesForUser(ctx, user)
}

func (uc *CasbinUsecase) GetRolesForUsers(ctx context.Context, users []string) (map[string][]string, error) {
	return uc.repo.GetRolesForUsers(ctx, users)
}

func (uc *CasbinUsecase) AddPolicy(ctx context.Context, sub, obj, act string) (bool, error) {
	return uc.repo.AddPolicy(ctx, sub, obj, act)
}

func (uc *CasbinUsecase) DeletePolicy(ctx context.Context, sub, obj, act string) (bool, error) {
	return uc.repo.DeletePolicy(ctx, sub, obj, act)
}

func (uc *CasbinUsecase) GetPolicy(ctx context.Context, page, pageSize int32) ([][]string, int32, error) {
	policies, err := uc.repo.GetPolicy(ctx)
	if err != nil {
		return nil, 0, err
	}

	total := int32(len(policies))

	// If page size is 0 or negative, return all
	if pageSize <= 0 {
		return policies, total, nil
	}

	// Calculate start and end indices
	start := (page - 1) * pageSize
	if start < 0 {
		start = 0
	}

	if start >= total {
		return [][]string{}, total, nil
	}

	end := start + pageSize
	if end > total {
		end = total
	}

	return policies[start:end], total, nil
}

func (uc *CasbinUsecase) ReloadPolicy(ctx context.Context) error {
	return uc.repo.ReloadPolicy(ctx)
}

func (uc *CasbinUsecase) UpdatePolicy(ctx context.Context, oldSub, oldObj, oldAct, newSub, newObj, newAct string) (bool, error) {
	return uc.repo.UpdatePolicy(ctx, oldSub, oldObj, oldAct, newSub, newObj, newAct)
}

func (uc *CasbinUsecase) GetFilteredPolicy(ctx context.Context, page, pageSize int32, search string) ([][]string, int32, error) {
	return uc.repo.GetFilteredPolicy(ctx, page, pageSize, search)
}

func (uc *CasbinUsecase) DeleteRole(ctx context.Context, role string) (bool, error) {
	return uc.repo.DeleteRole(ctx, role)
}
