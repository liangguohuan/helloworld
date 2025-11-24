package service

import (
	"context"

	pb "helloworld/api/cwms/v1/base"
)

type WarehouseService struct {
	pb.UnimplementedWarehouseServer
}

func NewWarehouseService() *WarehouseService {
	return &WarehouseService{}
}

func (s *WarehouseService) CreateWarehouse(ctx context.Context, req *pb.CreateWarehouseRequest) (*pb.CreateWarehouseReply, error) {
	return &pb.CreateWarehouseReply{}, nil
}
func (s *WarehouseService) UpdateWarehouse(ctx context.Context, req *pb.UpdateWarehouseRequest) (*pb.UpdateWarehouseReply, error) {
	return &pb.UpdateWarehouseReply{}, nil
}
func (s *WarehouseService) DeleteWarehouse(ctx context.Context, req *pb.DeleteWarehouseRequest) (*pb.DeleteWarehouseReply, error) {
	return &pb.DeleteWarehouseReply{}, nil
}
func (s *WarehouseService) GetWarehouse(ctx context.Context, req *pb.GetWarehouseRequest) (*pb.GetWarehouseReply, error) {
	return &pb.GetWarehouseReply{}, nil
}
func (s *WarehouseService) ListWarehouse(ctx context.Context, req *pb.ListWarehouseRequest) (*pb.ListWarehouseReply, error) {
	return &pb.ListWarehouseReply{}, nil
}
