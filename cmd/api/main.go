package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"smartsure/internal/interfaces/http/routes"
	"smartsure/pkg/config"
)

var (
	Version   = "1.0.0"
	BuildTime = "2025-01-04T22:00:00Z"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Printf("Warning: Failed to load .env file: %v", err)
	}

	// Initialize configuration
	if err := config.Init(); err != nil {
		log.Fatalf("Failed to initialize configuration: %v", err)
	}

	// Validate JWT secret is configured
	jwtSecret := viper.GetString("jwt.secret")
	if jwtSecret == "" {
		if os.Getenv("JWT_SECRET") != "" {
			jwtSecret = os.Getenv("JWT_SECRET")
		} else {
			log.Fatal("JWT_SECRET must be configured")
		}
	}

	// Initialize logger
	logger := logrus.New()
	logger.WithFields(logrus.Fields{
		"version":    Version,
		"build_time": BuildTime,
	}).Info("Starting SmartSure API Server")

	// Initialize database
	db, err := initializeDatabase(logger)
	if err != nil {
		logger.Fatalf("Failed to initialize database: %v", err)
	}
	_ = db // Database connection established, used elsewhere in the application

	// Set Gin mode based on environment
	if config.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	// Initialize Gin router
	router := gin.New()
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Setup routes
	handlers := routes.NewHandlers()
	routes.SetupRoutes(router, handlers)

	// Get server configuration
	port := viper.GetString("server.port")
	if port == "" {
		port = "8080"
	}
	host := viper.GetString("server.host")
	if host == "" {
		host = "0.0.0.0"
	}

	// Create HTTP server
	server := &http.Server{
		Addr:         host + ":" + port,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		logger.Infof("SmartSure API server starting on %s:%s", host, port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := createShutdownContext()
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Errorf("Server forced to shutdown: %v", err)
	}

	logger.Info("Server exited")
}

func initializeDatabase(logger *logrus.Logger) (*gorm.DB, error) {
	dsn := buildPostgreSQLDSN()
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// Test connection
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	if err := sqlDB.Ping(); err != nil {
		return nil, err
	}

	logger.Info("Connected to PostgreSQL database successfully")
	return db, nil
}

func buildPostgreSQLDSN() string {
	host := viper.GetString("database.host")
	if host == "" {
		host = "localhost"
	}
	port := viper.GetString("database.port")
	if port == "" {
		port = "5432"
	}
	user := viper.GetString("database.user")
	if user == "" {
		user = "smartsure"
	}
	password := viper.GetString("database.password")
	if password == "" {
		password = "password"
	}
	dbname := viper.GetString("database.name")
	if dbname == "" {
		dbname = "smartsure"
	}
	sslmode := viper.GetString("database.sslmode")
	if sslmode == "" {
		sslmode = "disable"
	}

	return "host=" + host + " port=" + port + " user=" + user + " password=" + password +
		" dbname=" + dbname + " sslmode=" + sslmode
}

func createShutdownContext() (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.Background(), 30*time.Second)
}
