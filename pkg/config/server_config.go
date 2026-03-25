package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// ServerConfig holds all server configuration
type ServerConfig struct {
	Server    ServerSettings    `json:"server"`
	Database  DatabaseSettings  `json:"database"`
	Redis     RedisSettings     `json:"redis"`
	JWT       JWTSettings       `json:"jwt"`
	Logging   LoggingSettings   `json:"logging"`
	Security  SecuritySettings  `json:"security"`
	RateLimit RateLimitSettings `json:"rate_limit"`
}

// ServerSettings holds server-specific configuration
type ServerSettings struct {
	Port         string        `json:"port"`
	Host         string        `json:"host"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	IdleTimeout  time.Duration `json:"idle_timeout"`
	Environment  string        `json:"environment"`
	Debug        bool          `json:"debug"`
}

// DatabaseSettings holds database configuration
type DatabaseSettings struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	Name     string `json:"name"`
	SSLMode  string `json:"ssl_mode"`
	MaxConns int    `json:"max_connections"`
	MinConns int    `json:"min_connections"`
}

// RedisSettings holds Redis configuration
type RedisSettings struct {
	URL      string        `json:"url"`
	Host     string        `json:"host"`
	Port     string        `json:"port"`
	Password string        `json:"password"`
	DB       int           `json:"db"`
	PoolSize int           `json:"pool_size"`
	Timeout  time.Duration `json:"timeout"`
}

// JWTSettings holds JWT configuration
type JWTSettings struct {
	Secret     string        `json:"secret"`
	Expiration time.Duration `json:"expiration"`
	Issuer     string        `json:"issuer"`
	Audience   string        `json:"audience"`
}

// LoggingSettings holds logging configuration
type LoggingSettings struct {
	Level      string `json:"level"`
	Format     string `json:"format"`
	Output     string `json:"output"`
	File       string `json:"file"`
	MaxSize    int    `json:"max_size"`
	MaxBackups int    `json:"max_backups"`
	MaxAge     int    `json:"max_age"`
}

// SecuritySettings holds security configuration
type SecuritySettings struct {
	CORSAllowedOrigins []string `json:"cors_allowed_origins"`
	CORSAllowedMethods []string `json:"cors_allowed_methods"`
	CORSAllowedHeaders []string `json:"cors_allowed_headers"`
	TrustedProxies     []string `json:"trusted_proxies"`
}

// RateLimitSettings holds rate limiting configuration
type RateLimitSettings struct {
	Enabled         bool          `json:"enabled"`
	DefaultTPS      int           `json:"default_tps"`
	BurstSize       int           `json:"burst_size"`
	CleanupInterval time.Duration `json:"cleanup_interval"`
}

// LoadConfig loads configuration from environment variables and files
func LoadConfig() (*ServerConfig, error) {
	config := &ServerConfig{
		Server: ServerSettings{
			Port:         getEnv("SERVER_PORT", "8082"),
			Host:         getEnv("SERVER_HOST", "0.0.0.0"),
			ReadTimeout:  getDurationEnv("SERVER_READ_TIMEOUT", "30s"),
			WriteTimeout: getDurationEnv("SERVER_WRITE_TIMEOUT", "30s"),
			IdleTimeout:  getDurationEnv("SERVER_IDLE_TIMEOUT", "120s"),
			Environment:  getEnv("ENVIRONMENT", "development"),
			Debug:        getBoolEnv("DEBUG", false),
		},
		Database: DatabaseSettings{
			Host:     getEnv("DATABASE_HOST", "localhost"),
			Port:     getEnv("DATABASE_PORT", "5432"),
			User:     getEnv("DATABASE_USER", "root"),
			Password: getEnv("DATABASE_PASSWORD", "01651"),
			Name:     getEnv("DATABASE_NAME", "smartinsure"),
			SSLMode:  getEnv("DATABASE_SSLMODE", "disable"),
			MaxConns: getIntEnv("DATABASE_MAX_CONNS", 25),
			MinConns: getIntEnv("DATABASE_MIN_CONNS", 5),
		},
		Redis: RedisSettings{
			URL:      getEnv("REDIS_URL", "redis://localhost:6379/0"),
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getIntEnv("REDIS_DB", 0),
			PoolSize: getIntEnv("REDIS_POOL_SIZE", 10),
			Timeout:  getDurationEnv("REDIS_TIMEOUT", "5s"),
		},
		JWT: JWTSettings{
			Secret:     getEnv("JWT_SECRET", "your-secret-key-change-in-production"),
			Expiration: getDurationEnv("JWT_EXPIRATION", "24h"),
			Issuer:     getEnv("JWT_ISSUER", "smartsure-api"),
			Audience:   getEnv("JWT_AUDIENCE", "smartsure-users"),
		},
		Logging: LoggingSettings{
			Level:      getEnv("LOG_LEVEL", "info"),
			Format:     getEnv("LOG_FORMAT", "json"),
			Output:     getEnv("LOG_OUTPUT", "stdout"),
			File:       getEnv("LOG_FILE", ""),
			MaxSize:    getIntEnv("LOG_MAX_SIZE", 100),
			MaxBackups: getIntEnv("LOG_MAX_BACKUPS", 3),
			MaxAge:     getIntEnv("LOG_MAX_AGE", 28),
		},
		Security: SecuritySettings{
			CORSAllowedOrigins: getStringSliceEnv("CORS_ALLOWED_ORIGINS", []string{
				"http://localhost:3000",
				"http://localhost:3001",
				"http://localhost:8080",
				"http://localhost:8081",
				"http://localhost:8082",
			}),
			CORSAllowedMethods: getStringSliceEnv("CORS_ALLOWED_METHODS", []string{
				"GET", "POST", "PUT", "DELETE", "OPTIONS", "PATCH",
			}),
			CORSAllowedHeaders: getStringSliceEnv("CORS_ALLOWED_HEADERS", []string{
				"Origin", "Content-Type", "Content-Length", "Accept-Encoding",
				"X-CSRF-Token", "Authorization", "X-Requested-With", "X-API-Key",
			}),
			TrustedProxies: getStringSliceEnv("TRUSTED_PROXIES", []string{}),
		},
		RateLimit: RateLimitSettings{
			Enabled:         getBoolEnv("RATE_LIMIT_ENABLED", true),
			DefaultTPS:      getIntEnv("RATE_LIMIT_DEFAULT_TPS", 10),
			BurstSize:       getIntEnv("RATE_LIMIT_BURST_SIZE", 20),
			CleanupInterval: getDurationEnv("RATE_LIMIT_CLEANUP_INTERVAL", "5m"),
		},
	}

	// Validate configuration
	if err := config.Validate(); err != nil {
		return nil, fmt.Errorf("configuration validation failed: %w", err)
	}

	return config, nil
}

// Validate validates the configuration
func (c *ServerConfig) Validate() error {
	// Validate server settings
	if c.Server.Port == "" {
		return fmt.Errorf("server port is required")
	}

	// Validate database settings
	if c.Database.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.Database.User == "" {
		return fmt.Errorf("database user is required")
	}
	if c.Database.Name == "" {
		return fmt.Errorf("database name is required")
	}

	// Validate JWT settings
	if c.JWT.Secret == "" || c.JWT.Secret == "your-secret-key-change-in-production" {
		return fmt.Errorf("JWT secret must be set and different from default")
	}

	// Validate Redis settings
	if c.Redis.Host == "" {
		return fmt.Errorf("redis host is required")
	}

	return nil
}

// GetDatabaseDSN returns the database connection string
func (c *ServerConfig) GetDatabaseDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

// GetRedisAddress returns the Redis address
func (c *ServerConfig) GetRedisAddress() string {
	return fmt.Sprintf("%s:%s", c.Redis.Host, c.Redis.Port)
}

// IsProduction returns true if running in production
func (c *ServerConfig) IsProduction() bool {
	return c.Server.Environment == "production"
}

// IsDevelopment returns true if running in development
func (c *ServerConfig) IsDevelopment() bool {
	return c.Server.Environment == "development"
}

// Helper functions for environment variable parsing

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getIntEnv(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

func getBoolEnv(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}

func getDurationEnv(key, defaultValue string) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	duration, _ := time.ParseDuration(defaultValue)
	return duration
}

func getStringSliceEnv(key string, defaultValue []string) []string {
	if value := os.Getenv(key); value != "" {
		return strings.Split(value, ",")
	}
	return defaultValue
}
