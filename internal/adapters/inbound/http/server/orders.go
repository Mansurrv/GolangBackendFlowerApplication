package server

import (
	"net/http"
	"strconv"
	"strings"

	"FlowerApplication/internal/domain"
	"FlowerApplication/internal/usecase/errs"
	"FlowerApplication/internal/usecase/order"
	"FlowerApplication/internal/adapters/inbound/http/server/models"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func (a *App) handleCreateOrder(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if strings.TrimSpace(order.UserID) == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "userId is required"})
		return
	}
	if len(order.Items) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "items are required"})
		return
	}
	if strings.TrimSpace(order.City) == "" {
		order.City = "Unknown"
	}
	if order.TotalPrice <= 0 {
		total := 0.0
		for _, item := range order.Items {
			if item.Quantity > 0 && item.Price > 0 {
				total += float64(item.Quantity) * item.Price
			}
		}
		if total > 0 {
			order.TotalPrice = total
		}
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	items := make([]domain.OrderItemInline, 0, len(order.Items))
	for _, it := range order.Items {
		items = append(items, domain.OrderItemInline{FlowerID: it.FlowerID, Quantity: it.Quantity, Price: it.Price})
	}

	created, err := a.OrderUC.Create(ctx, domain.Order{
		UserID:          order.UserID,
		FloristID:       order.FloristID,
		DeliverID:       order.DeliverID,
		Status:          order.Status,
		TotalPrice:      order.TotalPrice,
		City:            order.City,
		OrderNumber:     order.OrderNumber,
		DeliveryAddress: order.DeliveryAddress,
		Items:           items,
		CreatedAt:       order.CreatedAt,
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
		order.ID = oid
	}
	order.FloristID = created.FloristID
	order.DeliverID = created.DeliverID
	order.Status = created.Status
	order.TotalPrice = created.TotalPrice
	order.City = created.City
	order.OrderNumber = created.OrderNumber
	order.DeliveryAddress = created.DeliveryAddress
	order.CreatedAt = created.CreatedAt
	c.JSON(http.StatusCreated, order)
}

func (a *App) handleListOrders(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	out, err := a.OrderUC.List(ctx, order.ListQuery{
		Status:    strings.TrimSpace(c.Query("status")),
		UserID:    strings.TrimSpace(c.Query("userId")),
		FloristID: strings.TrimSpace(c.Query("floristId")),
		DeliverID: strings.TrimSpace(c.Query("deliverId")),
		Sort:      strings.TrimSpace(c.Query("sort")),
		Fields:    strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, out, true, true, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleOrdersByUser(c *gin.Context) {
	userId := c.Param("userId")
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	out, err := a.OrderUC.List(ctx, order.ListQuery{
		UserID: userId,
		Sort:   strings.TrimSpace(c.Query("sort")),
		Fields: strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, out, false, true, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleOrdersByFlorist(c *gin.Context) {
	floristId := c.Param("floristId")
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	out, err := a.OrderUC.List(ctx, order.ListQuery{
		FloristID: floristId,
		Sort:      strings.TrimSpace(c.Query("sort")),
		Fields:    strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, out, true, true, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleOrdersByDeliver(c *gin.Context) {
	deliverId := c.Param("deliverId")
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	out, err := a.OrderUC.List(ctx, order.ListQuery{
		DeliverID: deliverId,
		Sort:      strings.TrimSpace(c.Query("sort")),
		Fields:    strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, out, true, true, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleAvailableOrders(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	out, err := a.OrderUC.List(ctx, order.ListQuery{
		AvailableOnly: true,
		Sort:          strings.TrimSpace(c.Query("sort")),
		Fields:        strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, out, true, true, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleOrdersByFlower(c *gin.Context) {
	flowerId := c.Param("flowerId")
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	out, err := a.OrderUC.List(ctx, order.ListQuery{
		FlowerID: flowerId,
		Sort:     strings.TrimSpace(c.Query("sort")),
		Fields:   strings.TrimSpace(c.Query("fields")),
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, out, true, true, true)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, populated)
}

func (a *App) handleOrdersMissingFlorist(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	out, err := a.OrderUC.ListMissingFlorist(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	populated, err := a.OrderUC.PopulateForAPI(ctx, out, true, false, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	message := "All orders have floristId"
	if len(populated) > 0 {
		message = strconv.Itoa(len(populated)) + " orders need floristId"
	}

	c.JSON(http.StatusOK, gin.H{
		"count":   len(populated),
		"orders":  populated,
		"message": message,
	})
}

func (a *App) handleOrdersFixFlorist(c *gin.Context) {
	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	updatedCount, errorsList, err := a.OrderUC.FixMissingFlorist(ctx)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"updated": updatedCount,
		"errors":  errorsList,
		"message": "Updated " + strconv.Itoa(updatedCount) + " orders with floristId",
	})
}

func (a *App) handleUpdateOrderStatus(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resource id"})
		return
	}

	var payload struct {
		Status string `json:"status"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	updatedDomain, err := a.OrderUC.Update(ctx, id, order.UpdateFields{Status: &payload.Status})
	if err != nil {
		if err == errs.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orderToModel(updatedDomain))
}

func (a *App) handleAssignDeliver(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resource id"})
		return
	}

	var payload struct {
		DeliverID string `json:"deliverId"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	updatedDomain, err := a.OrderUC.Update(ctx, id, order.UpdateFields{DeliverID: &payload.DeliverID})
	if err != nil {
		if err == errs.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orderToModel(updatedDomain))
}

func (a *App) handleAssignFlorist(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resource id"})
		return
	}

	var payload struct {
		FloristID string `json:"floristId"`
	}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	updatedDomain, err := a.OrderUC.Update(ctx, id, order.UpdateFields{FloristID: &payload.FloristID})
	if err != nil {
		if err == errs.ErrNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Order not found"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, orderToModel(updatedDomain))
}

func (a *App) handleDeleteOrder(c *gin.Context) {
	id := strings.TrimSpace(c.Param("id"))
	if _, err := primitive.ObjectIDFromHex(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid resource id"})
		return
	}

	ctx, cancel := withTimeout(c.Request.Context())
	defer cancel()

	if a.OrderUC == nil {
		c.JSON(http.StatusInternalServerError, gin.H{"message": "Order usecase not configured"})
		return
	}

	err := a.OrderUC.Delete(ctx, id)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Order deleted"})
}

func orderToModel(o domain.Order) models.Order {
	var oid primitive.ObjectID
	if parsed, err := primitive.ObjectIDFromHex(o.ID); err == nil {
		oid = parsed
	}
	items := make([]models.OrderItemInline, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, models.OrderItemInline{FlowerID: it.FlowerID, Quantity: it.Quantity, Price: it.Price})
	}
	return models.Order{
		ID:              oid,
		UserID:          o.UserID,
		FloristID:       o.FloristID,
		DeliverID:       o.DeliverID,
		Status:          o.Status,
		TotalPrice:      o.TotalPrice,
		City:            o.City,
		OrderNumber:     o.OrderNumber,
		DeliveryAddress: o.DeliveryAddress,
		Items:           items,
		CreatedAt:       o.CreatedAt,
	}
}
