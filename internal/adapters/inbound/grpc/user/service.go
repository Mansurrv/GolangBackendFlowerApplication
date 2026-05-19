package user

import (
	"context"
	"strconv"

	grpccommon "FlowerApplication/internal/adapters/inbound/grpc/common"
	"FlowerApplication/internal/domain"
	adminUC "FlowerApplication/internal/usecase/admin"
	"FlowerApplication/internal/usecase/errs"
	floristUC "FlowerApplication/internal/usecase/florist"
	userUC "FlowerApplication/internal/usecase/user"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserService struct {
	flowerappv1.UnimplementedUserServiceServer
	uc *userUC.UseCase
}

func NewUser(uc *userUC.UseCase) *UserService { return &UserService{uc: uc} }

func toPBUser(u domain.User) *flowerappv1.User {
	return &flowerappv1.User{
		Id:           u.ID,
		Name:         u.Name,
		Email:        u.Email,
		Role:         string(u.Role),
		City:         u.City,
		Phone:        u.Phone,
		ShopName:     u.ShopName,
		Address:      u.Address,
		Description:  u.Description,
		Rating:       u.Rating,
		TotalReviews: int32(u.TotalReviews),
		Status:       u.Status,
		ProfileImage: u.ProfileImage,
		CreatedAt:    timestamppb.New(u.CreatedAt),
		UpdatedAt:    timestamppb.New(u.UpdatedAt),
	}
}

func (s *UserService) List(ctx context.Context, req *flowerappv1.UserListRequest) (*flowerappv1.UserListResponse, error) {
	out, err := s.uc.List(ctx, userUC.ListQuery{Q: req.GetQ(), Email: req.GetEmail(), Role: req.GetRole(), Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.UserListResponse{Users: make([]*flowerappv1.User, 0, len(out))}
	for _, u := range out {
		res.Users = append(res.Users, toPBUser(u))
	}
	return res, nil
}

func (s *UserService) Get(ctx context.Context, req *flowerappv1.UserGetRequest) (*flowerappv1.User, error) {
	out, err := s.uc.Get(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return toPBUser(out), nil
}

func (s *UserService) UpdateProfile(ctx context.Context, req *flowerappv1.UserUpdateProfileRequest) (*flowerappv1.UserUpdateProfileResponse, error) {
	patch := userUC.ProfilePatch{}
	if req.Name != nil {
		v := req.GetName()
		patch.Name = &v
	}
	if req.City != nil {
		v := req.GetCity()
		patch.City = &v
	}
	if req.Phone != nil {
		v := req.GetPhone()
		patch.Phone = &v
	}
	out, err := s.uc.UpdateProfile(ctx, req.GetUserId(), patch)
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.UserUpdateProfileResponse{Success: true, User: toPBUser(out)}, nil
}

type AdminService struct {
	flowerappv1.UnimplementedAdminServiceServer
	uc *adminUC.UseCase
}

func NewAdmin(uc *adminUC.UseCase) *AdminService { return &AdminService{uc: uc} }

func (s *AdminService) ListUsers(ctx context.Context, req *flowerappv1.AdminListUsersRequest) (*flowerappv1.AdminListUsersResponse, error) {
	out, err := s.uc.ListUsers(ctx, adminUC.ListQuery{Role: req.GetRole(), Status: req.GetStatus(), Q: req.GetQ(), Sort: req.GetSort(), Fields: req.GetFields()})
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	res := &flowerappv1.AdminListUsersResponse{Users: make([]*flowerappv1.User, 0, len(out))}
	for _, u := range out {
		res.Users = append(res.Users, toPBUser(u))
	}
	return res, nil
}

func (s *AdminService) UpdateUser(ctx context.Context, req *flowerappv1.AdminUpdateUserRequest) (*flowerappv1.User, error) {
	// proto map is string->string; convert to map[string]any as expected by usecase
	m := map[string]any{}
	for k, v := range req.GetUpdates() {
		m[k] = v
	}
	out, err := s.uc.UpdateUser(ctx, req.GetId(), m)
	if err != nil {
		// preserve Invalid role/status mapping to InvalidArgument
		if err == errs.ErrValidation {
			return nil, status.Error(codes.InvalidArgument, "invalid payload")
		}
		return nil, grpccommon.ToStatus(err)
	}
	return toPBUser(out), nil
}

func (s *AdminService) DeleteUser(ctx context.Context, req *flowerappv1.AdminDeleteUserRequest) (*flowerappv1.AdminDeleteUserResponse, error) {
	if req.GetActorId() != "" && req.GetActorId() == req.GetId() {
		return nil, status.Error(codes.InvalidArgument, "Admin cannot delete own account")
	}
	deleted, err := s.uc.DeleteUser(ctx, req.GetId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	if !deleted {
		return nil, status.Error(codes.NotFound, "User not found")
	}
	return &flowerappv1.AdminDeleteUserResponse{Message: "User deleted"}, nil
}

type FloristService struct {
	flowerappv1.UnimplementedFloristServiceServer
	uc *floristUC.UseCase
}

func NewFlorist(uc *floristUC.UseCase) *FloristService { return &FloristService{uc: uc} }

func (s *FloristService) Profile(ctx context.Context, req *flowerappv1.FloristProfileRequest) (*flowerappv1.FloristProfileResponse, error) {
	u, err := s.uc.Profile(ctx, req.GetUserId())
	if err != nil {
		if err == errs.ErrUnauthorized {
			return nil, status.Error(codes.PermissionDenied, "Access denied. User is not a florist")
		}
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.FloristProfileResponse{
		ShopName:     defaultString(u.ShopName, "My Flower Shop"),
		Email:        u.Email,
		Phone:        defaultString(u.Phone, ""),
		City:         defaultString(u.City, ""),
		Address:      defaultString(u.Address, ""),
		Description:  defaultString(u.Description, ""),
		Rating:       u.Rating,
		TotalReviews: int32(u.TotalReviews),
		Status:       defaultString(u.Status, "active"),
		CreatedAt:    timestamppb.New(u.CreatedAt),
	}, nil
}

func (s *FloristService) UpdateProfile(ctx context.Context, req *flowerappv1.FloristUpdateProfileRequest) (*flowerappv1.FloristUpdateProfileResponse, error) {
	patch := floristUC.ProfilePatch{}
	if req.ShopName != nil {
		v := req.GetShopName()
		patch.ShopName = &v
	}
	if req.Phone != nil {
		v := req.GetPhone()
		patch.Phone = &v
	}
	if req.Address != nil {
		v := req.GetAddress()
		patch.Address = &v
	}
	if req.Description != nil {
		v := req.GetDescription()
		patch.Description = &v
	}
	u, err := s.uc.UpdateProfile(ctx, req.GetUserId(), patch)
	if err != nil {
		if err == errs.ErrUnauthorized {
			return nil, status.Error(codes.PermissionDenied, "Access denied. User is not a florist")
		}
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.FloristUpdateProfileResponse{
		Message: "Profile updated successfully",
		Profile: map[string]string{
			"shopName":     u.ShopName,
			"email":        u.Email,
			"phone":        u.Phone,
			"address":      u.Address,
			"description":  u.Description,
			"city":         u.City,
			"rating":       formatFloat(u.Rating),
			"totalReviews": strconv.Itoa(u.TotalReviews),
			"status":       u.Status,
		},
	}, nil
}

func (s *FloristService) Statistics(ctx context.Context, req *flowerappv1.FloristStatisticsRequest) (*flowerappv1.FloristStatisticsResponse, error) {
	out, err := s.uc.Statistics(ctx, req.GetUserId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	return &flowerappv1.FloristStatisticsResponse{
		Success:             out["success"].(bool),
		TotalFlowers:        out["totalFlowers"].(int64),
		AvailableFlowers:    out["availableFlowers"].(int64),
		SoldOutFlowers:      out["soldOutFlowers"].(int64),
		TotalOrders:         out["totalOrders"].(int64),
		PendingOrders:       out["pendingOrders"].(int64),
		CompletedOrders:     out["completedOrders"].(int64),
		TotalRevenue:        out["totalRevenue"].(string),
		PopularCategory:     out["popularCategory"].(string),
		MostExpensiveFlower: out["mostExpensiveFlower"].(string),
		CheapestFlower:      out["cheapestFlower"].(string),
	}, nil
}

func (s *FloristService) Orders(ctx context.Context, req *flowerappv1.FloristOrdersRequest) (*flowerappv1.FloristOrdersResponse, error) {
	orders, err := s.uc.Orders(ctx, req.GetUserId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	out := make([]*flowerappv1.Order, 0, len(orders))
	for _, o := range orders {
		items := make([]*flowerappv1.OrderItemInline, 0, len(o.Items))
		for _, it := range o.Items {
			items = append(items, &flowerappv1.OrderItemInline{FlowerId: it.FlowerID, Quantity: int32(it.Quantity), Price: it.Price})
		}
		out = append(out, &flowerappv1.Order{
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
		})
	}
	return &flowerappv1.FloristOrdersResponse{Success: true, Orders: out}, nil
}

func (s *FloristService) Flowers(ctx context.Context, req *flowerappv1.FloristFlowersRequest) (*flowerappv1.FloristFlowersResponse, error) {
	flowers, err := s.uc.Flowers(ctx, req.GetUserId())
	if err != nil {
		return nil, grpccommon.ToStatus(err)
	}
	out := make([]*flowerappv1.Flower, 0, len(flowers))
	for _, f := range flowers {
		out = append(out, &flowerappv1.Flower{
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
		})
	}
	return &flowerappv1.FloristFlowersResponse{Flowers: out}, nil
}

func defaultString(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}

func formatFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}
