package auth

import (
	"context"

	"FlowerApplication/internal/usecase/auth"
	"FlowerApplication/internal/usecase/errs"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Service struct {
	flowerappv1.UnimplementedAuthServiceServer
	uc *auth.UseCase
}

func New(uc *auth.UseCase) *Service {
	return &Service{uc: uc}
}

func (s *Service) Register(ctx context.Context, req *flowerappv1.AuthRegisterRequest) (*flowerappv1.AuthRegisterResponse, error) {
	out, err := s.uc.Register(ctx, auth.RegisterInput{
		Name:     req.GetName(),
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
		City:     req.GetCity(),
		Role:     req.GetRole(),
		Phone:    req.GetPhone(),
		ShopName: req.GetShopName(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &flowerappv1.AuthRegisterResponse{
		Id:       out.ID,
		Name:     out.Name,
		Email:    out.Email,
		Role:     out.Role,
		City:     out.City,
		Phone:    out.Phone,
		ShopName: out.ShopName,
	}, nil
}

func (s *Service) Login(ctx context.Context, req *flowerappv1.AuthLoginRequest) (*flowerappv1.AuthLoginResponse, error) {
	out, err := s.uc.Login(ctx, auth.LoginInput{
		Email:    req.GetEmail(),
		Password: req.GetPassword(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &flowerappv1.AuthLoginResponse{
		Token: out.Token,
		Id:    out.User.ID,
		Name:  out.User.Name,
		Email: out.User.Email,
		Role:  out.User.Role,
		City:  out.User.City,
	}, nil
}

func (s *Service) ResetPassword(ctx context.Context, req *flowerappv1.AuthResetPasswordRequest) (*flowerappv1.AuthResetPasswordResponse, error) {
	err := s.uc.ResetPassword(ctx, auth.ResetPasswordInput{
		Email:       req.GetEmail(),
		NewPassword: req.GetNewPassword(),
	})
	if err != nil {
		return nil, toStatus(err)
	}
	return &flowerappv1.AuthResetPasswordResponse{Message: "Password updated successfully"}, nil
}

func toStatus(err error) error {
	switch err {
	case errs.ErrValidation:
		return status.Error(codes.InvalidArgument, err.Error())
	case errs.ErrAlreadyExists:
		return status.Error(codes.AlreadyExists, err.Error())
	case errs.ErrNotFound:
		return status.Error(codes.NotFound, err.Error())
	case errs.ErrUnauthorized:
		return status.Error(codes.Unauthenticated, err.Error())
	case errs.ErrHashFailed, errs.ErrTokenIssueFailed:
		return status.Error(codes.Internal, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}
