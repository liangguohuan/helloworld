package data

import (
	"context"
	"fmt"
	"time"

	"helloworld/internal/biz"
	"helloworld/internal/data/ent"
	"helloworld/internal/data/ent/user"

	"github.com/go-kratos/kratos/v2/log"
)

type userRepo struct {
	data *Data
	log  *log.Helper
}

// NewUserRepo .
func NewUserRepo(data *Data, logger log.Logger) biz.UserRepo {
	return &userRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *userRepo) CreateUser(ctx context.Context, u *biz.User) (*biz.User, error) {
	po, err := r.data.db.User.Create().
		SetName(u.Name).
		SetEmail(u.Email).
		SetPassword(u.Password).
		SetNillableEmailVerifiedAt(u.EmailVerifiedAt).
		SetNillableRememberToken(u.RememberToken).
		SetNillablePhone(u.Phone).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toBiz(po), nil
}

func (r *userRepo) UpdateUser(ctx context.Context, u *biz.User) (*biz.User, error) {
	po, err := r.data.db.User.UpdateOneID(u.ID).
		SetName(u.Name).
		SetEmail(u.Email).
		SetPassword(u.Password).
		SetNillableEmailVerifiedAt(u.EmailVerifiedAt).
		SetNillableRememberToken(u.RememberToken).
		SetNillablePhone(u.Phone).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toBiz(po), nil
}

func (r *userRepo) DeleteUser(ctx context.Context, id int64) error {
	return r.data.db.User.DeleteOneID(id).Exec(ctx)
}

func (r *userRepo) GetUser(ctx context.Context, id int64) (*biz.User, error) {
	po, err := r.data.db.User.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return r.toBiz(po), nil
}

func (r *userRepo) ListUser(ctx context.Context, params *biz.ListUserParams) ([]*biz.User, int64, error) {
	query := r.data.db.User.Query()

	// Apply multi-field search if provided (searches ID, Name, or Email)
	if params.Name != "" {
		// Convert to int64 for ID search, ignore error if not a number
		var idSearch int64
		_, _ = fmt.Sscanf(params.Name, "%d", &idSearch)

		query = query.Where(
			user.Or(
				user.IDEQ(idSearch),                 // Search by ID
				user.NameContainsFold(params.Name),  // Search by Name (case-insensitive)
				user.EmailContainsFold(params.Name), // Search by Email (case-insensitive)
			),
		)
	}

	// Get total count
	total, err := query.Count(ctx)
	if err != nil {
		return nil, 0, err
	}

	// Apply pagination
	if params.Page > 0 && params.PageSize > 0 {
		offset := (params.Page - 1) * params.PageSize
		query = query.Offset(int(offset)).Limit(int(params.PageSize))
	}

	pos, err := query.All(ctx)
	if err != nil {
		return nil, 0, err
	}
	rv := make([]*biz.User, 0, len(pos))
	for _, po := range pos {
		rv = append(rv, r.toBiz(po))
	}
	return rv, int64(total), nil
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*biz.User, error) {
	u, err := r.data.db.User.Query().Where(user.EmailEQ(email)).Only(ctx)
	if err != nil {
		return nil, err
	}
	return r.toBiz(u), nil
}

func (r *userRepo) toBiz(po *ent.User) *biz.User {
	return &biz.User{
		ID:              po.ID,
		Name:            po.Name,
		Email:           po.Email,
		EmailVerifiedAt: po.EmailVerifiedAt,
		Password:        po.Password,
		RememberToken:   po.RememberToken,
		CreatedAt:       po.CreatedAt,
		UpdatedAt:       po.UpdatedAt,
		Phone:           po.Phone,
	}
}
