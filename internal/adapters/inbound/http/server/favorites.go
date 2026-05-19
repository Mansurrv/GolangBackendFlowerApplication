package server

import (
	"net/http"
	"time"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type favoriteInput struct {
	UserID   string `json:"userId"`
	FlowerID string `json:"flowerId"`
}

func (a *App) handleCreateFavorite(c *gin.Context) {
	var payload favoriteInput
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	userID, err := primitive.ObjectIDFromHex(payload.UserID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid userId"})
		return
	}

	flowerID, err := primitive.ObjectIDFromHex(payload.FlowerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid flowerId"})
		return
	}

	favorite := models.Favorite{
		UserID:    userID,
		FlowerID:  flowerID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FavoriteUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Favorite usecase not configured"})
		return
	}
	out, err := a.FavoriteUC.Create(ctx, payload.UserID, payload.FlowerID)
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid userId"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if oid, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		favorite.ID = oid
	}

	c.JSON(http.StatusCreated, favorite)
}

func (a *App) handleFavoritesByUser(c *gin.Context) {
	userID := c.Param("userId")
	if _, err := primitive.ObjectIDFromHex(userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FavoriteUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Favorite usecase not configured"})
		return
	}
	out, err := a.FavoriteUC.ListByUser(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	resp, err := a.FavoriteUC.PopulateForAPI(ctx, out)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (a *App) handleDeleteFavorite(c *gin.Context) {
	id := c.Param("id")
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.FavoriteUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Favorite usecase not configured"})
		return
	}
	if err := a.FavoriteUC.Delete(ctx, id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Favorite removed"})
}
