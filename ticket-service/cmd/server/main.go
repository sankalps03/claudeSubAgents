package main

import (
	"database/sql"
	"fmt"
	"log"
	"log/slog"
	"os"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
	"github.com/oneops/ticket-service/internal/handler"
	"github.com/oneops/ticket-service/internal/repository"
	"github.com/oneops/ticket-service/internal/service"
)

// Config holds the application configuration
type Config struct {
	DBHost      string
	DBPort      string
	DBUser      string
	DBPassword  string
	DBName      string
	ServerPort  string
	SigningKey  string
	Environment string
}

// LoadConfig loads configuration from environment variables with defaults
func LoadConfig() *Config {
	return &Config{
		DBHost:      getEnv("DB_HOST", "localhost"),
		DBPort:      getEnv("DB_PORT", "5432"),
		DBUser:      getEnv("DB_USER", "postgres"),
		DBPassword:  getEnv("DB_PASSWORD", "postgres"),
		DBName:      getEnv("DB_NAME", "ticket_service"),
		ServerPort:  getEnv("SERVER_PORT", "8080"),
		SigningKey:  getEnv("AUDIT_SIGNING_KEY", "change-me-in-production-32bytes"),
		Environment: getEnv("ENVIRONMENT", "development"),
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func main() {
	// Load configuration
	config := LoadConfig()

	// Setup logger
	logLevel := slog.LevelInfo
	if config.Environment == "development" {
		logLevel = slog.LevelDebug
	}

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	}))
	slog.SetDefault(logger)

	logger.Info("Starting ticket-service",
		"environment", config.Environment,
		"port", config.ServerPort)

	// Connect to database
	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		config.DBHost, config.DBPort, config.DBUser, config.DBPassword, config.DBName)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Test database connection
	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to ping database: %v", err)
	}

	logger.Info("Database connection established",
		"host", config.DBHost,
		"database", config.DBName)

	// Initialize repositories
	userRepo := repository.NewPostgresUserRepository(db)
	auditRepo := repository.NewPostgresAuditRepository(db, []byte(config.SigningKey))

	logger.Info("Repositories initialized")

	// Initialize services
	userService := service.NewUserService(userRepo, auditRepo, logger)

	logger.Info("Services initialized")

	// Initialize handlers
	userHandler := handler.NewUserHandler(userService)

	logger.Info("Handlers initialized")

	// Setup Gin
	if config.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(gin.Logger())

	// Health check endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "healthy",
			"service": "ticket-service",
		})
	})

	// API v1 routes
	v1 := router.Group("/v1")
	{
		// User routes
		users := v1.Group("/users")
		{
			users.POST("", userHandler.CreateUser)
			users.GET("/:id", userHandler.GetUser)
			users.GET("", userHandler.ListUsers)
			users.PATCH("/:id", userHandler.UpdateUser)
			users.DELETE("/:id", userHandler.DeactivateUser)
			users.POST("/bulk", userHandler.BulkCreateUsers)
		}
	}

	logger.Info("Routes configured")

	// Start server
	addr := fmt.Sprintf(":%s", config.ServerPort)
	logger.Info("Server starting", "address", addr)

	if err := router.Run(addr); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
