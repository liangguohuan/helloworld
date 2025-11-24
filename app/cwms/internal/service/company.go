package service

import (
	"context"

	pb "helloworld/api/cwms/v1/base"
)

type CompanyService struct {
	pb.UnimplementedCompanyServer
}

func NewCompanyService() *CompanyService {
	return &CompanyService{}
}

func (s *CompanyService) CreateCompany(ctx context.Context, req *pb.CreateCompanyRequest) (*pb.CreateCompanyReply, error) {
	return &pb.CreateCompanyReply{}, nil
}
func (s *CompanyService) UpdateCompany(ctx context.Context, req *pb.UpdateCompanyRequest) (*pb.UpdateCompanyReply, error) {
	return &pb.UpdateCompanyReply{}, nil
}
func (s *CompanyService) DeleteCompany(ctx context.Context, req *pb.DeleteCompanyRequest) (*pb.DeleteCompanyReply, error) {
	return &pb.DeleteCompanyReply{}, nil
}
func (s *CompanyService) GetCompany(ctx context.Context, req *pb.GetCompanyRequest) (*pb.GetCompanyReply, error) {
	return &pb.GetCompanyReply{}, nil
}
func (s *CompanyService) ListCompany(ctx context.Context, req *pb.ListCompanyRequest) (*pb.ListCompanyReply, error) {
	return &pb.ListCompanyReply{}, nil
}
