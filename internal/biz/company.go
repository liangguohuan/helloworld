package biz

import (
	"context"
	"time"

	"github.com/go-kratos/kratos/v2/log"
)

type Company struct {
	ID        int64
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}

// ListCompanyParams defines parameters for listing companies.
type ListCompanyParams struct {
	ListParams
	Name string
}

type CompanyRepo interface {
	CreateCompany(context.Context, *Company) (*Company, error)
	UpdateCompany(context.Context, *Company) (*Company, error)
	DeleteCompany(context.Context, int64) error
	GetCompany(context.Context, int64) (*Company, error)
	ListCompany(ctx context.Context, params *ListCompanyParams) ([]*Company, int64, error)
}

type CompanyUsecase struct {
	repo CompanyRepo
	log  *log.Helper
}

func NewCompanyUsecase(repo CompanyRepo, logger log.Logger) *CompanyUsecase {
	return &CompanyUsecase{repo: repo, log: log.NewHelper(logger)}
}

func (uc *CompanyUsecase) Create(ctx context.Context, c *Company) (*Company, error) {
	return uc.repo.CreateCompany(ctx, c)
}

func (uc *CompanyUsecase) Update(ctx context.Context, c *Company) (*Company, error) {
	return uc.repo.UpdateCompany(ctx, c)
}

func (uc *CompanyUsecase) Delete(ctx context.Context, id int64) error {
	return uc.repo.DeleteCompany(ctx, id)
}

func (uc *CompanyUsecase) Get(ctx context.Context, id int64) (*Company, error) {
	return uc.repo.GetCompany(ctx, id)
}

func (uc *CompanyUsecase) List(ctx context.Context, params *ListCompanyParams) ([]*Company, int64, error) {
	return uc.repo.ListCompany(ctx, params)
}
