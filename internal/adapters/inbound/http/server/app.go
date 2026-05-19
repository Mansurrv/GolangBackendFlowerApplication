package server

import (
	adminUC "FlowerApplication/internal/usecase/admin"
	authUC "FlowerApplication/internal/usecase/auth"
	categoryUC "FlowerApplication/internal/usecase/category"
	cityUC "FlowerApplication/internal/usecase/city"
	favoriteUC "FlowerApplication/internal/usecase/favorite"
	floristUC "FlowerApplication/internal/usecase/florist"
	flowerUC "FlowerApplication/internal/usecase/flower"
	notificationUC "FlowerApplication/internal/usecase/notification"
	orderUC "FlowerApplication/internal/usecase/order"
	orderItemUC "FlowerApplication/internal/usecase/orderitem"
	promotionUC "FlowerApplication/internal/usecase/promotion"
	routeUC "FlowerApplication/internal/usecase/route"
	userUC "FlowerApplication/internal/usecase/user"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type App struct {
	Store          *Store
	JWTSecret      []byte
	Env            string
	AuthUC         *authUC.UseCase
	CategoryUC     *categoryUC.UseCase
	CityUC         *cityUC.UseCase
	FlowerUC       *flowerUC.UseCase
	OrderUC        *orderUC.UseCase
	FavoriteUC     *favoriteUC.UseCase
	PromotionUC    *promotionUC.UseCase
	NotificationUC *notificationUC.UseCase
	RouteUC        *routeUC.UseCase
	UserUC         *userUC.UseCase
	AdminUC        *adminUC.UseCase
	FloristUC      *floristUC.UseCase
	OrderItemUC    *orderItemUC.UseCase
}

func NewApp(
	store *Store,
	jwtSecret []byte,
	env string,
	authUseCase *authUC.UseCase,
	categoryUseCase *categoryUC.UseCase,
	cityUseCase *cityUC.UseCase,
	flowerUseCase *flowerUC.UseCase,
	orderUseCase *orderUC.UseCase,
	favoriteUseCase *favoriteUC.UseCase,
	promotionUseCase *promotionUC.UseCase,
	notificationUseCase *notificationUC.UseCase,
	routeUseCase *routeUC.UseCase,
	userUseCase *userUC.UseCase,
	adminUseCase *adminUC.UseCase,
	floristUseCase *floristUC.UseCase,
	orderItemUseCase *orderItemUC.UseCase,
) *App {
	return &App{
		Store:          store,
		JWTSecret:      jwtSecret,
		Env:            env,
		AuthUC:         authUseCase,
		CategoryUC:     categoryUseCase,
		CityUC:         cityUseCase,
		FlowerUC:       flowerUseCase,
		OrderUC:        orderUseCase,
		FavoriteUC:     favoriteUseCase,
		PromotionUC:    promotionUseCase,
		NotificationUC: notificationUseCase,
		RouteUC:        routeUseCase,
		UserUC:         userUseCase,
		AdminUC:        adminUseCase,
		FloristUC:      floristUseCase,
		OrderItemUC:    orderItemUseCase,
	}
}

func (a *App) Router() *gin.Engine {
	if a.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Logger(), gin.Recovery(), a.corsMiddleware())

	r.GET("/", func(c *gin.Context) {
		c.String(200, "Flower Shop API is running")
	})
	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	api := r.Group("/api")
	v1 := r.Group("/api/v1")

	a.registerRoutes(api)
	a.registerRoutes(v1)

	r.NoRoute(func(c *gin.Context) {
		c.JSON(404, gin.H{"message": "Not Found - " + c.Request.URL.Path})
	})

	return r
}

func (a *App) registerRoutes(rg *gin.RouterGroup) {
	if a.AuthUC != nil {
		auth := rg.Group("/auth")
		auth.POST("/register", a.handleAuthRegister)
		auth.POST("/login", a.handleAuthLogin)
		auth.POST("/reset-password", a.handleResetPassword)
	}

	if a.CategoryUC != nil {
		categories := rg.Group("/categories")
		categories.POST("/", a.handleCreateCategory)
		categories.GET("/", a.handleListCategories)
		categories.GET("/:id", a.handleGetCategory)
		categories.DELETE("/:id", a.handleDeleteCategory)
	}

	if a.CityUC != nil {
		cities := rg.Group("/cities")
		cities.GET("/", a.handleListCities)
		cities.POST("/", a.handleCreateCity)
	}

	if a.FlowerUC != nil {
		flowers := rg.Group("/flowers")
		flowers.POST("/", a.handleCreateFlower)
		flowers.GET("/", a.handleListFlowers)
		flowers.GET("/search/advanced", a.handleAdvancedFlowerSearch)
		flowers.GET("/search", a.handleFlowerSearch)
		flowers.GET("/popular", a.handlePopularFlowers)
		flowers.GET("/category/:categoryId", a.handleFlowersByCategory)
		flowers.GET("/city/:city", a.handleFlowersByCity)
		flowers.PUT("/:id", a.handleUpdateFlower)
		flowers.DELETE("/:id", a.handleDeleteFlower)
	}

	if a.OrderUC != nil {
		orders := rg.Group("/orders")
		orders.POST("/", a.handleCreateOrder)
		orders.GET("/", a.handleListOrders)
		orders.GET("/user/:userId", a.handleOrdersByUser)
		orders.GET("/florist/:floristId", a.handleOrdersByFlorist)
		orders.GET("/deliver/:deliverId", a.handleOrdersByDeliver)
		orders.GET("/available", a.handleAvailableOrders)
		orders.GET("/flower/:flowerId", a.handleOrdersByFlower)
		orders.GET("/fix/florist", a.handleOrdersMissingFlorist)
		orders.PUT("/fix/add-florist-id", a.handleOrdersFixFlorist)
		orders.PUT("/:id/status", a.handleUpdateOrderStatus)
		orders.PUT("/:id/assign-deliver", a.handleAssignDeliver)
		orders.PUT("/:id/florist", a.handleAssignFlorist)
		orders.DELETE("/:id", a.handleDeleteOrder)
	}

	if a.UserUC != nil {
		users := rg.Group("/users")
		users.GET("/", a.handleListUsers)
		users.GET("/:id", a.handleGetUser)
		users.PUT("/profile", a.authMiddleware(), a.handleUpdateUserProfile)
	}

	if a.FavoriteUC != nil {
		favorites := rg.Group("/favorites")
		favorites.POST("/", a.handleCreateFavorite)
		favorites.GET("/user/:userId", a.handleFavoritesByUser)
		favorites.DELETE("/:id", a.handleDeleteFavorite)
	}

	if a.OrderItemUC != nil {
		orderItems := rg.Group("/order-items")
		orderItems.POST("/", a.handleCreateOrderItem)
		orderItems.GET("/order/:orderId", a.handleOrderItemsByOrder)
	}

	if a.RouteUC != nil {
		routes := rg.Group("/routes")
		routes.POST("/", a.handleCreateRoute)
		routes.GET("/order/:orderId", a.handleRouteByOrder)
	}

	if a.PromotionUC != nil {
		promotions := rg.Group("/promotions")
		promotions.GET("/", a.handleListPromotions)
		promotions.POST("/", a.authMiddleware(), a.requireRole("admin"), a.handleCreatePromotion)
		promotions.DELETE("/:id", a.authMiddleware(), a.requireRole("admin"), a.handleDeletePromotion)
	}

	if a.FloristUC != nil {
		florists := rg.Group("/florists")
		florists.Use(a.authMiddleware())
		florists.GET("/profile", a.handleFloristProfile)
		florists.PUT("/profile", a.handleUpdateFloristProfile)
		florists.GET("/statistics", a.handleFloristStatistics)
		florists.GET("/flowers", a.handleFloristFlowers)
		florists.GET("/orders", a.handleFloristOrders)
	}

	if a.AdminUC != nil {
		admin := rg.Group("/admin")
		admin.Use(a.authMiddleware(), a.requireRole("admin"))
		admin.GET("/users", a.handleAdminListUsers)
		admin.PATCH("/users/:id", a.handleAdminUpdateUser)
		admin.DELETE("/users/:id", a.handleAdminDeleteUser)
	}

	if a.NotificationUC != nil {
		notifications := rg.Group("/notifications")
		notifications.POST("/", a.handleCreateNotification)
		notifications.GET("/", a.handleGetMyNotifications)
		notifications.DELETE("/:id", a.handleDeleteNotification)
	}
}
