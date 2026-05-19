package health

import (
	"context"

	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
)

type Service struct {
	flowerappv1.UnimplementedHealthServiceServer
}

func New() *Service {
	return &Service{}
}

func (s *Service) Check(ctx context.Context, _ *flowerappv1.HealthCheckRequest) (*flowerappv1.HealthCheckResponse, error) {
	_ = ctx
	return &flowerappv1.HealthCheckResponse{Status: flowerappv1.HealthCheckResponse_SERVING}, nil
}

