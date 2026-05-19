package promotion

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/promotion"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	flowerappv1.UnimplementedPromotionServiceServer
	uc *promotion.UseCase
}

func New(uc *promotion.UseCase) *Service {
	return &Service{uc: uc}
}

func toPB(p domain.Promotion) *flowerappv1.Promotion {
	return &flowerappv1.Promotion{
		Id:        p.ID,
		Title:     p.Title,
		Subtitle:  p.Subtitle,
		ImageUrl:  p.ImageURL,
		IsActive:  p.IsActive,
		SortOrder: int32(p.SortOrder),
		CreatedAt: timestamppb.New(p.CreatedAt),
		UpdatedAt: timestamppb.New(p.UpdatedAt),
	}
}

func (s *Service) List(ctx context.Context, req *flowerappv1.PromotionListRequest) (*flowerappv1.PromotionListResponse, error) {
	out, err := s.uc.List(ctx, req.GetAll(), req.GetSort(), req.GetFields())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.PromotionListResponse{Promotions: make([]*flowerappv1.Promotion, 0, len(out))}
	for _, p := range out {
		res.Promotions = append(res.Promotions, toPB(p))
	}
	return res, nil
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.PromotionCreateRequest) (*flowerappv1.Promotion, error) {
	out, err := s.uc.Create(ctx, req.GetTitle(), req.GetSubtitle(), req.GetImageUrl(), req.GetIsActive(), int(req.GetSortOrder()))
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) Delete(ctx context.Context, req *flowerappv1.PromotionDeleteRequest) (*flowerappv1.PromotionDeleteResponse, error) {
	deleted, err := s.uc.Delete(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	if !deleted {
		return nil, status.Error(codes.NotFound, "Promotion not found")
	}
	return &flowerappv1.PromotionDeleteResponse{Message: "Promotion deleted"}, nil
}
