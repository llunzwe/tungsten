package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Init initializes the configuration
func Init() error {
	// Set default values
	setDefaults()

	// Read environment variables
	viper.AutomaticEnv()
	viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

	// Read config file if specified
	configFile := viper.GetString("config.file")
	if configFile != "" {
		viper.SetConfigFile(configFile)
		if err := viper.ReadInConfig(); err != nil {
			return fmt.Errorf("failed to read config file: %w", err)
		}
	}

	return nil
}

// setDefaults sets default configuration values
func setDefaults() {
	// Server configuration
	viper.SetDefault("server.port", "8080")
	viper.SetDefault("server.host", "0.0.0.0")
	viper.SetDefault("server.read_timeout", 15*time.Second)
	viper.SetDefault("server.write_timeout", 15*time.Second)
	viper.SetDefault("server.idle_timeout", 60*time.Second)
	viper.SetDefault("server.max_request_size", 10*1024*1024) // 10MB

	// Environment
	viper.SetDefault("environment", "development")
	viper.SetDefault("log_level", "info")
	viper.SetDefault("log_format", "json")

	// Database configuration
	viper.SetDefault("database.host", "localhost")
	viper.SetDefault("database.port", "5432")
	viper.SetDefault("database.user", "smartsure")
	viper.SetDefault("database.password", "password")
	viper.SetDefault("database.name", "smartsure")
	viper.SetDefault("database.sslmode", "disable")
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("database.conn_max_lifetime", 5*time.Minute)
	viper.SetDefault("database.log_level", "info")

	// Redis configuration
	viper.SetDefault("redis.host", "localhost")
	viper.SetDefault("redis.port", "6379")
	viper.SetDefault("redis.password", "")
	viper.SetDefault("redis.db", 0)
	viper.SetDefault("redis.pool_size", 10)
	viper.SetDefault("redis.min_idle_conns", 5)

	// Kafka configuration
	viper.SetDefault("kafka.brokers", []string{"localhost:9092"})
	viper.SetDefault("kafka.topic_prefix", "smartsure")
	viper.SetDefault("kafka.max_message_bytes", 1000000)
	viper.SetDefault("kafka.required_acks", "one")
	viper.SetDefault("kafka.timeout", 30*time.Second)
	viper.SetDefault("kafka.compression", "none")

	// JWT configuration
	viper.SetDefault("jwt.secret", "")
	viper.SetDefault("jwt.expiration", 24*time.Hour)
	viper.SetDefault("jwt.refresh_expiration", 7*24*time.Hour)

	// Security configuration
	viper.SetDefault("security.cors.allowed_origins", []string{"*"})
	viper.SetDefault("security.cors.allowed_methods", []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"})
	viper.SetDefault("security.cors.allowed_headers", []string{"*"})
	viper.SetDefault("security.rate_limit.enabled", true)
	viper.SetDefault("security.rate_limit.requests_per_minute", 100)

	// Monitoring configuration
	viper.SetDefault("monitoring.enabled", true)
	viper.SetDefault("monitoring.prometheus.enabled", true)
	viper.SetDefault("monitoring.prometheus.path", "/metrics")
	viper.SetDefault("monitoring.health_check.enabled", true)
	viper.SetDefault("monitoring.health_check.path", "/health")

	// External services configuration
	viper.SetDefault("external.kyc.service_url", "https://kyc-service.example.com")
	viper.SetDefault("external.kyc.api_key", "")
	viper.SetDefault("external.payment.service_url", "https://payment-service.example.com")
	viper.SetDefault("external.payment.api_key", "")
	viper.SetDefault("external.notification.service_url", "https://notification-service.example.com")
	viper.SetDefault("external.notification.api_key", "")
	viper.SetDefault("external.device_intelligence.base_url", "http://localhost:8080")
	viper.SetDefault("external.device_intelligence.enabled", false)
	viper.SetDefault("external.device_intelligence.timeout", 30*time.Second)
	viper.SetDefault("external.device_intelligence.fallback_to_local", true)

	// Blockchain configuration
	viper.SetDefault("blockchain.fabric.network", "insurance-network")
	viper.SetDefault("blockchain.fabric.channel", "policy-channel")
	viper.SetDefault("blockchain.fabric.chaincode", "insurance-chaincode")
	viper.SetDefault("blockchain.fabric.organization", "insurer-org")
	viper.SetDefault("blockchain.fabric.user", "admin")
	viper.SetDefault("blockchain.fabric.config_path", "./config/fabric")
	viper.SetDefault("blockchain.fabric.enabled", false)
	viper.SetDefault("blockchain.fabric.timeout_seconds", 30)
	viper.SetDefault("blockchain.fabric.max_retries", 3)
	viper.SetDefault("blockchain.fabric.retry_delay_seconds", 5)

	// AI/ML configuration
	viper.SetDefault("ai.fraud_detection.enabled", true)
	viper.SetDefault("ai.fraud_detection.model_path", "./models/fraud_detection")
	viper.SetDefault("ai.fraud_detection.threshold", 0.7)
	
	// OpenAI API configuration
	viper.SetDefault("ai.openai.api_key", "")
	viper.SetDefault("ai.openai.model", "gpt-4o-mini")  // Cost-effective default
	viper.SetDefault("ai.openai.base_url", "https://api.openai.com/v1")
	viper.SetDefault("ai.openai.timeout", 30*time.Second)
	viper.SetDefault("ai.openai.max_retries", 3)
	viper.SetDefault("ai.openai.retry_delay", 2*time.Second)
	
	// OpenAI feature flags
	viper.SetDefault("ai.openai.enabled", true)
	viper.SetDefault("ai.openai.fraud_detection.enabled", true)
	viper.SetDefault("ai.openai.document_processing.enabled", true)
	viper.SetDefault("ai.openai.communication.enabled", true)
	
	// Caching configuration
	viper.SetDefault("ai.openai.cache.enabled", true)
	viper.SetDefault("ai.openai.cache.ttl_fraud", 3600)      // 1 hour
	viper.SetDefault("ai.openai.cache.ttl_documents", 86400)  // 24 hours
	viper.SetDefault("ai.openai.cache.ttl_communications", 3600)
	
	// Rate limiting
	viper.SetDefault("ai.openai.rate_limit.requests_per_minute", 50)
	viper.SetDefault("ai.openai.rate_limit.requests_per_day", 10000)

	// IoT configuration
	viper.SetDefault("iot.enabled", true)
	viper.SetDefault("iot.mqtt.broker", "localhost:1883")
	viper.SetDefault("iot.mqtt.client_id", "smartsure-iot")
	viper.SetDefault("iot.mqtt.username", "")
	viper.SetDefault("iot.mqtt.password", "")
	viper.SetDefault("iot.mqtt.keep_alive", 60*time.Second)

	// Storage configuration
	viper.SetDefault("storage.type", "local") // local, s3, gcs
	viper.SetDefault("storage.local.path", "./storage")
	viper.SetDefault("storage.s3.bucket", "smartsure-storage")
	viper.SetDefault("storage.s3.region", "us-east-1")
	viper.SetDefault("storage.s3.access_key", "")
	viper.SetDefault("storage.s3.secret_key", "")

	// Email configuration
	viper.SetDefault("email.enabled", true)
	viper.SetDefault("email.provider", "smtp") // smtp, sendgrid, aws-ses
	viper.SetDefault("email.smtp.host", "localhost")
	viper.SetDefault("email.smtp.port", 587)
	viper.SetDefault("email.smtp.username", "")
	viper.SetDefault("email.smtp.password", "")
	viper.SetDefault("email.from_address", "noreply@smartsure.com")
	viper.SetDefault("email.from_name", "SmartSure")

	// SMS configuration
	viper.SetDefault("sms.enabled", true)
	viper.SetDefault("sms.provider", "twilio") // twilio, aws-sns
	viper.SetDefault("sms.twilio.account_sid", "")
	viper.SetDefault("sms.twilio.auth_token", "")
	viper.SetDefault("sms.twilio.from_number", "")

	// Feature flags
	viper.SetDefault("features.iot.enabled", true)
	viper.SetDefault("features.ai.enabled", true)
	viper.SetDefault("features.multi_tenant.enabled", false)
	viper.SetDefault("features.audit.enabled", true)
	viper.SetDefault("features.analytics.enabled", true)
	viper.SetDefault("features.device_intelligence.enabled", true)
	viper.SetDefault("features.device_intelligence.fallback_to_local", true)
	viper.SetDefault("features.blockchain.enabled", false) // Initially disabled for safety
	viper.SetDefault("features.blockchain.fallback_to_local", true)
}

// GetString returns a string configuration value
func GetString(key string) string {
	return viper.GetString(key)
}

// GetInt returns an integer configuration value
func GetInt(key string) int {
	return viper.GetInt(key)
}

// GetBool returns a boolean configuration value
func GetBool(key string) bool {
	return viper.GetBool(key)
}

// GetDuration returns a duration configuration value
func GetDuration(key string) time.Duration {
	return viper.GetDuration(key)
}

// GetStringSlice returns a string slice configuration value
func GetStringSlice(key string) []string {
	return viper.GetStringSlice(key)
}

// IsDevelopment returns true if the environment is development
func IsDevelopment() bool {
	return viper.GetString("environment") == "development"
}

// IsProduction returns true if the environment is production
func IsProduction() bool {
	return viper.GetString("environment") == "production"
}

// IsStaging returns true if the environment is staging
func IsStaging() bool {
	return viper.GetString("environment") == "staging"
}

// GetLogLevel returns the configured log level
func GetLogLevel() string {
	return viper.GetString("log_level")
}

// GetLogFormat returns the configured log format
func GetLogFormat() string {
	return viper.GetString("log_format")
}
