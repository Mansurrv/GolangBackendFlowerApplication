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

	grpcHealth "FlowerApplication/internal/adapters/inbound/grpc/health"
	grpcNotification "FlowerApplication/internal/adapters/inbound/grpc/notification"
	grpcOrder "FlowerApplication/internal/adapters/inbound/grpc/order"
	grpcOrderItem "FlowerApplication/internal/adapters/inbound/grpc/orderitem"
	grpcRoute "FlowerApplication/internal/adapters/inbound/grpc/route"
	httpServer "FlowerApplication/internal/adapters/inbound/http/server"
	inNATS "FlowerApplication/internal/adapters/inbound/queue/nats"
	outEmail "FlowerApplication/internal/adapters/outbound/email"
	outMongo "FlowerApplication/internal/adapters/outbound/mongo"
	outMongoMigrations "FlowerApplication/internal/adapters/outbound/mongo/migrations"
	outNATS "FlowerApplication/internal/adapters/outbound/queue/nats"
	outTime "FlowerApplication/internal/adapters/outbound/time"
	events "FlowerApplication/internal/usecase/events"
	notificationUC "FlowerApplication/internal/usecase/notification"
	orderUC "FlowerApplication/internal/usecase/order"
	orderItemUC "FlowerApplication/internal/usecase/orderitem"
	routeUC "FlowerApplication/internal/usecase/route"
	flowerappv1 "FlowerApplication/pkg/pb/flowerapp/v1"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
	"go.mongodb.org/mongo-driver/x/mongo/driver/connstring"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

const (
	defaultHTTPPort = "4043"
	defaultGRPCPort = "5063"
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

	enableConsumers := strings.EqualFold(strings.TrimSpace(os.Getenv("ENABLE_NATS_CONSUMERS")), "true")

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

	var eventPublisher events.Publisher = events.NoopPublisher{}
	natsConn, natsErr := outNATS.ConnectFromEnv(bootCtx)
	if natsErr != nil {
		if enableConsumers {
			log.Fatal(natsErr)
		}
		log.Printf("failed to connect to nats (events disabled): %v", natsErr)
	}
	if natsConn != nil {
		if err := outNATS.EnsureStreams(bootCtx, natsConn.JS); err != nil {
			if enableConsumers {
				log.Fatal(err)
			}
			log.Printf("failed to ensure nats streams: %v", err)
		}
		eventPublisher = outNATS.NewPublisher(natsConn.JS, outNATS.PublisherConfig{})
		if strings.EqualFold(strings.TrimSpace(os.Getenv("INSPECT_NATS")), "true") {
			outNATS.LogJetStreamState(bootCtx, natsConn.JS)
		}
	}

	orderUseCase := orderUC.New(
		outMongo.NewOrderRepository(store.Orders),
		outMongo.NewUserLiteLookup(store.Users),
		outMongo.NewFlowerFloristLookup(store.Flowers),
		outTime.New(),
		eventPublisher,
		outMongo.NewTxManager(mongoClient),
	)
	orderItemUseCase := orderItemUC.New(outMongo.NewOrderItemRepository(store.OrderItems), outMongo.NewFlowerLookup(store.Flowers), outTime.New())
	routeUseCase := routeUC.New(outMongo.NewRouteRepository(store.Routes), outTime.New())
	notificationUseCase := notificationUC.New(outMongo.NewNotificationRepository(store.Notifications), outMongo.NewUserLiteLookup(store.Users), outTime.New())

	app := httpServer.NewApp(
		store,
		[]byte(nil),
		env,
		nil,
		nil,
		nil,
		nil,
		orderUseCase,
		nil,
		nil,
		notificationUseCase,
		nil,
		nil,
		nil,
		nil,
		orderItemUseCase,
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
	flowerappv1.RegisterOrderServiceServer(grpcSrv, grpcOrder.New(orderUseCase))
	flowerappv1.RegisterOrderItemServiceServer(grpcSrv, grpcOrderItem.New(orderItemUseCase))
	flowerappv1.RegisterRouteServiceServer(grpcSrv, grpcRoute.New(routeUseCase))
	flowerappv1.RegisterNotificationServiceServer(grpcSrv, grpcNotification.New(notificationUseCase))

	// NATS workers (optional)
	if natsConn != nil && enableConsumers {
		enableNotif := strings.EqualFold(strings.TrimSpace(os.Getenv("ENABLE_ORDER_CREATED_NOTIFICATIONS")), "true")
		enableEmail := strings.EqualFold(strings.TrimSpace(os.Getenv("ENABLE_ORDER_CREATED_EMAILS")), "true")
		emailRecipient := strings.TrimSpace(os.Getenv("ORDER_CREATED_EMAIL_RECIPIENT"))
		emailSubject := strings.TrimSpace(os.Getenv("ORDER_CREATED_EMAIL_SUBJECT"))
		smtpSender, smtpErr := outEmail.NewSMTPSenderFromEnv()
		if smtpErr != nil {
			log.Fatal(smtpErr)
		}
		if enableEmail && smtpSender == nil {
			log.Printf("ENABLE_ORDER_CREATED_EMAILS=true but SMTP is not configured (SMTP_HOST missing)")
		}
		worker, wErr := inNATS.NewOrderCreatedWorker(natsConn.JS, notificationUseCase, inNATS.OrderCreatedWorkerConfig{
			EnableNotification: enableNotif,
			EnableEmail:        enableEmail,
			EmailRecipient:     emailRecipient,
			EmailSubject:       emailSubject,
		}, smtpSender)
		if wErr != nil {
			log.Fatal(wErr)
		}
		go func() {
			log.Printf("NATS workers started (order.created)")
			if err := worker.Run(context.Background()); err != nil {
				log.Printf("NATS worker error: %v", err)
			}
		}()
	}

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
