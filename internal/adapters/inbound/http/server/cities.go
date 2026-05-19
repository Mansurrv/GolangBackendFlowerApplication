package server

import (
	"net/http"
	"strings"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/city"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleListCities(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.CityUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "City usecase not configured"})
		return
	}

	sort := strings.TrimSpace(c.Query("sort"))
	if sort == "" {
		sort = "name"
	}
	out, err := a.CityUC.List(ctx, city.ListOptions{Sort: sort})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	cities := make([]models.City, 0, len(out))
	for _, item := range out {
		var oid primitive.ObjectID
		if parsed, err := primitive.ObjectIDFromHex(item.ID); err == nil {
			oid = parsed
		}
		cities = append(cities, models.City{ID: oid, Name: item.Name, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt})
	}
	c.JSON(http.StatusOK, cities)
}

func (a *App) handleCreateCity(c *gin.Context) {
	var payload struct {
		Name string `json:"name"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	name := strings.TrimSpace(payload.Name)
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"message": "City name is required"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.CityUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "City usecase not configured"})
		return
	}

	out, err := a.CityUC.Create(ctx, name)
	if err != nil {
		switch err {
		case errs.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"message": "City name is required"})
		case errs.ErrAlreadyExists:
			c.JSON(http.StatusBadRequest, gin.H{"message": "City already exists"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		}
		return
	}

	var oid primitive.ObjectID
	if parsed, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		oid = parsed
	}
	c.JSON(http.StatusCreated, models.City{ID: oid, Name: out.Name, CreatedAt: out.CreatedAt, UpdatedAt: out.UpdatedAt})
}
