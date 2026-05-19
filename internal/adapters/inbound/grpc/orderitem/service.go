package orderitem

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/orderitem"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	flowerappv1.UnimplementedOrderItemServiceServer
	uc *orderitem.UseCase
}

func New(uc *orderitem.UseCase) *Service {
	return &Service{uc: uc}
}

func toPB(it domain.OrderItem) *flowerappv1.OrderItem {
	return &flowerappv1.OrderItem{
		Id:        it.ID,
		OrderId:   it.OrderID,
		FlowerId:  it.FlowerID,
		Quantity:  int32(it.Quantity),
		Price:     it.Price,
		CreatedAt: timestamppb.New(it.CreatedAt),
		UpdatedAt: timestamppb.New(it.UpdatedAt),
	}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.OrderItemCreateRequest) (*flowerappv1.OrderItem, error) {
	out, err := s.uc.Create(ctx, req.GetOrderId(), req.GetFlowerId(), int(req.GetQuantity()), req.GetPrice())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) ByOrder(ctx context.Context, req *flowerappv1.OrderItemsByOrderRequest) (*flowerappv1.OrderItemsByOrderResponse, error) {
	out, err := s.uc.ListByOrder(ctx, req.GetOrderId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderItemsByOrderResponse{Items: make([]*flowerappv1.OrderItem, 0, len(out))}
	for _, it := range out {
		res.Items = append(res.Items, toPB(it))
	}
	return res, nil
}

