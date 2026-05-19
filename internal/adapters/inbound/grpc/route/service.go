package route

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
	"FlowerApplication/internal/usecase/route"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	flowerappv1.UnimplementedRouteServiceServer
	uc *route.UseCase
}

func New(uc *route.UseCase) *Service {
	return &Service{uc: uc}
}

func toPB(r domain.Route) *flowerappv1.Route {
	return &flowerappv1.Route{
		Id:         r.ID,
		OrderId:    r.OrderID,
		StartPoint: r.StartPoint,
		EndPoint:   r.EndPoint,
		CreatedAt:  timestamppb.New(r.CreatedAt),
		UpdatedAt:  timestamppb.New(r.UpdatedAt),
	}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.RouteCreateRequest) (*flowerappv1.Route, error) {
	out, err := s.uc.Create(ctx, req.GetOrderId(), req.GetStartPoint(), req.GetEndPoint())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) ByOrder(ctx context.Context, req *flowerappv1.RouteByOrderRequest) (*flowerappv1.RouteByOrderResponse, error) {
	out, err := s.uc.GetByOrderID(ctx, req.GetOrderId())
	if err != nil {
		if err == errs.ErrNotFound {
			return &flowerappv1.RouteByOrderResponse{Route: nil}, nil
		}
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.RouteByOrderResponse{Route: toPB(out)}, nil
}

