package order

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/order"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Service struct {
	flowerappv1.UnimplementedOrderServiceServer
	uc *order.UseCase
}

func New(uc *order.UseCase) *Service {
	return &Service{uc: uc}
}

func toPB(o domain.Order) *flowerappv1.Order {
	items := make([]*flowerappv1.OrderItemInline, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, &flowerappv1.OrderItemInline{FlowerId: it.FlowerID, Quantity: int32(it.Quantity), Price: it.Price})
	}
	return &flowerappv1.Order{
		Id:              o.ID,
		UserId:          o.UserID,
		FloristId:       o.FloristID,
		DeliverId:       o.DeliverID,
		Status:          o.Status,
		TotalPrice:      o.TotalPrice,
		City:            o.City,
		OrderNumber:     o.OrderNumber,
		DeliveryAddress: o.DeliveryAddress,
		Items:           items,
		CreatedAt:       timestamppb.New(o.CreatedAt),
	}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.OrderCreateRequest) (*flowerappv1.Order, error) {
	items := make([]domain.OrderItemInline, 0, len(req.GetItems()))
	for _, it := range req.GetItems() {
		items = append(items, domain.OrderItemInline{FlowerID: it.GetFlowerId(), Quantity: int(it.GetQuantity()), Price: it.GetPrice()})
	}
	out, err := s.uc.Create(ctx, domain.Order{
		UserID:          req.GetUserId(),
		FloristID:       req.GetFloristId(),
		DeliverID:       req.GetDeliverId(),
		Status:          req.GetStatus(),
		TotalPrice:      req.GetTotalPrice(),
		City:            req.GetCity(),
		OrderNumber:     req.GetOrderNumber(),
		DeliveryAddress: req.GetDeliveryAddress(),
		Items:           items,
	})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) List(ctx context.Context, req *flowerappv1.OrderListRequest) (*flowerappv1.OrderListResponse, error) {
	out, err := s.uc.List(ctx, order.ListQuery{
		Status:    req.GetStatus(),
		UserID:    req.GetUserId(),
		FloristID: req.GetFloristId(),
		DeliverID: req.GetDeliverId(),
		Sort:      req.GetSort(),
		Fields:    req.GetFields(),
	})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderListResponse{Orders: make([]*flowerappv1.Order, 0, len(out))}
	for _, o := range out {
		res.Orders = append(res.Orders, toPB(o))
	}
	return res, nil
}

func (s *Service) ByUser(ctx context.Context, req *flowerappv1.OrderByUserRequest) (*flowerappv1.OrderListResponse, error) {
	out, err := s.uc.List(ctx, order.ListQuery{UserID: req.GetUserId(), Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderListResponse{Orders: make([]*flowerappv1.Order, 0, len(out))}
	for _, o := range out {
		res.Orders = append(res.Orders, toPB(o))
	}
	return res, nil
}

func (s *Service) ByFlorist(ctx context.Context, req *flowerappv1.OrderByFloristRequest) (*flowerappv1.OrderListResponse, error) {
	out, err := s.uc.List(ctx, order.ListQuery{FloristID: req.GetFloristId(), Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderListResponse{Orders: make([]*flowerappv1.Order, 0, len(out))}
	for _, o := range out {
		res.Orders = append(res.Orders, toPB(o))
	}
	return res, nil
}

func (s *Service) ByDeliver(ctx context.Context, req *flowerappv1.OrderByDeliverRequest) (*flowerappv1.OrderListResponse, error) {
	out, err := s.uc.List(ctx, order.ListQuery{DeliverID: req.GetDeliverId(), Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderListResponse{Orders: make([]*flowerappv1.Order, 0, len(out))}
	for _, o := range out {
		res.Orders = append(res.Orders, toPB(o))
	}
	return res, nil
}

func (s *Service) Available(ctx context.Context, req *flowerappv1.OrderAvailableRequest) (*flowerappv1.OrderListResponse, error) {
	out, err := s.uc.List(ctx, order.ListQuery{AvailableOnly: true, Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderListResponse{Orders: make([]*flowerappv1.Order, 0, len(out))}
	for _, o := range out {
		res.Orders = append(res.Orders, toPB(o))
	}
	return res, nil
}

func (s *Service) ByFlower(ctx context.Context, req *flowerappv1.OrderByFlowerRequest) (*flowerappv1.OrderListResponse, error) {
	out, err := s.uc.List(ctx, order.ListQuery{FlowerID: req.GetFlowerId(), Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderListResponse{Orders: make([]*flowerappv1.Order, 0, len(out))}
	for _, o := range out {
		res.Orders = append(res.Orders, toPB(o))
	}
	return res, nil
}

func (s *Service) MissingFlorist(ctx context.Context, _ *flowerappv1.OrderMissingFloristRequest) (*flowerappv1.OrderMissingFloristResponse, error) {
	out, err := s.uc.ListMissingFlorist(ctx)
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderMissingFloristResponse{Count: int32(len(out)), Orders: make([]*flowerappv1.Order, 0, len(out))}
	for _, o := range out {
		res.Orders = append(res.Orders, toPB(o))
	}
	if len(out) == 0 {
		res.Message = "All orders have floristId"
	} else {
		res.Message = "orders need floristId"
	}
	return res, nil
}

func (s *Service) FixFlorist(ctx context.Context, _ *flowerappv1.OrderFixFloristRequest) (*flowerappv1.OrderFixFloristResponse, error) {
	updated, errsOut, err := s.uc.FixMissingFlorist(ctx)
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.OrderFixFloristResponse{
		Success: true,
		Updated: int32(updated),
		Errors:  make([]*flowerappv1.FixError, 0, len(errsOut)),
		Message: "Updated orders with floristId",
	}
	for _, e := range errsOut {
		oid, _ := e["orderId"].(string)
		msg, _ := e["error"].(string)
		res.Errors = append(res.Errors, &flowerappv1.FixError{OrderId: oid, Error: msg})
	}
	return res, nil
}

func (s *Service) UpdateStatus(ctx context.Context, req *flowerappv1.OrderUpdateStatusRequest) (*flowerappv1.Order, error) {
	status := req.GetStatus()
	out, err := s.uc.Update(ctx, req.GetId(), order.UpdateFields{Status: &status})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) AssignDeliver(ctx context.Context, req *flowerappv1.OrderAssignDeliverRequest) (*flowerappv1.Order, error) {
	deliver := req.GetDeliverId()
	out, err := s.uc.Update(ctx, req.GetId(), order.UpdateFields{DeliverID: &deliver})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) AssignFlorist(ctx context.Context, req *flowerappv1.OrderAssignFloristRequest) (*flowerappv1.Order, error) {
	florist := req.GetFloristId()
	out, err := s.uc.Update(ctx, req.GetId(), order.UpdateFields{FloristID: &florist})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) Delete(ctx context.Context, req *flowerappv1.OrderDeleteRequest) (*flowerappv1.OrderDeleteResponse, error) {
	err := s.uc.Delete(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.OrderDeleteResponse{Message: "Order deleted"}, nil
}

