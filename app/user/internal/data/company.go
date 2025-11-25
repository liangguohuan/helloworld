package data

import (
	"context"
	"time"

	"helloworld/app/user/internal/biz"
	"helloworld/app/user/internal/data/ent"
	"helloworld/app/user/internal/data/ent/company"

	"github.com/go-kratos/kratos/v2/log"
)

type companyRepo struct {
	data *Data
	log  *log.Helper
}

// NewCompanyRepo .
func NewCompanyRepo(data *Data, logger log.Logger) biz.CompanyRepo {
	return &companyRepo{
		data: data,
		log:  log.NewHelper(logger),
	}
}

func (r *companyRepo) CreateCompany(ctx context.Context, c *biz.Company) (*biz.Company, error) {
	po, err := r.data.db.Company.Create().
		SetName(c.Name).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toBiz(po), nil
}

func (r *companyRepo) UpdateCompany(ctx context.Context, c *biz.Company) (*biz.Company, error) {
	po, err := r.data.db.Company.UpdateOneID(c.ID).
		SetName(c.Name).
		SetUpdatedAt(time.Now()).
		Save(ctx)
	if err != nil {
		return nil, err
	}
	return r.toBiz(po), nil
}

func (r *companyRepo) DeleteCompany(ctx context.Context, id int64) error {
	return r.data.db.Company.DeleteOneID(id).Exec(ctx)
}

func (r *companyRepo) GetCompany(ctx context.Context, id int64) (*biz.Company, error) {
	po, err := r.data.db.Company.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return r.toBiz(po), nil
}

func (r *companyRepo) ListCompany(ctx context.Context, params *biz.ListCompanyParams) ([]*biz.Company, int64, error) {
	query := r.data.db.Company.Query()

	// Apply name filter if provided
	if params.Name != "" {
		query = query.Where(company.NameContains(params.Name))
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
	rv := make([]*biz.Company, 0, len(pos))
	for _, po := range pos {
		rv = append(rv, r.toBiz(po))
	}
	return rv, int64(total), nil
}

func (r *companyRepo) toBiz(po *ent.Company) *biz.Company {
	return &biz.Company{
		ID:        po.ID,
		Name:      po.Name,
		CreatedAt: po.CreatedAt,
		UpdatedAt: po.UpdatedAt,
	}
}
