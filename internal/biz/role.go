package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

var (
	ErrRoleExists = errors.Conflict("ROLE_EXISTS", "role name already exists")
)

type Role struct {
	ID          int64
	Name        string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type ListRoleParams struct {
	Page     int
	PageSize int
	Search   string
}

type RoleRepo interface {
	List(ctx context.Context, params *ListRoleParams) ([]*Role, int, error)
	Get(ctx context.Context, id int64) (*Role, error)
	Create(ctx context.Context, role *Role) (*Role, error)
	Update(ctx context.Context, role *Role) (*Role, error)
	Delete(ctx context.Context, id int64) error
	FindByName(ctx context.Context, name string) (*Role, error)
}

type RoleUsecase struct {
	repo       RoleRepo
	casbinRepo CasbinRepo
	log        *log.Helper
}

func NewRoleUsecase(repo RoleRepo, casbinRepo CasbinRepo, logger log.Logger) *RoleUsecase {
	return &RoleUsecase{
		repo:       repo,
		casbinRepo: casbinRepo,
		log:        log.NewHelper(logger),
	}
}

func (uc *RoleUsecase) List(ctx context.Context, params *ListRoleParams) ([]*Role, int, error) {
	return uc.repo.List(ctx, params)
}

func (uc *RoleUsecase) Create(ctx context.Context, role *Role) (*Role, error) {
	// Check if role name already exists
	existing, err := uc.repo.FindByName(ctx, role.Name)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrRoleExists
	}
	return uc.repo.Create(ctx, role)
}

func (uc *RoleUsecase) Update(ctx context.Context, role *Role) (*Role, error) {
	// Get existing role to check for name change
	existing, err := uc.repo.Get(ctx, role.ID)
	if err != nil {
		return nil, err
	}

	// If name is changing, check for conflict
	if existing.Name != role.Name {
		conflict, err := uc.repo.FindByName(ctx, role.Name)
		if err != nil {
			return nil, err
		}
		if conflict != nil {
			return nil, ErrRoleExists
		}
	}

	updated, err := uc.repo.Update(ctx, role)
	if err != nil {
		return nil, err
	}

	// Sync with Casbin if name changed
	if existing.Name != role.Name {
		// Update all policies where subject is the old role name
		policies, err := uc.casbinRepo.GetPolicy(ctx)
		if err == nil {
			for _, p := range policies {
				// p is [sub, obj, act]
				if len(p) >= 3 && p[0] == existing.Name {
					uc.casbinRepo.UpdatePolicy(ctx, existing.Name, p[1], p[2], role.Name, p[1], p[2])
				}
			}
		}
	}

	return updated, nil
}

func (uc *RoleUsecase) Delete(ctx context.Context, id int64) error {
	role, err := uc.repo.Get(ctx, id)
	if err != nil {
		return err
	}

	err = uc.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	// Sync with Casbin: Delete all policies for this role
	_, err = uc.casbinRepo.DeleteRole(ctx, role.Name)
	return err
}
