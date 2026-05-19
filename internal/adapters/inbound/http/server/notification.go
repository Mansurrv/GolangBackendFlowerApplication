package server

import (
	"net/http"
	"strings"
	"time"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleCreateNotification(c *gin.Context) {
	var input struct {
		ToUser   string `json:"to_user"`
		FromUser string `json:"from_user"`
		Message  string `json:"message"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}

	message := strings.TrimSpace(input.Message)
	if message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "message is required"})
		return
	}

	fromID := ""
	if userValue, ok := c.Get("user"); ok {
		if authUser, ok := userValue.(AuthUser); ok && strings.TrimSpace(authUser.ID) != "" {
			fromID = authUser.ID
		}
	}
	if fromID == "" {
		fromID = strings.TrimSpace(input.FromUser)
	}
	if fromID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "from_user is required"})
		return
	}

	fromObjID, err := primitive.ObjectIDFromHex(fromID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid sender id"})
		return
	}

	toObjID, err := primitive.ObjectIDFromHex(input.ToUser)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	notification := models.Notification{
		FromUser:  fromObjID,
		ToUser:    toObjID,
		Message:   message,
		CreatedAt: time.Now().Unix(),
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.NotificationUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create notification"})
		return
	}
	out, err := a.NotificationUC.Create(ctx, input.ToUser, fromID, message)
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to create notification"})
		return
	}
	if oid, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		notification.ID = oid
	}

	c.JSON(http.StatusOK, notification)
}

func (a *App) handleGetMyNotifications(c *gin.Context) {

	userID := ""
	if userValue, ok := c.Get("user"); ok {
		if authUser, ok := userValue.(AuthUser); ok && strings.TrimSpace(authUser.ID) != "" {
			userID = authUser.ID
		}
	}
	if userID == "" {
		userID = strings.TrimSpace(c.Query("to_user"))
		if userID == "" {
			userID = strings.TrimSpace(c.Query("userId"))
		}
	}
	if userID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "to_user is required"})
		return
	}

	userObjID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid user id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	_ = userObjID
	if a.NotificationUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch"})
		return
	}
	out, err := a.NotificationUC.List(ctx, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch"})
		return
	}
	resp, err := a.NotificationUC.PopulateForAPI(ctx, out)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}

func (a *App) handleDeleteNotification(c *gin.Context) {
	rawID := strings.TrimSpace(c.Param("id"))
	if rawID == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid notification id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.NotificationUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "notification not found"})
		return
	}

	deleted, err := a.NotificationUC.Delete(ctx, rawID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if !deleted {
		c.JSON(http.StatusNotFound, gin.H{"error": "notification not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"success": true})
}
