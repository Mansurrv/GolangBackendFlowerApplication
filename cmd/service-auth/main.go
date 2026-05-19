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

	grpcAuth "FlowerApplication/internal/adapters/inbound/grpc/auth"
	grpcHealth "FlowerApplication/internal/adapters/inbound/grpc/health"
	grpcUser "FlowerApplication/internal/adapters/inbound/grpc/user"
	httpServer "FlowerApplication/internal/adapters/inbound/http/server"
	outCrypto "FlowerApplication/internal/adapters/outbound/crypto"
	outMongo "FlowerApplication/internal/adapters/outbound/mongo"
	outMongoMigrations "FlowerApplication/internal/adapters/outbound/mongo/migrations"
	outTime "FlowerApplication/internal/adapters/outbound/time"
	adminUC "FlowerApplication/internal/usecase/admin"
	authUC "FlowerApplication/internal/usecase/auth"
	floristUC "FlowerApplication/internal/usecase/florist"
	userUC "FlowerApplication/internal/usecase/user"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	defaultHTTPPort = "4041"
	defaultGRPCPort = "5061"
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
	jwtSecret := strings.TrimSpace(os.Getenv("JWT_SECRET"))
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
	if jwtSecret == "" {
		log.Fatal("Missing required environment variable: JWT_SECRET")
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

	authUseCase := authUC.New(
		outMongo.NewUserRepository(store.Users),
		outCrypto.NewBcryptHasher(10),
		outCrypto.NewJWTIssuer([]byte(jwtSecret)),
		outTime.New(),
		authUC.Config{},
	)

	userRepo := outMongo.NewUserRepository(store.Users)
	userUseCase := userUC.New(userRepo, outTime.New())
	adminUseCase := adminUC.New(userRepo, outTime.New())
	floristUseCase := floristUC.New(userRepo, outMongo.NewFloristFlowerStats(store.Flowers), outMongo.NewFloristOrderStats(store.Orders), outTime.New())

	app := httpServer.NewApp(
		store,
		[]byte(jwtSecret),
		env,
		authUseCase,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		nil,
		userUseCase,
		adminUseCase,
		floristUseCase,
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
	flowerappv1.RegisterAuthServiceServer(grpcSrv, grpcAuth.New(authUseCase))
	flowerappv1.RegisterUserServiceServer(grpcSrv, grpcUser.NewUser(userUseCase))
	flowerappv1.RegisterAdminServiceServer(grpcSrv, grpcUser.NewAdmin(adminUseCase))
	flowerappv1.RegisterFloristServiceServer(grpcSrv, grpcUser.NewFlorist(floristUseCase))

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
