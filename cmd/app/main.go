package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	grpcAuth "FlowerApplication/internal/adapters/inbound/grpc/auth"
	grpcCategory "FlowerApplication/internal/adapters/inbound/grpc/category"
	grpcCity "FlowerApplication/internal/adapters/inbound/grpc/city"
	grpcFavorite "FlowerApplication/internal/adapters/inbound/grpc/favorite"
	grpcFlower "FlowerApplication/internal/adapters/inbound/grpc/flower"
	grpcHealth "FlowerApplication/internal/adapters/inbound/grpc/health"
	grpcNotification "FlowerApplication/internal/adapters/inbound/grpc/notification"
	grpcOrder "FlowerApplication/internal/adapters/inbound/grpc/order"
	grpcOrderItem "FlowerApplication/internal/adapters/inbound/grpc/orderitem"
	grpcPromotion "FlowerApplication/internal/adapters/inbound/grpc/promotion"
	grpcRoute "FlowerApplication/internal/adapters/inbound/grpc/route"
	grpcUser "FlowerApplication/internal/adapters/inbound/grpc/user"
	httpServer "FlowerApplication/internal/adapters/inbound/http/server"
	inNATS "FlowerApplication/internal/adapters/inbound/queue/nats"
	outCache "FlowerApplication/internal/adapters/outbound/cache"
	outRedis "FlowerApplication/internal/adapters/outbound/cache/redis"
	outCrypto "FlowerApplication/internal/adapters/outbound/crypto"
	outEmail "FlowerApplication/internal/adapters/outbound/email"
	outMongo "FlowerApplication/internal/adapters/outbound/mongo"
	outMongoMigrations "FlowerApplication/internal/adapters/outbound/mongo/migrations"
	outNATS "FlowerApplication/internal/adapters/outbound/queue/nats"
	outTime "FlowerApplication/internal/adapters/outbound/time"
	adminUC "FlowerApplication/internal/usecase/admin"
	authUC "FlowerApplication/internal/usecase/auth"
	categoryUC "FlowerApplication/internal/usecase/category"
	cityUC "FlowerApplication/internal/usecase/city"
	"FlowerApplication/internal/usecase/events"
	favoriteUC "FlowerApplication/internal/usecase/favorite"
	floristUC "FlowerApplication/internal/usecase/florist"
	flowerUC "FlowerApplication/internal/usecase/flower"
	notificationUC "FlowerApplication/internal/usecase/notification"
	orderUC "FlowerApplication/internal/usecase/order"
	orderItemUC "FlowerApplication/internal/usecase/orderitem"
	promotionUC "FlowerApplication/internal/usecase/promotion"
	routeUC "FlowerApplication/internal/usecase/route"
	userUC "FlowerApplication/internal/usecase/user"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	defaultHTTPPort = "4040"
	defaultGRPCPort = "5051"
)

func loadEnvFile(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		return
	}
	lines := strings.Split(string(data), "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		value = strings.Trim(value, `"'`)
		if os.Getenv(key) == "" {
			_ = os.Setenv(key, value)
		}
	}
}

func findProjectRoot(start string) string {
	dir := start
	for i := 0; i < 5; i++ {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return start
}

func extractDatabaseName(uri string) string {
	cs, err := connstring.Parse(uri)
	if err != nil {
		return ""
	}
	return cs.Database
}

func connectMongo(ctx context.Context, uri string) (*mongo.Client, error) {
	// Disable retryable writes by default to support standalone Mongo in local dev,
	// while keeping replica set / Atlas behavior intact.
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(uri).SetRetryWrites(false))
	if err != nil {
		return nil, err
	}
	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		_ = client.Disconnect(ctx)
		return nil, err
	}
	return client, nil
}

func main() {
	cwd, _ := os.Getwd()
	root := findProjectRoot(cwd)
	parent := filepath.Dir(root)
	loadEnvFile(filepath.Join(root, ".env"))
	loadEnvFile(filepath.Join(root, "backend", ".env"))
	loadEnvFile(filepath.Join(parent, ".env"))
	loadEnvFile(filepath.Join(parent, "backend", ".env"))

	mongoURI := strings.TrimSpace(os.Getenv("MONGO_URI"))
	if mongoURI == "" {
		mongoURI = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
	httpPort := strings.TrimSpace(os.Getenv("PORT"))
	grpcPort := strings.TrimSpace(os.Getenv("GRPC_PORT"))
	env := strings.TrimSpace(os.Getenv("NODE_ENV"))
	if env == "" {
		env = "development"
	}
	if httpPort == "" {
		httpPort = defaultHTTPPort
	}
	if grpcPort == "" {
		grpcPort = defaultGRPCPort
	}
	if mongoURI == "" {
		log.Fatal("Missing required environment variable: MONGO_URI (or DATABASE_URL)")
	}
	if jwtSecret == "" {
		log.Fatal("Missing required environment variable: JWT_SECRET")
	}

	bootCtx, bootCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer bootCancel()

	mongoClient, err := connectMongo(bootCtx, mongoURI)
	if err != nil {
		log.Fatal(err)
	}
	redisClient, err := outRedis.NewFromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if redisClient != nil {
		if err := redisClient.Ping(bootCtx); err != nil {
			log.Fatal(err)
		}
	}
	defer func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = mongoClient.Disconnect(ctx)
		if redisClient != nil {
			_ = redisClient.Close()
		}
	}()

	natsConn, err := outNATS.ConnectFromEnv(bootCtx)
	if err != nil {
		log.Fatal(err)
	}
	if natsConn != nil {
		defer natsConn.Close()
		if err := outNATS.EnsureStreams(bootCtx, natsConn.JS); err != nil {
			log.Fatal(err)
		}
	}

	dbName := strings.TrimSpace(os.Getenv("MONGO_DB_NAME"))
	if dbName == "" {
		dbName = strings.TrimSpace(os.Getenv("DB_NAME"))
	}
	if dbName == "" {
		dbName = strings.TrimSpace(os.Getenv("DATABASE_NAME"))
	}
	if dbName == "" {
		dbName = extractDatabaseName(mongoURI)
	}
	if dbName == "" {
		dbName = "test"
	}
	log.Printf("Using MongoDB database: %s", dbName)

	store := httpServer.NewStore(mongoClient.Database(dbName))
	if err := outMongoMigrations.NewRunner(outMongoMigrations.Default()).Run(bootCtx, mongoClient.Database(dbName)); err != nil {
		log.Fatal(err)
	}

	txManager := outMongo.NewTxManager(mongoClient)

	authUseCase := authUC.New(
		outMongo.NewUserRepository(store.Users),
		outCrypto.NewBcryptHasher(10),
		outCrypto.NewJWTIssuer([]byte(jwtSecret)),
		outTime.New(),
		authUC.Config{TokenTTL: 7 * 24 * time.Hour},
	)
	categoryUseCase := categoryUC.New(outMongo.NewCategoryRepository(store.Categories))
	cityUseCase := cityUC.New(outMongo.NewCityRepository(store.Cities), outTime.New())
	var flowerRepo flowerUC.Repository = outMongo.NewFlowerRepository(store.Flowers)
	if redisClient != nil {
		flowerRepo = outCache.NewFlowerCachedRepository(flowerRepo, redisClient, outCache.FlowerCacheConfig{Namespace: "flowerapp"})
	}
	flowerUseCase := flowerUC.New(flowerRepo, outMongo.NewCategoryLookup(store.Categories), outMongo.NewUserLiteLookup(store.Users))
	var eventPublisher events.Publisher = events.NoopPublisher{}
	if natsConn != nil {
		eventPublisher = outNATS.NewPublisher(natsConn.JS, outNATS.PublisherConfig{})
	}

	orderUseCase := orderUC.New(
		outMongo.NewOrderRepository(store.Orders),
		outMongo.NewUserLiteLookup(store.Users),
		outMongo.NewFlowerFloristLookup(store.Flowers),
		outTime.New(),
		eventPublisher,
		txManager,
	)

	favoriteUseCase := favoriteUC.New(outMongo.NewFavoriteRepository(store.Favorites), outMongo.NewFlowerLookup(store.Flowers), outTime.New())
	promotionUseCase := promotionUC.New(outMongo.NewPromotionRepository(store.Promotions), outTime.New())
	notificationUseCase := notificationUC.New(outMongo.NewNotificationRepository(store.Notifications), outMongo.NewUserLiteLookup(store.Users), outTime.New())
	routeUseCase := routeUC.New(outMongo.NewRouteRepository(store.Routes), outTime.New())

	userRepo := outMongo.NewUserRepository(store.Users)
	userUseCase := userUC.New(userRepo, outTime.New())
	adminUseCase := adminUC.New(userRepo, outTime.New())
	floristUseCase := floristUC.New(userRepo, outMongo.NewFloristFlowerStats(store.Flowers), outMongo.NewFloristOrderStats(store.Orders), outTime.New())
	orderItemUseCase := orderItemUC.New(outMongo.NewOrderItemRepository(store.OrderItems), outMongo.NewFlowerLookup(store.Flowers), outTime.New())

	app := httpServer.NewApp(
		store,
		[]byte(jwtSecret),
		env,
		authUseCase,
		categoryUseCase,
		cityUseCase,
		flowerUseCase,
		orderUseCase,
		favoriteUseCase,
		promotionUseCase,
		notificationUseCase,
		routeUseCase,
		userUseCase,
		adminUseCase,
		floristUseCase,
		orderItemUseCase,
	)

	httpRouter := app.Router()
	httpServer.AddReadinessRoutes(httpRouter, httpServer.ReadinessDeps{MongoClient: mongoClient, GRPCPort: grpcPort})
	uiStatic := filepath.Join(root, "ui", "static")
	uiIndex := filepath.Join(root, "ui", "html", "index.html")
	httpRouter.Static("/static", uiStatic)
	httpRouter.GET("/wishlist", func(c *gin.Context) { c.File(uiIndex) })
	httpRouter.GET("/wishlist/", func(c *gin.Context) { c.File(uiIndex) })

	httpSrv := &http.Server{
		Addr:              ":" + httpPort,
		Handler:           httpRouter,
		ReadHeaderTimeout: 5 * time.Second,
	}

	grpcLis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatal(err)
	}
	grpcSrv := grpc.NewServer()
	reflection.Register(grpcSrv)
	flowerappv1.RegisterHealthServiceServer(grpcSrv, grpcHealth.New())
	flowerappv1.RegisterAuthServiceServer(grpcSrv, grpcAuth.New(authUseCase))
	flowerappv1.RegisterCategoryServiceServer(grpcSrv, grpcCategory.New(categoryUseCase))
	flowerappv1.RegisterCityServiceServer(grpcSrv, grpcCity.New(cityUseCase))
	flowerappv1.RegisterFlowerServiceServer(grpcSrv, grpcFlower.New(flowerUseCase))
	flowerappv1.RegisterOrderServiceServer(grpcSrv, grpcOrder.New(orderUseCase))
	flowerappv1.RegisterOrderItemServiceServer(grpcSrv, grpcOrderItem.New(orderItemUseCase))
	flowerappv1.RegisterFavoriteServiceServer(grpcSrv, grpcFavorite.New(favoriteUseCase))
	flowerappv1.RegisterPromotionServiceServer(grpcSrv, grpcPromotion.New(promotionUseCase))
	flowerappv1.RegisterNotificationServiceServer(grpcSrv, grpcNotification.New(notificationUseCase))
	flowerappv1.RegisterRouteServiceServer(grpcSrv, grpcRoute.New(routeUseCase))
	flowerappv1.RegisterUserServiceServer(grpcSrv, grpcUser.NewUser(userUseCase))
	flowerappv1.RegisterAdminServiceServer(grpcSrv, grpcUser.NewAdmin(adminUseCase))
	flowerappv1.RegisterFloristServiceServer(grpcSrv, grpcUser.NewFlorist(floristUseCase))

	errCh := make(chan error, 2)
	runCtx, runCancel := context.WithCancel(context.Background())
	defer runCancel()

	if natsConn != nil && strings.EqualFold(strings.TrimSpace(os.Getenv("ENABLE_NATS_CONSUMERS")), "true") {
		enableNotif := strings.EqualFold(strings.TrimSpace(os.Getenv("ENABLE_ORDER_CREATED_NOTIFICATIONS")), "true")
		enableEmail := strings.EqualFold(strings.TrimSpace(os.Getenv("ENABLE_ORDER_CREATED_EMAILS")), "true")
		emailRecipient := strings.TrimSpace(os.Getenv("ORDER_CREATED_EMAIL_RECIPIENT"))
		emailSubject := strings.TrimSpace(os.Getenv("ORDER_CREATED_EMAIL_SUBJECT"))
		smtpSender, _ := outEmail.NewSMTPSenderFromEnv()
		worker, wErr := inNATS.NewOrderCreatedWorker(natsConn.JS, notificationUseCase, inNATS.OrderCreatedWorkerConfig{
			EnableNotification: enableNotif,
			EnableEmail:        enableEmail,
			EmailRecipient:     emailRecipient,
			EmailSubject:       emailSubject,
		}, smtpSender)
		if wErr != nil {
			log.Fatal(wErr)
		}
		errCh = make(chan error, 3)
		go func() {
			log.Printf("NATS workers started (order.created)")
			if err := worker.Run(runCtx); err != nil && !errors.Is(err, context.Canceled) {
				errCh <- err
			}
		}()
	}

	go func() {
		log.Printf("HTTP server listening on :%s", httpPort)
		if err := httpSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
	}()

	go func() {
		log.Printf("gRPC server listening on :%s", grpcPort)
		if err := grpcSrv.Serve(grpcLis); err != nil {
			errCh <- err
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	select {
	case sig := <-stop:
		log.Printf("Shutdown signal received: %s", sig.String())
	case err := <-errCh:
		log.Printf("Server error: %v", err)
	}

	runCancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	grpcSrv.GracefulStop()
	_ = grpcLis.Close()

	if err := httpSrv.Shutdown(shutdownCtx); err != nil {
		log.Printf("HTTP shutdown error: %v", err)
	}
}
