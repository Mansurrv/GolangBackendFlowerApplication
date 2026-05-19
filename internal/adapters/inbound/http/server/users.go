package server

import (
	"net/http"
	"strings"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/errs"
	userUC "FlowerApplication/internal/usecase/user"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleListUsers(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.UserUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "User usecase not configured"})
		return
	}
	out, err := a.UserUC.List(ctx, userUC.ListQuery{
		Q:      strings.TrimSpace(c.Query("q")),
		Email:  strings.TrimSpace(c.Query("email")),
		Role:   strings.TrimSpace(c.Query("role")),
		Sort:   strings.TrimSpace(c.Query("sort")),
		Fields: strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	users := make([]models.User, 0, len(out))
	for _, u := range out {
		var oid primitive.ObjectID
		if parsed, err := primitive.ObjectIDFromHex(u.ID); err == nil {
			oid = parsed
		}
		users = append(users, models.User{
			ID:           oid,
			Name:         u.Name,
			Email:        u.Email,
			Role:         string(u.Role),
			City:         u.City,
			Phone:        u.Phone,
			ShopName:     u.ShopName,
			Address:      u.Address,
			Description:  u.Description,
			Rating:       u.Rating,
			TotalReviews: u.TotalReviews,
			Status:       u.Status,
			ProfileImage: u.ProfileImage,
			LastActivity: u.LastActivity,
			VehicleType:  u.VehicleType,
			CreatedAt:    u.CreatedAt,
			UpdatedAt:    u.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, users)
}

func (a *App) handleGetUser(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.UserUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "User usecase not configured"})
		return
	}

	u, err := a.UserUC.Get(ctx, id)
	if err != nil {
		if err == errs.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "Пользователь не найден"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	if string(u.Role) != "user" {
		c.JSON(http.StatusForbidden, gin.H{"message": "Доступ запрещен. Только пользователи с ролью 'user'"})
		return
	}

	var oid primitive.ObjectID
	if parsed, err := primitive.ObjectIDFromHex(u.ID); err == nil {
		oid = parsed
	}
	c.JSON(http.StatusOK, models.User{
		ID:           oid,
		Name:         u.Name,
		Email:        u.Email,
		Role:         string(u.Role),
		City:         u.City,
		Phone:        u.Phone,
		ShopName:     u.ShopName,
		Address:      u.Address,
		Description:  u.Description,
		Rating:       u.Rating,
		TotalReviews: u.TotalReviews,
		Status:       u.Status,
		ProfileImage: u.ProfileImage,
		LastActivity: u.LastActivity,
		VehicleType:  u.VehicleType,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	})
}

func (a *App) handleUpdateUserProfile(c *gin.Context) {
	userValue, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "No token, authorization denied"})
		return
	}
	authUser, ok := userValue.(AuthUser)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "No token, authorization denied"})
		return
	}

	var payload struct {
		Name  *string `json:"name"`
		City  *string `json:"city"`
		Phone *string `json:"phone"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if _, err := primitive.ObjectIDFromHex(authUser.ID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.UserUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "User usecase not configured"})
		return
	}

	u, err := a.UserUC.UpdateProfile(ctx, authUser.ID, userUC.ProfilePatch{
		Name:  payload.Name,
		City:  payload.City,
		Phone: payload.Phone,
	})
	if err != nil {
		if err == errs.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"user": gin.H{
			"id":    u.ID,
			"name":  u.Name,
			"email": u.Email,
			"role":  string(u.Role),
			"city":  u.City,
			"phone": u.Phone,
		},
	})
}
