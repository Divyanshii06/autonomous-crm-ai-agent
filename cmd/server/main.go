package main

import (
	"apexflow/internal/database"
	"apexflow/internal/handlers"
	"apexflow/internal/streaming"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	// Initialize logging
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	// Initialize database connections
	log.Println("Initializing database connections...")
	pgConn, err := database.InitPostgres()
	if err != nil {
		log.Fatalf("Failed to initialize PostgreSQL: %v", err)
	}
	defer pgConn.Close()

	redisClient, err := database.InitRedis()
	if err != nil {
		log.Fatalf("Failed to initialize Redis: %v", err)
	}
	defer redisClient.Close()

	// Initialize streaming (Kafka)
	log.Println("Initializing Kafka producer and consumer...")
	kafkaProducer, err := streaming.NewKafkaProducer()
	if err != nil {
		log.Fatalf("Failed to initialize Kafka producer: %v", err)
	}
	defer kafkaProducer.Close()

	kafkaConsumer, err := streaming.NewKafkaConsumer()
	if err != nil {
		log.Fatalf("Failed to initialize Kafka consumer: %v", err)
	}
	defer kafkaConsumer.Close()

	// Initialize HTTP router
	router := chi.NewRouter()

	// Middleware
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	// Health check endpoint
	router.Get("/health", handlers.HealthCheck)

	// CRM data ingestion endpoints
	router.Post("/api/v1/crm/ingest", handlers.IngestCRMData)
	router.Get("/api/v1/crm/data", handlers.GetCRMData)

	// Vector database endpoints
	router.Post("/api/v1/vectors/index", handlers.IndexVectors)
	router.Get("/api/v1/vectors/search", handlers.SearchVectors)

	// Streaming endpoints
	router.Post("/api/v1/stream/produce", handlers.ProduceEvent)
	router.Get("/api/v1/stream/consume", handlers.ConsumeEvents)

	// Server configuration
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	serverAddr := fmt.Sprintf(":%s", port)
	log.Printf("Starting ApexFlow server on %s...", serverAddr)

	if err := http.ListenAndServe(serverAddr, router); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
