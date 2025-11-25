package service

import (
	"context"
	"time"

	pb "helloworld/api/user/v1"
	"helloworld/app/user/internal/biz"
	"helloworld/app/user/internal/data/ent"

	"github.com/go-kratos/kratos/v2/errors"
	"github.com/go-kratos/kratos/v2/log"
)

type CompanyService struct {
	pb.UnimplementedCompanyServer

	uc  *biz.CompanyUsecase
	log *log.Helper
}

func NewCompanyService(uc *biz.CompanyUsecase, logger log.Logger) *CompanyService {
	return &CompanyService{
		uc:  uc,
		log: log.NewHelper(logger),
	}
}

func (s *CompanyService) CreateCompany(ctx context.Context, req *pb.CreateCompanyRequest) (*pb.CreateCompanyReply, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.BadRequest("INVALID_ARGUMENT", err.Error())
	}
	c := &biz.Company{
		Name: req.Name,
	}
	res, err := s.uc.Create(ctx, c)
	if err != nil {
		return nil, err
	}
	return &pb.CreateCompanyReply{
		Company: &pb.CompanyInfo{
			Id:        res.ID,
			Name:      res.Name,
			CreatedAt: res.CreatedAt.Format(time.RFC3339),
			UpdatedAt: res.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *CompanyService) UpdateCompany(ctx context.Context, req *pb.UpdateCompanyRequest) (*pb.UpdateCompanyReply, error) {
	if err := req.Validate(); err != nil {
		return nil, errors.BadRequest("INVALID_ARGUMENT", err.Error())
	}
	c := &biz.Company{
		ID:   req.Id,
		Name: req.Name,
	}
	res, err := s.uc.Update(ctx, c)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("COMPANY_NOT_FOUND", "company not found")
		}
		return nil, err
	}
	return &pb.UpdateCompanyReply{
		Company: &pb.CompanyInfo{
			Id:        res.ID,
			Name:      res.Name,
			CreatedAt: res.CreatedAt.Format(time.RFC3339),
			UpdatedAt: res.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *CompanyService) DeleteCompany(ctx context.Context, req *pb.DeleteCompanyRequest) (*pb.DeleteCompanyReply, error) {
	err := s.uc.Delete(ctx, req.Id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("COMPANY_NOT_FOUND", "company not found")
		}
		return nil, err
	}
	return &pb.DeleteCompanyReply{}, nil
}

func (s *CompanyService) GetCompany(ctx context.Context, req *pb.GetCompanyRequest) (*pb.GetCompanyReply, error) {
	c, err := s.uc.Get(ctx, req.Id)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, errors.NotFound("COMPANY_NOT_FOUND", "company not found")
		}
		return nil, err
	}
	return &pb.GetCompanyReply{
		Company: &pb.CompanyInfo{
			Id:        c.ID,
			Name:      c.Name,
			CreatedAt: c.CreatedAt.Format(time.RFC3339),
			UpdatedAt: c.UpdatedAt.Format(time.RFC3339),
		},
	}, nil
}

func (s *CompanyService) ListCompany(ctx context.Context, req *pb.ListCompanyRequest) (*pb.ListCompanyReply, error) {
	params := &biz.ListCompanyParams{
		Page:     req.Page,
		PageSize: req.PageSize,
		Name:     req.Name,
	}
	// Set default values
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 20
	}
	companies, total, err := s.uc.List(ctx, params)
	if err != nil {
		return nil, err
	}
	results := make([]*pb.CompanyInfo, 0, len(companies))
	for _, c := range companies {
		results = append(results, &pb.CompanyInfo{
			Id:        c.ID,
			Name:      c.Name,
			CreatedAt: c.CreatedAt.Format(time.RFC3339),
			UpdatedAt: c.UpdatedAt.Format(time.RFC3339),
		})
	}
	return &pb.ListCompanyReply{
		Results: results,
		Total:   total,
	}, nil
}
