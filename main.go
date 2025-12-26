package main

// Entry point wiring API, Temporal, Kafka, repository, and metrics surfaces.
import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"workflow-engine/api"
	"workflow-engine/api/proto"
	"workflow-engine/config"
	kafkabus "workflow-engine/events/kafka"
	"workflow-engine/orchestrator"
	otemporal "workflow-engine/orchestrator/temporal"
	"workflow-engine/storage"
	"workflow-engine/metrics"

	"go.temporal.io/sdk/client"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	appCfg, err := config.LoadAppConfig("config/app.yaml")
	if err != nil {
		log.Fatalf("load app config: %v", err)
	}

	kafkaCfg, err := config.LoadKafkaConfig("config/kafka.yaml")
	if err != nil {
		log.Fatalf("load kafka config: %v", err)
	}
	temporalCfg, err := config.LoadTemporalConfig("config/temporal.yaml")
	if err != nil {
		log.Fatalf("load temporal config: %v", err)
	}
	config.ApplyEnv(&appCfg, &kafkaCfg, &temporalCfg)

	grpcAddr := fmt.Sprintf(":%d", appCfg.Server.GRPCPort)
	httpAddr := fmt.Sprintf(":%d", appCfg.Server.HTTPPort)

	repo := selectRepo(ctx, appCfg)

	temporalClient, err := client.Dial(client.Options{
		HostPort:  temporalCfg.Address,
		Namespace: temporalCfg.Namespace,
	})
	if err != nil {
		log.Fatalf("temporal client: %v", err)
	}
	defer temporalClient.Close()

	producer, err := kafkabus.NewProducer(kafkaCfg.Brokers)
	if err != nil {
		log.Fatalf("kafka producer: %v", err)
	}
	defer producer.Close()

	scheduler := orchestrator.NewScheduler(temporalClient, temporalCfg.TaskQueue)
	server := api.NewServer(grpcAddr, httpAddr)
	proto.RegisterWorkflowServiceServer(server.GRPC(), api.NewWorkflowService(repo, scheduler))

	// HTTP REST endpoints
	api.HTTPHandlers{
		Repo:      repo,
		Scheduler: scheduler,
	}.Register(server.Mux())

	// Metrics
	reg := metrics.Registry()
	server.Mux().Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{}))

	// Start Temporal worker (activities publish to Kafka).
	go func() {
		if err := otemporal.RunWorker(ctx, otemporal.WorkerDeps{
			Client:    temporalClient,
			TaskQueue: temporalCfg.TaskQueue,
			Producer:  producer,
			Repo:      repo,
		}); err != nil {
			log.Fatalf("temporal worker failed: %v", err)
		}
	}()

	// Bridge task.completed Kafka events back into Temporal signals.
	bridge := orchestrator.CompletionBridge{
		Consumer: kafkabus.NewConsumer(kafkaCfg.Brokers, kafkaCfg.ConsumerGroup+"-bridge").WithDLQ(producer, kafkabus.TopicDLQ),
		Client:   temporalClient,
	}
	go func() {
		if err := bridge.Run(ctx); err != nil {
			log.Fatalf("completion bridge failed: %v", err)
		}
	}()

	log.Printf("starting workflow-engine grpc=%s http=%s", grpcAddr, httpAddr)
	if err := server.Start(ctx); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

func selectRepo(ctx context.Context, appCfg config.AppConfig) storage.WorkflowRepository {
	usePostgres := strings.EqualFold(os.Getenv("USE_POSTGRES"), "true") || os.Getenv("USE_POSTGRES") == "1"
	if !usePostgres {
		return storage.NewMemoryRepository()
	}

	db, err := storage.NewPostgres(storage.PostgresConfig{
		Host:     appCfg.DB.Host,
		Port:     appCfg.DB.Port,
		User:     appCfg.DB.User,
		Password: appCfg.DB.Password,
		DBName:   appCfg.DB.Name,
	})
	if err != nil {
		log.Printf("postgres init failed, falling back to memory: %v", err)
		return storage.NewMemoryRepository()
	}

	repo := storage.NewPostgresRepository(db)
	if err := repo.Ping(ctx); err != nil {
		log.Printf("postgres ping failed, falling back to memory: %v", err)
		return storage.NewMemoryRepository()
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if err := repo.EnsureSchema(ctx); err != nil {
		log.Printf("postgres ensure schema failed, falling back to memory: %v", err)
		return storage.NewMemoryRepository()
	}
	log.Printf("using postgres repository at %s:%d", appCfg.DB.Host, appCfg.DB.Port)
	return repo
}

