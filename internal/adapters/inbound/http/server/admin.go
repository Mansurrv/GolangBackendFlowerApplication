package server

import (
	"net/http"
	"strings"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/admin"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleAdminListUsers(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.AdminUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Admin usecase not configured"})
		return
	}
	out, err := a.AdminUC.ListUsers(ctx, admin.ListQuery{
		Role:   strings.TrimSpace(c.Query("role")),
		Status: strings.TrimSpace(c.Query("status")),
		Q:      strings.TrimSpace(c.Query("q")),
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
			Status:       u.Status,
			ProfileImage: u.ProfileImage,
			LastActivity: u.LastActivity,
			VehicleType:  u.VehicleType,
			Rating:       u.Rating,
			TotalReviews: u.TotalReviews,
			CreatedAt:    u.CreatedAt,
			UpdatedAt:    u.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, users)
}

func (a *App) handleAdminUpdateUser(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.AdminUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Admin usecase not configured"})
		return
	}
	u, err := a.AdminUC.UpdateUser(ctx, id, payload)
	if err != nil {
		switch err {
		case errs.ErrValidation:
			// сохраняем сообщения старого handler'а
			if role, ok := payload["role"].(string); ok && role != "" {
				c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid role"})
				return
			}
			if status, ok := payload["status"].(string); ok && status != "" {
				c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid status"})
				return
			}
			c.JSON(http.StatusBadRequest, gin.H{"message": "No valid fields provided"})
		case errs.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		}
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
		Status:       u.Status,
		ProfileImage: u.ProfileImage,
		LastActivity: u.LastActivity,
		VehicleType:  u.VehicleType,
		Rating:       u.Rating,
		TotalReviews: u.TotalReviews,
		CreatedAt:    u.CreatedAt,
		UpdatedAt:    u.UpdatedAt,
	})
}

func (a *App) handleAdminDeleteUser(c *gin.Context) {
	userID := c.Param("id")
	userValue, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "No token, authorization denied"})
		return
	}
	authUser := userValue.(AuthUser)
	if authUser.ID == userID {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Admin cannot delete own account"})
		return
	}

	if _, err := primitive.ObjectIDFromHex(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.AdminUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Admin usecase not configured"})
		return
	}
	deleted, err := a.AdminUC.DeleteUser(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "User deleted"})
}
