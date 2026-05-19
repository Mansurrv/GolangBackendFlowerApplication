package server

import (
	"net/http"
	"strings"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/category"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleCreateCategory(c *gin.Context) {
	var payload models.Category
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if payload.Name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.CategoryUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Category usecase not configured"})
		return
	}

	out, err := a.CategoryUC.Create(ctx, payload.Name)
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Name is required"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if oid, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		payload.ID = oid
	}
	c.JSON(http.StatusCreated, payload)
}

func (a *App) handleListCategories(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.CategoryUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Category usecase not configured"})
		return
	}

	sort := strings.TrimSpace(c.Query("sort"))
	if sort == "" {
		sort = "name"
	}
	out, err := a.CategoryUC.List(ctx, category.ListOptions{Sort: sort})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	categories := make([]models.Category, 0, len(out))
	for _, item := range out {
		var oid primitive.ObjectID
		if parsed, err := primitive.ObjectIDFromHex(item.ID); err == nil {
			oid = parsed
		}
		categories = append(categories, models.Category{ID: oid, Name: item.Name})
	}
	c.JSON(http.StatusOK, categories)
}

func (a *App) handleGetCategory(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.CategoryUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Category usecase not configured"})
		return
	}

	out, err := a.CategoryUC.Get(ctx, strings.TrimSpace(c.Param("id")))
	if err != nil {
		switch err {
		case errs.ErrValidation:
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		case errs.ErrNotFound:
			c.JSON(http.StatusNotFound, gin.H{"message": "Not found"})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		}
		return
	}

	var oid primitive.ObjectID
	if parsed, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		oid = parsed
	}
	c.JSON(http.StatusOK, models.Category{ID: oid, Name: out.Name})
}

func (a *App) handleDeleteCategory(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.CategoryUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Category usecase not configured"})
		return
	}

	err := a.CategoryUC.Delete(ctx, strings.TrimSpace(c.Param("id")))
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Category deleted"})
}
