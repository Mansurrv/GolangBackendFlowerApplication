package server

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleListPromotions(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.PromotionUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Promotion usecase not configured"})
		return
	}
	includeAll := strings.ToLower(c.Query("all")) == "true"
	out, err := a.PromotionUC.List(ctx, includeAll, strings.TrimSpace(c.Query("sort")), strings.TrimSpace(c.Query("fields")))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	promotions := make([]models.Promotion, 0, len(out))
	for _, p := range out {
		var oid primitive.ObjectID
		if parsed, err := primitive.ObjectIDFromHex(p.ID); err == nil {
			oid = parsed
		}
		promotions = append(promotions, models.Promotion{
			ID:        oid,
			Title:     p.Title,
			Subtitle:  p.Subtitle,
			ImageURL:  p.ImageURL,
			IsActive:  p.IsActive,
			SortOrder: p.SortOrder,
			CreatedAt: p.CreatedAt,
			UpdatedAt: p.UpdatedAt,
		})
	}
	c.JSON(http.StatusOK, promotions)
}

func (a *App) handleCreatePromotion(c *gin.Context) {
	var payload struct {
		Title     string      `json:"title"`
		Subtitle  string      `json:"subtitle"`
		ImageURL  string      `json:"imageUrl"`
		IsActive  *bool       `json:"isActive"`
		SortOrder interface{} `json:"sortOrder"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	title := strings.TrimSpace(payload.Title)
	imageURL := strings.TrimSpace(payload.ImageURL)
	if title == "" || imageURL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Title and imageUrl are required"})
		return
	}

	sortOrder := 0
	switch value := payload.SortOrder.(type) {
	case float64:
		sortOrder = int(value)
	case string:
		if parsed, err := strconv.Atoi(value); err == nil {
			sortOrder = parsed
		}
	}

	isActive := true
	if payload.IsActive != nil {
		isActive = *payload.IsActive
	}

	promotion := models.Promotion{
		Title:     title,
		Subtitle:  strings.TrimSpace(payload.Subtitle),
		ImageURL:  imageURL,
		IsActive:  isActive,
		SortOrder: sortOrder,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.PromotionUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Promotion usecase not configured"})
		return
	}

	out, err := a.PromotionUC.Create(ctx, promotion.Title, promotion.Subtitle, promotion.ImageURL, promotion.IsActive, promotion.SortOrder)
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Title and imageUrl are required"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if oid, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		promotion.ID = oid
	}

	c.JSON(http.StatusCreated, promotion)
}

func (a *App) handleDeletePromotion(c *gin.Context) {
	id := c.Param("id")
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.PromotionUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Promotion usecase not configured"})
		return
	}

	deleted, err := a.PromotionUC.Delete(ctx, id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"message": "Promotion not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Promotion deleted"})
}
