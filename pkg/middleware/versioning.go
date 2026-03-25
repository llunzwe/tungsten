package middleware

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	
	"github.com/gin-gonic/gin"
	
	"smartsure/pkg/errors"
)

// APIVersion represents an API version
type APIVersion struct {
	Version         string
	Deprecated      bool
	DeprecationDate *time.Time
	SunsetDate      *time.Time
	MinVersion      string
	MaxVersion      string
}

// VersionConfig holds versioning configuration
type VersionConfig struct {
	DefaultVersion string
	Versions       map[string]*APIVersion
	HeaderName     string // Default: X-API-Version
	QueryParam     string // Default: api-version
}

// APIVersioning middleware for API version management
func APIVersioning(config *VersionConfig) gin.HandlerFunc {
	if config.HeaderName == "" {
		config.HeaderName = "X-API-Version"
	}
	if config.QueryParam == "" {
		config.QueryParam = "api-version"
	}
	if config.DefaultVersion == "" {
		config.DefaultVersion = "v1"
	}

	return func(c *gin.Context) {
		var version string

		// Check header first (highest priority)
		if v := c.GetHeader(config.HeaderName); v != "" {
			version = v
		} else if v := c.Query(config.QueryParam); v != "" {
			// Then check query parameter
			version = v
		} else if strings.Contains(c.Request.URL.Path, "/api/") {
			// Extract from URL path
			parts := strings.Split(c.Request.URL.Path, "/")
			for i, part := range parts {
				if part == "api" && i+1 < len(parts) {
					if strings.HasPrefix(parts[i+1], "v") {
						version = parts[i+1]
						break
					}
				}
			}
		}

		// Use default if no version specified
		if version == "" {
			version = config.DefaultVersion
		}

		// Validate version
		apiVersion, exists := config.Versions[version]
		if !exists {
			errors.NewProblemDetails(
				"https://api.smartsure.com/errors/unsupported-version",
				"Unsupported API Version",
				http.StatusBadRequest,
				fmt.Sprintf("API version '%s' is not supported. Supported versions: %s", version, getSupportedVersions(config)),
				c.Request.URL.Path,
			).WithExtensions(map[string]interface{}{
				"requested_version":  version,
				"supported_versions": getSupportedVersionsList(config),
				"default_version":    config.DefaultVersion,
			}).Send(c)
			c.Abort()
			return
		}

		// Check if version is deprecated
		if apiVersion.Deprecated {
			c.Header("X-API-Deprecated", "true")
			if apiVersion.DeprecationDate != nil {
				c.Header("X-API-Deprecation-Date", apiVersion.DeprecationDate.Format(time.RFC3339))
			}
			if apiVersion.SunsetDate != nil {
				c.Header("X-API-Sunset-Date", apiVersion.SunsetDate.Format(time.RFC3339))

				// Check if sunset date has passed
				if time.Now().After(*apiVersion.SunsetDate) {
					errors.NewProblemDetails(
						"https://api.smartsure.com/errors/version-sunset",
						"API Version Sunset",
						http.StatusGone,
						fmt.Sprintf("API version '%s' has been sunset and is no longer available. Please upgrade to a newer version.", version),
						c.Request.URL.Path,
					).WithExtensions(map[string]interface{}{
						"sunset_date":         apiVersion.SunsetDate.Format(time.RFC3339),
						"recommended_version": config.DefaultVersion,
						"supported_versions":  getSupportedVersionsList(config),
					}).Send(c)
					c.Abort()
					return
				}
			}
		}

		// Set version in context for use by handlers
		c.Set("api_version", version)
		c.Set("api_version_config", apiVersion)

		// Add version headers to response
		c.Header("X-API-Version", version)
		c.Header("X-API-Version-Supported", getSupportedVersions(config))

		c.Next()
	}
}

// VersionAwareHandler allows handlers to respond differently based on version
func VersionAwareHandler(handlers map[string]gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		version, exists := c.Get("api_version")
		if !exists {
			version = "v1" // Default version
		}

		versionStr := version.(string)
		handler, exists := handlers[versionStr]
		if !exists {
			// Try to find a default handler
			if defaultHandler, ok := handlers["default"]; ok {
				defaultHandler(c)
				return
			}

			errors.NewProblemDetails(
				"https://api.smartsure.com/errors/handler-not-found",
				"Handler Not Found",
				http.StatusNotImplemented,
				fmt.Sprintf("No handler implemented for API version '%s'", versionStr),
				c.Request.URL.Path,
			).Send(c)
			return
		}

		handler(c)
	}
}

// RequireMinVersion ensures the request is using at least the specified version
func RequireMinVersion(minVersion string) gin.HandlerFunc {
	return func(c *gin.Context) {
		currentVersion, exists := c.Get("api_version")
		if !exists {
			c.Next()
			return
		}

		if !isVersionGreaterOrEqual(currentVersion.(string), minVersion) {
			errors.NewProblemDetails(
				"https://api.smartsure.com/errors/version-too-old",
				"API Version Too Old",
				http.StatusBadRequest,
				fmt.Sprintf("This endpoint requires API version %s or higher. You are using version %s.", minVersion, currentVersion),
				c.Request.URL.Path,
			).WithExtensions(map[string]interface{}{
				"minimum_version": minVersion,
				"current_version": currentVersion,
			}).Send(c)
			c.Abort()
			return
		}

		c.Next()
	}
}

// Helper functions
func getSupportedVersions(config *VersionConfig) string {
	var versions []string
	for v := range config.Versions {
		versions = append(versions, v)
	}
	return strings.Join(versions, ", ")
}

func getSupportedVersionsList(config *VersionConfig) []string {
	var versions []string
	for v := range config.Versions {
		versions = append(versions, v)
	}
	return versions
}

func isVersionGreaterOrEqual(current, minimum string) bool {
	// Simple version comparison (assumes vX format)
	currentNum := extractVersionNumber(current)
	minimumNum := extractVersionNumber(minimum)
	return currentNum >= minimumNum
}

func extractVersionNumber(version string) int {
	// Remove 'v' prefix and convert to int
	version = strings.TrimPrefix(version, "v")
	parts := strings.Split(version, ".")
	if len(parts) > 0 {
		if num, err := strconv.Atoi(parts[0]); err == nil {
			return num
		}
	}
	return 0
}

// CreateDefaultVersionConfig creates a default version configuration
func CreateDefaultVersionConfig() *VersionConfig {
	v1Sunset := time.Date(2025, 12, 31, 0, 0, 0, 0, time.UTC)

	return &VersionConfig{
		DefaultVersion: "v2",
		Versions: map[string]*APIVersion{
			"v1": {
				Version:         "v1",
				Deprecated:      true,
				DeprecationDate: &time.Time{},
				SunsetDate:      &v1Sunset,
			},
			"v2": {
				Version:    "v2",
				Deprecated: false,
			},
			"v3-beta": {
				Version:    "v3-beta",
				Deprecated: false,
			},
		},
		HeaderName: "X-API-Version",
		QueryParam: "api-version",
	}
}
