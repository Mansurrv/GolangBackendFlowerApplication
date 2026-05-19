package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	grpcCategory "FlowerApplication/internal/adapters/inbound/grpc/category"
	grpcCity "FlowerApplication/internal/adapters/inbound/grpc/city"
	grpcFavorite "FlowerApplication/internal/adapters/inbound/grpc/favorite"
	grpcFlower "FlowerApplication/internal/adapters/inbound/grpc/flower"
	grpcHealth "FlowerApplication/internal/adapters/inbound/grpc/health"
	grpcPromotion "FlowerApplication/internal/adapters/inbound/grpc/promotion"
	httpServer "FlowerApplication/internal/adapters/inbound/http/server"
	outCache "FlowerApplication/internal/adapters/outbound/cache"
	outRedis "FlowerApplication/internal/adapters/outbound/cache/redis"
	outMongo "FlowerApplication/internal/adapters/outbound/mongo"
	outMongoMigrations "FlowerApplication/internal/adapters/outbound/mongo/migrations"
	outTime "FlowerApplication/internal/adapters/outbound/time"
	categoryUC "FlowerApplication/internal/usecase/category"
	cityUC "FlowerApplication/internal/usecase/city"
	favoriteUC "FlowerApplication/internal/usecase/favorite"
	flowerUC "FlowerApplication/internal/usecase/flower"
	promotionUC "FlowerApplication/internal/usecase/promotion"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	defaultHTTPPort = "4042"
	defaultGRPCPort = "5062"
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
	loadEnvFile(filepath.Join(root, ".env"))

	mongoURI := strings.TrimSpace(os.Getenv("MONGO_URI"))
	if mongoURI == "" {
		mongoURI = strings.TrimSpace(os.Getenv("DATABASE_URL"))
	}
	httpPort := strings.TrimSpace(os.Getenv("HTTP_PORT"))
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

	bootCtx, bootCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer bootCancel()

	mongoClient, err := connectMongo(bootCtx, mongoURI)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = mongoClient.Disconnect(context.Background()) }()

	dbName := strings.TrimSpace(os.Getenv("MONGO_DB_NAME"))
	if dbName == "" {
		dbName = extractDatabaseName(mongoURI)
	}
	if dbName == "" {
		dbName = "test"
	}

	store := httpServer.NewStore(mongoClient.Database(dbName))
	if err := outMongoMigrations.NewRunner(outMongoMigrations.Default()).Run(bootCtx, mongoClient.Database(dbName)); err != nil {
		log.Fatal(err)
	}

	var flowerRepo flowerUC.Repository = outMongo.NewFlowerRepository(store.Flowers)
	if r, _ := outRedis.NewFromEnv(); r != nil {
		if err := r.Ping(context.Background()); err == nil {
			flowerRepo = outCache.NewFlowerCachedRepository(flowerRepo, r, outCache.FlowerCacheConfig{Namespace: "flowerapp"})
		}
	}
	flowerUseCase := flowerUC.New(flowerRepo, outMongo.NewCategoryLookup(store.Categories), outMongo.NewUserLiteLookup(store.Users))
	categoryUseCase := categoryUC.New(outMongo.NewCategoryRepository(store.Categories))
	cityUseCase := cityUC.New(outMongo.NewCityRepository(store.Cities), outTime.New())
	favoriteUseCase := favoriteUC.New(outMongo.NewFavoriteRepository(store.Favorites), outMongo.NewFlowerLookup(store.Flowers), outTime.New())
	promotionUseCase := promotionUC.New(outMongo.NewPromotionRepository(store.Promotions), outTime.New())

	app := httpServer.NewApp(
		store,
		[]byte(nil),
		env,
		nil,
		categoryUseCase,
		cityUseCase,
		flowerUseCase,
		nil,
		favoriteUseCase,
		promotionUseCase,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
	)

	httpRouter := app.Router()
	httpServer.AddReadinessRoutes(httpRouter, httpServer.ReadinessDeps{MongoClient: mongoClient, GRPCPort: grpcPort})
	httpSrv := &http.Server{Addr: ":" + httpPort, Handler: httpRouter}

	grpcLis, err := net.Listen("tcp", ":"+grpcPort)
	if err != nil {
		log.Fatal(err)
	}
	grpcSrv := grpc.NewServer()
	reflection.Register(grpcSrv)
	flowerappv1.RegisterHealthServiceServer(grpcSrv, grpcHealth.New())
	flowerappv1.RegisterFlowerServiceServer(grpcSrv, grpcFlower.New(flowerUseCase))
	flowerappv1.RegisterCategoryServiceServer(grpcSrv, grpcCategory.New(categoryUseCase))
	flowerappv1.RegisterCityServiceServer(grpcSrv, grpcCity.New(cityUseCase))
	flowerappv1.RegisterFavoriteServiceServer(grpcSrv, grpcFavorite.New(favoriteUseCase))
	flowerappv1.RegisterPromotionServiceServer(grpcSrv, grpcPromotion.New(promotionUseCase))

	go func() {
		log.Printf("HTTP server listening on :%s", httpPort)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	go func() {
		log.Printf("gRPC server listening on :%s", grpcPort)
		if err := grpcSrv.Serve(grpcLis); err != nil {
			log.Fatal(err)
		}
	}()

	select {}
}
