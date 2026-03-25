package logger

import (
	"os"

	"smartsure/pkg/config"

	"github.com/sirupsen/logrus"
)

// Logger is an alias for logrus.Logger for easier usage
type Logger = logrus.Logger

// New creates a new logger instance
func New() *logrus.Logger {
	logger := logrus.New()

	// Set log level
	level, err := logrus.ParseLevel(config.GetLogLevel())
	if err != nil {
		level = logrus.InfoLevel
	}
	logger.SetLevel(level)

	// Set log format
	if config.GetLogFormat() == "json" {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	} else {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
		})
	}

	// Set output
	logger.SetOutput(os.Stdout)

	// Add default fields
	logger.AddHook(&DefaultFieldsHook{
		Service:     "smartsure-api",
		Version:     "1.0.0",
		Environment: config.GetString("environment"),
	})

	return logger
}

// DefaultFieldsHook adds default fields to all log entries
type DefaultFieldsHook struct {
	Service     string
	Version     string
	Environment string
}

// Levels returns the log levels this hook should fire on
func (h *DefaultFieldsHook) Levels() []logrus.Level {
	return logrus.AllLevels
}

// Fire is called when a log event is fired
func (h *DefaultFieldsHook) Fire(entry *logrus.Entry) error {
	entry.Data["service"] = h.Service
	entry.Data["version"] = h.Version
	entry.Data["environment"] = h.Environment
	return nil
}

// WithContext creates a logger with context fields
func WithContext(logger *logrus.Logger, fields map[string]interface{}) *logrus.Entry {
	return logger.WithFields(fields)
}

// WithRequest creates a logger with request context
func WithRequest(logger *logrus.Logger, method, path, clientIP, userAgent string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"method":     method,
		"path":       path,
		"client_ip":  clientIP,
		"user_agent": userAgent,
	})
}

// WithUser creates a logger with user context
func WithUser(logger *logrus.Logger, userID, userType string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"user_id":   userID,
		"user_type": userType,
	})
}

// WithTransaction creates a logger with transaction context
func WithTransaction(logger *logrus.Logger, txID, correlationID string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"transaction_id": txID,
		"correlation_id": correlationID,
	})
}

// WithBlockchain creates a logger with blockchain context
func WithBlockchain(logger *logrus.Logger, channelID, chaincodeID, txID string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"channel_id":       channelID,
		"chaincode_id":     chaincodeID,
		"blockchain_tx_id": txID,
	})
}

// WithDevice creates a logger with device context
func WithDevice(logger *logrus.Logger, deviceID, deviceType, imei string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"device_id":   deviceID,
		"device_type": deviceType,
		"imei":        imei,
	})
}

// WithPolicy creates a logger with policy context
func WithPolicy(logger *logrus.Logger, policyID, policyType, customerID string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"policy_id":   policyID,
		"policy_type": policyType,
		"customer_id": customerID,
	})
}

// WithClaim creates a logger with claim context
func WithClaim(logger *logrus.Logger, claimID, claimType, policyID string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"claim_id":   claimID,
		"claim_type": claimType,
		"policy_id":  policyID,
	})
}

// WithIoT creates a logger with IoT context
func WithIoT(logger *logrus.Logger, deviceID, sensorType string, value float64) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"device_id":    deviceID,
		"sensor_type":  sensorType,
		"sensor_value": value,
	})
}

// WithFraud creates a logger with fraud detection context
func WithFraud(logger *logrus.Logger, entityID, entityType string, fraudScore float64) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"entity_id":   entityID,
		"entity_type": entityType,
		"fraud_score": fraudScore,
	})
}

// WithPerformance creates a logger with performance metrics
func WithPerformance(logger *logrus.Logger, operation string, duration float64) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"operation":   operation,
		"duration_ms": duration,
	})
}

// WithError creates a logger with error context
func WithError(logger *logrus.Logger, err error, context map[string]interface{}) *logrus.Entry {
	fields := logrus.Fields{
		"error": err.Error(),
	}

	// Add context fields
	for key, value := range context {
		fields[key] = value
	}

	return logger.WithFields(fields)
}

// WithMetrics creates a logger with metrics context
func WithMetrics(logger *logrus.Logger, metrics map[string]interface{}) *logrus.Entry {
	return logger.WithFields(metrics)
}

// WithAudit creates a logger with audit context
func WithAudit(logger *logrus.Logger, action, resourceType, resourceID, userID string) *logrus.Entry {
	return logger.WithFields(logrus.Fields{
		"audit_action":        action,
		"audit_resource_type": resourceType,
		"audit_resource_id":   resourceID,
		"audit_user_id":       userID,
	})
}
