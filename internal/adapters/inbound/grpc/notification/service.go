package notification

import (
	"context"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/notification"
	"FlowerApplication/internal/usecase/errs"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
)

type Service struct {
	flowerappv1.UnimplementedNotificationServiceServer
	uc *notification.UseCase
}

func New(uc *notification.UseCase) *Service {
	return &Service{uc: uc}
}

func toPB(n domain.Notification) *flowerappv1.Notification {
	return &flowerappv1.Notification{
		Id:        n.ID,
		FromUser:  n.FromUser,
		ToUser:    n.ToUser,
		Message:   n.Message,
		CreatedAt: n.CreatedAt,
	}
}

func (s *Service) Create(ctx context.Context, req *flowerappv1.NotificationCreateRequest) (*flowerappv1.Notification, error) {
	out, err := s.uc.Create(ctx, req.GetToUser(), req.GetFromUser(), req.GetMessage())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPB(out), nil
}

func (s *Service) My(ctx context.Context, req *flowerappv1.NotificationMyRequest) (*flowerappv1.NotificationMyResponse, error) {
	out, err := s.uc.List(ctx, req.GetToUser())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.NotificationMyResponse{Notifications: make([]*flowerappv1.Notification, 0, len(out))}
	for _, n := range out {
		res.Notifications = append(res.Notifications, toPB(n))
	}
	return res, nil
}

func (s *Service) Delete(ctx context.Context, req *flowerappv1.NotificationDeleteRequest) (*flowerappv1.NotificationDeleteResponse, error) {
	deleted, err := s.uc.Delete(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	if !deleted {
		return nil, grpccommon.ToStatus(errs.ErrNotFound)
	}
	return &flowerappv1.NotificationDeleteResponse{Success: true}, nil
}
