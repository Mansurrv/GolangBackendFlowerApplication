package category

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/usecase/category"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
)

type Service struct {
	flowerappv1.UnimplementedCategoryServiceServer
	uc *category.UseCase
}

func New(uc *category.UseCase) *Service {
	return &Service{uc: uc}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.CategoryCreateRequest) (*flowerappv1.Category, error) {
	out, err := s.uc.Create(ctx, req.GetName())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.Category{Id: out.ID, Name: out.Name}, nil
}

func (s *Service) List(ctx context.Context, req *flowerappv1.CategoryListRequest) (*flowerappv1.CategoryListResponse, error) {
	out, err := s.uc.List(ctx, category.ListOptions{Sort: req.GetSort()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.CategoryListResponse{Categories: make([]*flowerappv1.Category, 0, len(out))}
	for _, c := range out {
		res.Categories = append(res.Categories, &flowerappv1.Category{Id: c.ID, Name: c.Name})
	}
	return res, nil
}

func (s *Service) Get(ctx context.Context, req *flowerappv1.CategoryGetRequest) (*flowerappv1.Category, error) {
	out, err := s.uc.Get(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.Category{Id: out.ID, Name: out.Name}, nil
}

func (s *Service) Delete(ctx context.Context, req *flowerappv1.CategoryDeleteRequest) (*flowerappv1.CategoryDeleteResponse, error) {
	err := s.uc.Delete(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.CategoryDeleteResponse{Message: "Category deleted"}, nil
}

