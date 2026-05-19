package server

import (
	"net/http"
	"time"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type routeInput struct {
	OrderID    string `json:"orderId"`
	StartPoint string `json:"startPoint"`
	EndPoint   string `json:"endPoint"`
}

func (a *App) handleCreateRoute(c *gin.Context) {
	var payload routeInput
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	orderID, err := primitive.ObjectIDFromHex(payload.OrderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid orderId"})
		return
	}

	route := models.Route{
		OrderID:    orderID,
		StartPoint: payload.StartPoint,
		EndPoint:   payload.EndPoint,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.RouteUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Route usecase not configured"})
		return
	}
	out, err := a.RouteUC.Create(ctx, payload.OrderID, payload.StartPoint, payload.EndPoint)
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid orderId"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if oid, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		route.ID = oid
	}

	c.JSON(http.StatusCreated, route)
}

func (a *App) handleRouteByOrder(c *gin.Context) {
	orderID := c.Param("orderId")
	if _, err := primitive.ObjectIDFromHex(orderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.RouteUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Route usecase not configured"})
		return
	}
	out, err := a.RouteUC.GetByOrderID(ctx, orderID)
	if err != nil {
		if err == errs.ErrNotFound {
			c.JSON(http.StatusOK, nil)
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	var rid primitive.ObjectID
	var oid primitive.ObjectID
	if parsed, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		rid = parsed
	}
	if parsed, err := primitive.ObjectIDFromHex(out.OrderID); err == nil {
		oid = parsed
	}
	c.JSON(http.StatusOK, models.Route{
		ID:         rid,
		OrderID:    oid,
		StartPoint: out.StartPoint,
		EndPoint:   out.EndPoint,
		CreatedAt:  out.CreatedAt,
		UpdatedAt:  out.UpdatedAt,
	})
}
