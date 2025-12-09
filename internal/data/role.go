package data

import (
	"context"
	"helloworld/internal/biz"
	"helloworld/internal/data/ent"
	"helloworld/internal/data/ent/role"

	"github.com/go-kratos/kratos/v2/log"
)

type roleRepo struct {
	data *Data
	log  *log.Helper
}

// NewRoleRepo .
func NewRoleRepo(data *Data, logger log.Logger) biz.RoleRepo {
	return &roleRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *roleRepo) List(ctx context.Context, params *biz.ListRoleParams) ([]*biz.Role, int, error) {
	query := r.data.db.Role.Query()

	if params.Search != "" {
		query = query.Where(
			role.Or(
				role.NameContains(params.Search),
				role.DescriptionContains(params.Search),
			),
		)
	}

	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	roles, err := query.
		Offset((params.Page - 1) * params.PageSize).
		Limit(params.PageSize).
		All(ctx)
	if err != nil {
		return nil, 0, err
	}

	rv := make([]*biz.Role, 0)
	for _, v := range roles {
		rv = append(rv, &biz.Role{
			ID:          v.ID,
			Name:        v.Name,
			Description: v.Description,
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
		})
	}
	return rv, total, nil
}

func (r *roleRepo) Get(ctx context.Context, id int64) (*biz.Role, error) {
	v, err := r.data.db.Role.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return &biz.Role{
		ID:          v.ID,
		Name:        v.Name,
		Description: v.Description,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}, nil
}

func (r *roleRepo) Create(ctx context.Context, role *biz.Role) (*biz.Role, error) {
	v, err := r.data.db.Role.Create().
		SetName(role.Name).
		SetDescription(role.Description).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &biz.Role{
		ID:          v.ID,
		Name:        v.Name,
		Description: v.Description,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}, nil
}

func (r *roleRepo) Update(ctx context.Context, role *biz.Role) (*biz.Role, error) {
	v, err := r.data.db.Role.UpdateOneID(role.ID).
		SetName(role.Name).
		SetDescription(role.Description).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return &biz.Role{
		ID:          v.ID,
		Name:        v.Name,
		Description: v.Description,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}, nil
}

func (r *roleRepo) Delete(ctx context.Context, id int64) error {
	return r.data.db.Role.DeleteOneID(id).Exec(ctx)
}

func (r *roleRepo) FindByName(ctx context.Context, name string) (*biz.Role, error) {
	v, err := r.data.db.Role.Query().Where(role.NameEQ(name)).Only(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &biz.Role{
		ID:          v.ID,
		Name:        v.Name,
		Description: v.Description,
		CreatedAt:   v.CreatedAt,
		UpdatedAt:   v.UpdatedAt,
	}, nil
}
