package errors

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// ProblemDetails implements RFC 7807 Problem Details for HTTP APIs
type ProblemDetails struct {
	Type       string                 `json:"type"`
	Title      string                 `json:"title"`
	Status     int                    `json:"status"`
	Detail     string                 `json:"detail"`
	Instance   string                 `json:"instance"`
	TraceID    string                 `json:"traceId,omitempty"`
	Timestamp  string                 `json:"timestamp"`
	Extensions map[string]interface{} `json:"extensions,omitempty"`
}

// Common problem types
const (
	TypeValidationFailed    = "https://api.smartsure.com/errors/validation-failed"
	TypeResourceNotFound    = "https://api.smartsure.com/errors/resource-not-found"
	TypeUnauthorized        = "https://api.smartsure.com/errors/unauthorized"
	TypeForbidden           = "https://api.smartsure.com/errors/forbidden"
	TypeConflict            = "https://api.smartsure.com/errors/conflict"
	TypeRateLimitExceeded   = "https://api.smartsure.com/errors/rate-limit-exceeded"
	TypeInternalServerError = "https://api.smartsure.com/errors/internal-server-error"
	TypeServiceUnavailable  = "https://api.smartsure.com/errors/service-unavailable"
	TypeBadGateway          = "https://api.smartsure.com/errors/bad-gateway"
	TypeRequestTimeout      = "https://api.smartsure.com/errors/request-timeout"
	TypePaymentRequired     = "https://api.smartsure.com/errors/payment-required"
	TypeQuotaExceeded       = "https://api.smartsure.com/errors/quota-exceeded"
)

// NewProblemDetails creates a new problem details response
func NewProblemDetails(problemType, title string, status int, detail, instance string) *ProblemDetails {
	return &ProblemDetails{
		Type:      problemType,
		Title:     title,
		Status:    status,
		Detail:    detail,
		Instance:  instance,
		TraceID:   uuid.New().String(),
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

// WithExtensions adds extensions to the problem details
func (p *ProblemDetails) WithExtensions(extensions map[string]interface{}) *ProblemDetails {
	p.Extensions = extensions
	return p
}

// WithTraceID sets a specific trace ID
func (p *ProblemDetails) WithTraceID(traceID string) *ProblemDetails {
	p.TraceID = traceID
	return p
}

// Send sends the problem details response
func (p *ProblemDetails) Send(c *gin.Context) {
	c.Header("Content-Type", "application/problem+json")
	c.JSON(p.Status, p)
}

// Common problem generators
func ValidationFailed(c *gin.Context, detail string, validationErrors map[string][]string) {
	problem := NewProblemDetails(
		TypeValidationFailed,
		"Validation Failed",
		http.StatusBadRequest,
		detail,
		c.Request.URL.Path,
	).WithExtensions(map[string]interface{}{
		"validation_errors": validationErrors,
	})

	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		problem.WithTraceID(requestID)
	}

	problem.Send(c)
}

func ResourceNotFound(c *gin.Context, resourceType, resourceID string) {
	problem := NewProblemDetails(
		TypeResourceNotFound,
		"Resource Not Found",
		http.StatusNotFound,
		fmt.Sprintf("%s with ID '%s' was not found", resourceType, resourceID),
		c.Request.URL.Path,
	).WithExtensions(map[string]interface{}{
		"resource_type": resourceType,
		"resource_id":   resourceID,
	})

	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		problem.WithTraceID(requestID)
	}

	problem.Send(c)
}

func Unauthorized(c *gin.Context, detail string) {
	problem := NewProblemDetails(
		TypeUnauthorized,
		"Authentication Required",
		http.StatusUnauthorized,
		detail,
		c.Request.URL.Path,
	)

	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		problem.WithTraceID(requestID)
	}

	problem.Send(c)
}

func Forbidden(c *gin.Context, detail string) {
	problem := NewProblemDetails(
		TypeForbidden,
		"Access Denied",
		http.StatusForbidden,
		detail,
		c.Request.URL.Path,
	)

	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		problem.WithTraceID(requestID)
	}

	problem.Send(c)
}

func RateLimitExceeded(c *gin.Context, retryAfter int, limit int, window string) {
	problem := NewProblemDetails(
		TypeRateLimitExceeded,
		"Rate Limit Exceeded",
		http.StatusTooManyRequests,
		fmt.Sprintf("Rate limit of %d requests per %s exceeded. Please retry after %d seconds.", limit, window, retryAfter),
		c.Request.URL.Path,
	).WithExtensions(map[string]interface{}{
		"retry_after": retryAfter,
		"limit":       limit,
		"window":      window,
	})

	c.Header("Retry-After", fmt.Sprintf("%d", retryAfter))
	c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
	c.Header("X-RateLimit-Remaining", "0")
	c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Unix()+int64(retryAfter)))

	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		problem.WithTraceID(requestID)
	}

	problem.Send(c)
}

func InternalServerError(c *gin.Context, err error) {
	detail := "An unexpected error occurred while processing your request"
	if err != nil {
		detail = err.Error()
	}

	problem := NewProblemDetails(
		TypeInternalServerError,
		"Internal Server Error",
		http.StatusInternalServerError,
		detail,
		c.Request.URL.Path,
	).WithExtensions(map[string]interface{}{
		"error_id": uuid.New().String(),
		"support":  "Please contact support with the error_id if this problem persists",
	})

	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		problem.WithTraceID(requestID)
	}

	problem.Send(c)
}

func ServiceUnavailable(c *gin.Context, service string, retryAfter int) {
	problem := NewProblemDetails(
		TypeServiceUnavailable,
		"Service Unavailable",
		http.StatusServiceUnavailable,
		fmt.Sprintf("The %s service is temporarily unavailable. Please try again later.", service),
		c.Request.URL.Path,
	).WithExtensions(map[string]interface{}{
		"service":     service,
		"retry_after": retryAfter,
	})

	c.Header("Retry-After", fmt.Sprintf("%d", retryAfter))

	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		problem.WithTraceID(requestID)
	}

	problem.Send(c)
}

// MarshalJSON implements json.Marshaler
func (p *ProblemDetails) MarshalJSON() ([]byte, error) {
	type Alias ProblemDetails
	return json.Marshal(&struct {
		*Alias
	}{
		Alias: (*Alias)(p),
	})
}
