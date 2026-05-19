package server

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
	"FlowerApplication/internal/usecase/flower"
	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type flowerInput struct {
	Name        string  `json:"name"`
	Price       float64 `json:"price"`
	Description string  `json:"description"`
	ImageURL    string  `json:"image_url"`
	ImageAlt    string  `json:"imageUrl"`
	Available   *bool   `json:"available"`
	CategoryID  string  `json:"categoryId"`
	FloristID   string  `json:"floristId"`
	City        string  `json:"city"`
}

func (a *App) handleCreateFlower(c *gin.Context) {
	var payload flowerInput
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	categoryID := primitive.NilObjectID
	if payload.CategoryID != "" {
		id, err := primitive.ObjectIDFromHex(payload.CategoryID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid categoryId"})
			return
		}
		categoryID = id
	}

	floristID := primitive.NilObjectID
	if payload.FloristID != "" {
		id, err := primitive.ObjectIDFromHex(payload.FloristID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid floristId"})
			return
		}
		floristID = id
	}

	imageURL := strings.TrimSpace(payload.ImageURL)
	if imageURL == "" {
		imageURL = strings.TrimSpace(payload.ImageAlt)
	}

	available := false
	if payload.Available != nil {
		available = *payload.Available
	}

	flower := models.Flower{
		Name:        strings.TrimSpace(payload.Name),
		Price:       payload.Price,
		Description: strings.TrimSpace(payload.Description),
		ImageURL:    imageURL,
		Available:   available,
		CategoryID:  categoryID,
		FloristID:   floristID,
		City:        strings.TrimSpace(payload.City),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	created, err := a.FlowerUC.Create(ctx, domain.Flower{
		Name:        flower.Name,
		Price:       flower.Price,
		Description: flower.Description,
		ImageURL:    flower.ImageURL,
		Available:   flower.Available,
		CategoryID:  payload.CategoryID,
		FloristID:   payload.FloristID,
		City:        flower.City,
		CreatedAt:   flower.CreatedAt,
		UpdatedAt:   flower.UpdatedAt,
	})
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation error"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if oid, err := primitive.ObjectIDFromHex(created.ID); err == nil {
		flower.ID = oid
	}
	c.JSON(http.StatusCreated, flower)
}

func (a *App) handleListFlowers(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	q := strings.TrimSpace(c.Query("q"))
	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	if categoryRaw := strings.TrimSpace(c.Query("categoryId")); categoryRaw != "" {
		if _, err := primitive.ObjectIDFromHex(categoryRaw); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid categoryId"})
			return
		}
	}

	if floristRaw := strings.TrimSpace(c.Query("floristId")); floristRaw != "" {
		if _, err := primitive.ObjectIDFromHex(floristRaw); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid floristId"})
			return
		}
	}

	var availablePtr *bool
	if availableRaw := c.Query("available"); availableRaw != "" {
		available := strings.ToLower(availableRaw) == "true"
		availablePtr = &available
	}

	minPrice := strings.TrimSpace(c.Query("minPrice"))
	maxPrice := strings.TrimSpace(c.Query("maxPrice"))
	var minPricePtr *float64
	var maxPricePtr *float64
	if minPrice != "" {
		if value, err := strconv.ParseFloat(minPrice, 64); err == nil {
			minPricePtr = &value
		}
	}
	if maxPrice != "" {
		if value, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			maxPricePtr = &value
		}
	}

	out, err := a.FlowerUC.List(ctx, flower.ListQuery{
		Q:          q,
		CategoryID: strings.TrimSpace(c.Query("categoryId")),
		FloristID:  strings.TrimSpace(c.Query("floristId")),
		City:       strings.TrimSpace(c.Query("city")),
		Available:  availablePtr,
		MinPrice:   minPricePtr,
		MaxPrice:   maxPricePtr,
		Sort:       strings.TrimSpace(c.Query("sort")),
		Fields:     strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation error"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	populated, err := a.FlowerUC.PopulateForAPI(ctx, out, true, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleAdvancedFlowerSearch(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	q := strings.TrimSpace(c.Query("q"))

	minPrice := strings.TrimSpace(c.Query("minPrice"))
	maxPrice := strings.TrimSpace(c.Query("maxPrice"))
	var minPricePtr *float64
	var maxPricePtr *float64
	if minPrice != "" {
		if value, err := strconv.ParseFloat(minPrice, 64); err == nil {
			minPricePtr = &value
		}
	}
	if maxPrice != "" {
		if value, err := strconv.ParseFloat(maxPrice, 64); err == nil {
			maxPricePtr = &value
		}
	}

	var availablePtr *bool
	if availableRaw := c.Query("available"); availableRaw != "" {
		available := strings.ToLower(availableRaw) == "true"
		availablePtr = &available
	}

	out, err := a.FlowerUC.AdvancedSearch(ctx, flower.AdvancedSearchQuery{
		Q:         q,
		Category:  strings.TrimSpace(c.Query("category")),
		Available: availablePtr,
		MinPrice:  minPricePtr,
		MaxPrice:  maxPricePtr,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.FlowerUC.PopulateForAPI(ctx, out, true, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(populated),
		"flowers": populated,
	})
}

func (a *App) handlePopularFlowers(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	out, err := a.FlowerUC.Popular(ctx, 10)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.FlowerUC.PopulateForAPI(ctx, out, true, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(populated),
		"flowers": populated,
	})
}

func (a *App) handleFlowerSearch(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	if q == "" {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"count":   0,
			"flowers": []gin.H{},
		})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	out, err := a.FlowerUC.Search(ctx, flower.SearchQuery{Q: q})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.FlowerUC.PopulateForAPI(ctx, out, true, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"count":   len(populated),
		"flowers": populated,
	})
}

func (a *App) handleFlowersByCategory(c *gin.Context) {
	categoryID := strings.TrimSpace(c.Param("categoryId"))
	if _, err := primitive.ObjectIDFromHex(categoryID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	out, err := a.FlowerUC.ByCategory(ctx, categoryID, flower.ListQuery{
		Sort:   strings.TrimSpace(c.Query("sort")),
		Fields: strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.FlowerUC.PopulateForAPI(ctx, out, false, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleFlowersByCity(c *gin.Context) {
	city := c.Param("city")
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	out, err := a.FlowerUC.ByCity(ctx, city, flower.ListQuery{
		Sort:   strings.TrimSpace(c.Query("sort")),
		Fields: strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.FlowerUC.PopulateForAPI(ctx, out, false, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleUpdateFlower(c *gin.Context) {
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

	var patch flower.UpdatePatch

	if categoryRaw, ok := payload["categoryId"].(string); ok {
		categoryRaw = strings.TrimSpace(categoryRaw)
		if categoryRaw != "" {
			if _, err := primitive.ObjectIDFromHex(categoryRaw); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid categoryId"})
				return
			}
		}
		patch.CategoryID = &categoryRaw
	}

	if floristRaw, ok := payload["floristId"].(string); ok {
		floristRaw = strings.TrimSpace(floristRaw)
		if floristRaw != "" {
			if _, err := primitive.ObjectIDFromHex(floristRaw); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid floristId"})
				return
			}
		}
		patch.FloristID = &floristRaw
	}

	if name, ok := payload["name"].(string); ok {
		patch.Name = &name
	}
	if desc, ok := payload["description"].(string); ok {
		patch.Description = &desc
	}
	if city, ok := payload["city"].(string); ok {
		patch.City = &city
	}
	if price, ok := payload["price"].(float64); ok {
		patch.Price = &price
	}
	if available, ok := payload["available"].(bool); ok {
		patch.Available = &available
	}

	if imageAlt, ok := payload["imageUrl"].(string); ok && strings.TrimSpace(imageAlt) != "" {
		imageAlt = strings.TrimSpace(imageAlt)
		patch.ImageURL = &imageAlt
	} else if imageURL, ok := payload["image_url"].(string); ok {
		imageURL = strings.TrimSpace(imageURL)
		patch.ImageURL = &imageURL
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	updatedDomain, err := a.FlowerUC.Update(ctx, id, patch)
	if err != nil {
		switch err {
		case errs.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "Not found"})
		case errs.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		}
		return
	}

	var updated models.Flower
	if oid, err := primitive.ObjectIDFromHex(updatedDomain.ID); err == nil {
		updated.ID = oid
	}
	updated.Name = updatedDomain.Name
	updated.Price = updatedDomain.Price
	updated.Description = updatedDomain.Description
	updated.ImageURL = updatedDomain.ImageURL
	updated.Available = updatedDomain.Available
	if updatedDomain.CategoryID != "" {
		if oid, err := primitive.ObjectIDFromHex(updatedDomain.CategoryID); err == nil {
			updated.CategoryID = oid
		}
	}
	if updatedDomain.FloristID != "" {
		if oid, err := primitive.ObjectIDFromHex(updatedDomain.FloristID); err == nil {
			updated.FloristID = oid
		}
	}
	updated.City = updatedDomain.City
	updated.CreatedAt = updatedDomain.CreatedAt
	updated.UpdatedAt = updatedDomain.UpdatedAt

	c.JSON(http.StatusOK, updated)
}

func (a *App) handleDeleteFlower(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FlowerUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Flower usecase not configured"})
		return
	}

	if err := a.FlowerUC.Delete(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Flower deleted"})
}

// legacy implementation removed below
/*
	if categoryRaw, ok := payload["categoryId"].(string); ok && categoryRaw != "" {
		categoryID, err := primitive.ObjectIDFromHex(categoryRaw)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid categoryId"})
			return
		}
	}
*/
