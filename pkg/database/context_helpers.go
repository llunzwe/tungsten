package database

import (
	"context"

	"github.com/google/uuid"
)

// Context keys for database operations
type contextKey string

const (
	UserIDContextKey    contextKey = "user_id"
	TenantIDContextKey  contextKey = "tenant_id"
	TraceIDContextKey   contextKey = "trace_id"
	RequestIDContextKey contextKey = "request_id"
)

// GetUserIDFromContext extracts user ID from context
func GetUserIDFromContext(ctx context.Context) uuid.UUID {
	if ctx == nil {
		return uuid.Nil
	}

	if userID, ok := ctx.Value(UserIDContextKey).(uuid.UUID); ok {
		return userID
	}

	// Try string conversion as fallback
	if userIDStr, ok := ctx.Value(UserIDContextKey).(string); ok {
		if parsed, err := uuid.Parse(userIDStr); err == nil {
			return parsed
		}
	}

	return uuid.Nil
}

// GetTenantIDFromContext extracts tenant ID from context
func GetTenantIDFromContext(ctx context.Context) uuid.UUID {
	if ctx == nil {
		return uuid.Nil
	}

	if tenantID, ok := ctx.Value(TenantIDContextKey).(uuid.UUID); ok {
		return tenantID
	}

	// Try string conversion as fallback
	if tenantIDStr, ok := ctx.Value(TenantIDContextKey).(string); ok {
		if parsed, err := uuid.Parse(tenantIDStr); err == nil {
			return parsed
		}
	}

	return uuid.Nil
}

// GetTraceIDFromContext extracts trace ID from context
func GetTraceIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	if traceID, ok := ctx.Value(TraceIDContextKey).(string); ok {
		return traceID
	}

	return ""
}

// GetRequestIDFromContext extracts request ID from context
func GetRequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}

	if requestID, ok := ctx.Value(RequestIDContextKey).(string); ok {
		return requestID
	}

	return ""
}

// WithUserID adds user ID to context
func WithUserID(ctx context.Context, userID uuid.UUID) context.Context {
	return context.WithValue(ctx, UserIDContextKey, userID)
}

// WithTenantID adds tenant ID to context
func WithTenantID(ctx context.Context, tenantID uuid.UUID) context.Context {
	return context.WithValue(ctx, TenantIDContextKey, tenantID)
}

// WithTraceID adds trace ID to context
func WithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, TraceIDContextKey, traceID)
}

// WithRequestID adds request ID to context
func WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, RequestIDContextKey, requestID)
}

// WithAuditContext adds both user ID and tenant ID to context for audit operations
func WithAuditContext(ctx context.Context, userID, tenantID uuid.UUID) context.Context {
	ctx = WithUserID(ctx, userID)
	ctx = WithTenantID(ctx, tenantID)
	return ctx
}

// WithFullContext adds all context information for comprehensive tracking
func WithFullContext(ctx context.Context, userID, tenantID uuid.UUID, traceID, requestID string) context.Context {
	ctx = WithUserID(ctx, userID)
	ctx = WithTenantID(ctx, tenantID)
	ctx = WithTraceID(ctx, traceID)
	ctx = WithRequestID(ctx, requestID)
	return ctx
}
