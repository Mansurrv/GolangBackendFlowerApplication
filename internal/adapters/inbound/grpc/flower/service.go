package flower

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/flower"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	flowerappv1.UnimplementedFlowerServiceServer
	uc *flower.UseCase
}

func New(uc *flower.UseCase) *Service {
	return &Service{uc: uc}
}

func toPB(f domain.Flower) *flowerappv1.Flower {
	return &flowerappv1.Flower{
		Id:          f.ID,
		Name:        f.Name,
		Price:       f.Price,
		Description: f.Description,
		ImageUrl:    f.ImageURL,
		Available:   f.Available,
		CategoryId:  f.CategoryID,
		FloristId:   f.FloristID,
		City:        f.City,
		CreatedAt:   timestamppb.New(f.CreatedAt),
		UpdatedAt:   timestamppb.New(f.UpdatedAt),
	}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.FlowerCreateRequest) (*flowerappv1.Flower, error) {
	out, err := s.uc.Create(ctx, domain.Flower{
		Name:        req.GetName(),
		Price:       req.GetPrice(),
		Description: req.GetDescription(),
		ImageURL:    req.GetImageUrl(),
		Available:   req.GetAvailable(),
		CategoryID:  req.GetCategoryId(),
		FloristID:   req.GetFloristId(),
		City:        req.GetCity(),
	})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) List(ctx context.Context, req *flowerappv1.FlowerListRequest) (*flowerappv1.FlowerListResponse, error) {
	var available *bool
	if req.Available != nil {
		v := req.GetAvailable()
		available = &v
	}
	var minPrice *float64
	if req.MinPrice != nil {
		v := req.GetMinPrice()
		minPrice = &v
	}
	var maxPrice *float64
	if req.MaxPrice != nil {
		v := req.GetMaxPrice()
		maxPrice = &v
	}

	out, err := s.uc.List(ctx, flower.ListQuery{
		Q:          req.GetQ(),
		CategoryID: req.GetCategoryId(),
		FloristID:  req.GetFloristId(),
		City:       req.GetCity(),
		Available:  available,
		MinPrice:   minPrice,
		MaxPrice:   maxPrice,
		Sort:       req.GetSort(),
		Fields:     req.GetFields(),
	})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.FlowerListResponse{Flowers: make([]*flowerappv1.Flower, 0, len(out))}
	for _, f := range out {
		res.Flowers = append(res.Flowers, toPB(f))
	}
	return res, nil
}

func (s *Service) AdvancedSearch(ctx context.Context, req *flowerappv1.FlowerAdvancedSearchRequest) (*flowerappv1.FlowerAdvancedSearchResponse, error) {
	var available *bool
	if req.Available != nil {
		v := req.GetAvailable()
		available = &v
	}
	var minPrice *float64
	if req.MinPrice != nil {
		v := req.GetMinPrice()
		minPrice = &v
	}
	var maxPrice *float64
	if req.MaxPrice != nil {
		v := req.GetMaxPrice()
		maxPrice = &v
	}

	out, err := s.uc.AdvancedSearch(ctx, flower.AdvancedSearchQuery{
		Q:         req.GetQ(),
		Category:  req.GetCategory(),
		Available: available,
		MinPrice:  minPrice,
		MaxPrice:  maxPrice,
	})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.FlowerAdvancedSearchResponse{Success: true, Count: int32(len(out)), Flowers: make([]*flowerappv1.Flower, 0, len(out))}
	for _, f := range out {
		res.Flowers = append(res.Flowers, toPB(f))
	}
	return res, nil
}

func (s *Service) Search(ctx context.Context, req *flowerappv1.FlowerSearchRequest) (*flowerappv1.FlowerSearchResponse, error) {
	out, err := s.uc.Search(ctx, flower.SearchQuery{Q: req.GetQ()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.FlowerSearchResponse{Success: true, Count: int32(len(out)), Flowers: make([]*flowerappv1.Flower, 0, len(out))}
	for _, f := range out {
		res.Flowers = append(res.Flowers, toPB(f))
	}
	return res, nil
}

func (s *Service) Popular(ctx context.Context, req *flowerappv1.FlowerPopularRequest) (*flowerappv1.FlowerPopularResponse, error) {
	out, err := s.uc.Popular(ctx, req.GetLimit())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.FlowerPopularResponse{Success: true, Count: int32(len(out)), Flowers: make([]*flowerappv1.Flower, 0, len(out))}
	for _, f := range out {
		res.Flowers = append(res.Flowers, toPB(f))
	}
	return res, nil
}

func (s *Service) ByCategory(ctx context.Context, req *flowerappv1.FlowersByCategoryRequest) (*flowerappv1.FlowerListResponse, error) {
	out, err := s.uc.ByCategory(ctx, req.GetCategoryId(), flower.ListQuery{Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.FlowerListResponse{Flowers: make([]*flowerappv1.Flower, 0, len(out))}
	for _, f := range out {
		res.Flowers = append(res.Flowers, toPB(f))
	}
	return res, nil
}

func (s *Service) ByCity(ctx context.Context, req *flowerappv1.FlowersByCityRequest) (*flowerappv1.FlowerListResponse, error) {
	out, err := s.uc.ByCity(ctx, req.GetCity(), flower.ListQuery{Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.FlowerListResponse{Flowers: make([]*flowerappv1.Flower, 0, len(out))}
	for _, f := range out {
		res.Flowers = append(res.Flowers, toPB(f))
	}
	return res, nil
}

func (s *Service) Update(ctx context.Context, req *flowerappv1.FlowerUpdateRequest) (*flowerappv1.Flower, error) {
	patch := flower.UpdatePatch{}
	if req.Name != nil {
		v := req.GetName()
		patch.Name = &v
	}
	if req.Price != nil {
		v := req.GetPrice()
		patch.Price = &v
	}
	if req.Description != nil {
		v := req.GetDescription()
		patch.Description = &v
	}
	if req.ImageUrl != nil {
		v := req.GetImageUrl()
		patch.ImageURL = &v
	}
	if req.Available != nil {
		v := req.GetAvailable()
		patch.Available = &v
	}
	if req.CategoryId != nil {
		v := req.GetCategoryId()
		patch.CategoryID = &v
	}
	if req.FloristId != nil {
		v := req.GetFloristId()
		patch.FloristID = &v
	}
	if req.City != nil {
		v := req.GetCity()
		patch.City = &v
	}

	out, err := s.uc.Update(ctx, req.GetId(), patch)
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) Delete(ctx context.Context, req *flowerappv1.FlowerDeleteRequest) (*flowerappv1.FlowerDeleteResponse, error) {
	err := s.uc.Delete(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.FlowerDeleteResponse{Message: "Flower deleted"}, nil
}

