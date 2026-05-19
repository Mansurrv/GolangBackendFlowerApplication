package server

import (
	"net/http"
	"time"

	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"FlowerApplication/internal/usecase/errs"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type orderItemInput struct {
	OrderID  string  `json:"orderId"`
	FlowerID string  `json:"flowerId"`
	Quantity int     `json:"quantity"`
	Price    float64 `json:"price"`
}

func (a *App) handleCreateOrderItem(c *gin.Context) {
	var payload orderItemInput
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
		return
	}

	orderID, err := primitive.ObjectIDFromHex(payload.OrderID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid orderId"})
		return
	}
	flowerID, err := primitive.ObjectIDFromHex(payload.FlowerID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid flowerId"})
		return
	}

	item := models.OrderItem{
		OrderID:   orderID,
		FlowerID:  flowerID,
		Quantity:  payload.Quantity,
		Price:     payload.Price,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderItemUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "OrderItem usecase not configured"})
		return
	}
	out, err := a.OrderItemUC.Create(ctx, payload.OrderID, payload.FlowerID, payload.Quantity, payload.Price)
	if err != nil {
		if err == errs.ErrValidation {
			c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid orderId"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	if oid, err := primitive.ObjectIDFromHex(out.ID); err == nil {
		item.ID = oid
	}

	c.JSON(http.StatusCreated, item)
}

func (a *App) handleOrderItemsByOrder(c *gin.Context) {
	orderID := c.Param("orderId")
	if _, err := primitive.ObjectIDFromHex(orderID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"message": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderItemUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "OrderItem usecase not configured"})
		return
	}
	out, err := a.OrderItemUC.ListByOrder(ctx, orderID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	resp, err := a.OrderItemUC.PopulateForAPI(ctx, out)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, resp)
}
