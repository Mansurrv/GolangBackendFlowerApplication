package favorite

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/favorite"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	flowerappv1.UnimplementedFavoriteServiceServer
	uc *favorite.UseCase
}

func New(uc *favorite.UseCase) *Service {
	return &Service{uc: uc}
}

func toPB(f domain.Favorite) *flowerappv1.Favorite {
	return &flowerappv1.Favorite{
		Id:        f.ID,
		UserId:    f.UserID,
		FlowerId:  f.FlowerID,
		CreatedAt: timestamppb.New(f.CreatedAt),
		UpdatedAt: timestamppb.New(f.UpdatedAt),
	}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.FavoriteCreateRequest) (*flowerappv1.Favorite, error) {
	out, err := s.uc.Create(ctx, req.GetUserId(), req.GetFlowerId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) ByUser(ctx context.Context, req *flowerappv1.FavoritesByUserRequest) (*flowerappv1.FavoritesByUserResponse, error) {
	out, err := s.uc.ListByUser(ctx, req.GetUserId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.FavoritesByUserResponse{Favorites: make([]*flowerappv1.Favorite, 0, len(out))}
	for _, fav := range out {
		res.Favorites = append(res.Favorites, toPB(fav))
	}
	return res, nil
}

func (s *Service) Delete(ctx context.Context, req *flowerappv1.FavoriteDeleteRequest) (*flowerappv1.FavoriteDeleteResponse, error) {
	err := s.uc.Delete(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.FavoriteDeleteResponse{Message: "Favorite removed"}, nil
}

