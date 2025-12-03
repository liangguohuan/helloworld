package biz

import (
	"github.com/casbin/casbin/v2"
	"github.com/go-kratos/kratos/v2/log"
)

// CasbinRepo is the interface for Casbin operations
type CasbinRepo interface {
	Enforce(sub, obj, act string) (bool, error)
	AddRoleForUser(user, role string) (bool, error)
	DeleteRoleForUser(user, role string) (bool, error)
	GetRolesForUser(user string) ([]string, error)
	AddPolicy(sub, obj, act string) (bool, error)
	DeletePolicy(sub, obj, act string) (bool, error)
	GetPolicy() ([][]string, error)
	GetEnforcer() *casbin.Enforcer
	ReloadPolicy() error
	UpdatePolicy(oldSub, oldObj, oldAct, newSub, newObj, newAct string) (bool, error)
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

func (uc *CasbinUsecase) Enforce(sub, obj, act string) (bool, error) {
	return uc.repo.Enforce(sub, obj, act)
}

func (uc *CasbinUsecase) AddRoleForUser(user, role string) (bool, error) {
	return uc.repo.AddRoleForUser(user, role)
}

func (uc *CasbinUsecase) DeleteRoleForUser(user, role string) (bool, error) {
	return uc.repo.DeleteRoleForUser(user, role)
}

func (uc *CasbinUsecase) GetRolesForUser(user string) ([]string, error) {
	return uc.repo.GetRolesForUser(user)
}

func (uc *CasbinUsecase) AddPolicy(sub, obj, act string) (bool, error) {
	return uc.repo.AddPolicy(sub, obj, act)
}

func (uc *CasbinUsecase) DeletePolicy(sub, obj, act string) (bool, error) {
	return uc.repo.DeletePolicy(sub, obj, act)
}

func (uc *CasbinUsecase) GetPolicy(page, pageSize int32) ([][]string, int32, error) {
	policies, err := uc.repo.GetPolicy()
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

func (uc *CasbinUsecase) ReloadPolicy() error {
	return uc.repo.ReloadPolicy()
}

func (uc *CasbinUsecase) UpdatePolicy(oldSub, oldObj, oldAct, newSub, newObj, newAct string) (bool, error) {
	return uc.repo.UpdatePolicy(oldSub, oldObj, oldAct, newSub, newObj, newAct)
}
