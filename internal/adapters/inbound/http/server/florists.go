package server

import (
	"fmt"
	"net/http"
	"strings"

	"FlowerApplication/internal/usecase/errs"
	floristUC "FlowerApplication/internal/usecase/florist"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleFloristProfile(c *gin.Context) {
	userValue, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "No token, authorization denied"})
		return
	}
	authUser := userValue.(AuthUser)

	userID := authUser.ID
	if _, err := primitive.ObjectIDFromHex(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FloristUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Florist usecase not configured"})
		return
	}
	user, err := a.FloristUC.Profile(ctx, userID)
	if err != nil {
		if err == errs.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"message": "Access denied. User is not a florist"})
			return
		}
		if err == errs.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	if string(user.Role) != "florist" {
		c.JSON(http.StatusForbidden, gin.H{"message": "Access denied. User is not a florist"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"shopName":     defaultString(user.ShopName, "My Flower Shop"),
		"email":        user.Email,
		"phone":        defaultString(user.Phone, ""),
		"city":         defaultString(user.City, ""),
		"address":      defaultString(user.Address, ""),
		"description":  defaultString(user.Description, ""),
		"rating":       user.Rating,
		"totalReviews": user.TotalReviews,
		"status":       defaultString(user.Status, "active"),
		"createdAt":    user.CreatedAt,
	})
}

func (a *App) handleUpdateFloristProfile(c *gin.Context) {
	userValue, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "No token, authorization denied"})
		return
	}
	authUser := userValue.(AuthUser)

	userID := authUser.ID
	if _, err := primitive.ObjectIDFromHex(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	var payload struct {
		ShopName    *string `json:"shopName"`
		Phone       *string `json:"phone"`
		Address     *string `json:"address"`
		Description *string `json:"description"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	if a.FloristUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Florist usecase not configured"})
		return
	}
	user, err := a.FloristUC.UpdateProfile(ctx, userID, floristUC.ProfilePatch{
		ShopName:    payload.ShopName,
		Phone:       payload.Phone,
		Address:     payload.Address,
		Description: payload.Description,
	})
	if err != nil {
		if err == errs.ErrUnauthorized {
			c.JSON(http.StatusForbidden, gin.H{"message": "Access denied. User is not a florist"})
			return
		}
		if err == errs.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"message": "User not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Profile updated successfully",
		"profile": gin.H{
			"shopName":     user.ShopName,
			"email":        user.Email,
			"phone":        user.Phone,
			"address":      user.Address,
			"description":  user.Description,
			"city":         user.City,
			"rating":       user.Rating,
			"totalReviews": user.TotalReviews,
			"status":       user.Status,
		},
	})
}

func (a *App) handleFloristStatistics(c *gin.Context) {
	userValue, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Access denied"})
		return
	}
	authUser := userValue.(AuthUser)
	userID := authUser.ID
	if _, err := primitive.ObjectIDFromHex(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FloristUC == nil {
		c.JSON(http.StatusForbidden, gin.H{"message": "Access denied"})
		return
	}
	out, err := a.FloristUC.Statistics(ctx, userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"message": "Access denied"})
		return
	}
	c.JSON(http.StatusOK, out)
}

func (a *App) handleFloristOrders(c *gin.Context) {
	userValue, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Access denied"})
		return
	}
	authUser := userValue.(AuthUser)
	userID := authUser.ID
	if _, err := primitive.ObjectIDFromHex(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FloristUC == nil || a.OrderUC == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"success": false, "message": "Access denied"})
		return
	}
	orders, err := a.FloristUC.Orders(ctx, userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"success": false, "message": "Access denied"})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, orders, true, false, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "orders": populated})
}

func (a *App) handleFloristFlowers(c *gin.Context) {
	userValue, ok := c.Get("user")
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Access denied"})
		return
	}
	authUser := userValue.(AuthUser)
	userID := authUser.ID
	if _, err := primitive.ObjectIDFromHex(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FloristUC == nil || a.FlowerUC == nil {
		c.JSON(http.StatusUnauthorized, gin.H{"message": "Access denied"})
		return
	}
	flowers, err := a.FloristUC.Flowers(ctx, userID)
	if err != nil {
		c.JSON(http.StatusForbidden, gin.H{"message": "Access denied"})
		return
	}
	populated, err := a.FlowerUC.PopulateForAPI(ctx, flowers, true, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	formatted := make([]gin.H, 0, len(populated))
	for _, fl := range populated {
		formatted = append(formatted, gin.H{
			"_id":         fl["_id"],
			"name":        fl["name"],
			"price":       fl["price"],
			"description": fl["description"],
			"image_url":   fl["image_url"],
			"available":   fl["available"],
			"categoryId":  fl["categoryId"],
			"floristId":   fl["floristId"],
			"city":        fl["city"],
			"createdAt":   fl["createdAt"],
			"updatedAt":   fl["updatedAt"],
		})
	}
	c.JSON(http.StatusOK, formatted)
}

func defaultString(value string, fallback string) string {
	if strings.TrimSpace(value) == "" {
		return fallback
	}
	return value
}

func formatMoney(value float64) string {
	return fmt.Sprintf("%.2f", value)
}
