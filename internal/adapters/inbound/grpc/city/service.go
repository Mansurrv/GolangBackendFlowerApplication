package city

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/usecase/city"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	flowerappv1.UnimplementedCityServiceServer
	uc *city.UseCase
}

func New(uc *city.UseCase) *Service {
	return &Service{uc: uc}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.CityCreateRequest) (*flowerappv1.City, error) {
	out, err := s.uc.Create(ctx, req.GetName())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.City{
		Id:        out.ID,
		Name:      out.Name,
		CreatedAt: timestamppb.New(out.CreatedAt),
		UpdatedAt: timestamppb.New(out.UpdatedAt),
	}, nil
}

func (s *Service) List(ctx context.Context, req *flowerappv1.CityListRequest) (*flowerappv1.CityListResponse, error) {
	out, err := s.uc.List(ctx, city.ListOptions{Sort: req.GetSort()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.CityListResponse{Cities: make([]*flowerappv1.City, 0, len(out))}
	for _, c := range out {
		res.Cities = append(res.Cities, &flowerappv1.City{
			Id:        c.ID,
			Name:      c.Name,
			CreatedAt: timestamppb.New(c.CreatedAt),
			UpdatedAt: timestamppb.New(c.UpdatedAt),
		})
	}
	return res, nil
}

