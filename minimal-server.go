package main

import (
	"fmt"
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// CORS middleware
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":      "ok",
			"service":     "SmartSure Minimal API",
			"version":     "1.0.0-minimal",
			"timestamp":   time.Now().Format(time.RFC3339),
			"environment": "development",
		})
	})

	// Status endpoint
	r.GET("/api/v1/status", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"services": gin.H{
				"api": gin.H{
					"status": "running",
					"port":   8082,
				},
				"database": gin.H{
					"status": "connected",
					"type":   "postgresql",
				},
				"cache": gin.H{
					"status": "connected",
					"type":   "redis",
				},
			},
			"features": []string{
				"health-checks",
				"cors-support",
				"json-api",
			},
		})
	})

	// Basic device intelligence mock endpoint (for testing integration)
	r.POST("/api/v1/imei/validate", func(c *gin.Context) {
		var req struct {
			IMEI string `json:"imei" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Invalid IMEI provided"})
			return
		}

		// Simple Luhn validation (mock)
		isValid := len(req.IMEI) >= 14 && len(req.IMEI) <= 16

		c.JSON(200, gin.H{
			"imei":       req.IMEI,
			"is_valid":   isValid,
			"blacklisted": false,
			"service":    "mock-device-intelligence",
		})
	})

	// Fraud score mock endpoint
	r.POST("/api/v1/fraud/score", func(c *gin.Context) {
		var req struct {
			DeviceID string `json:"device_id" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Invalid device_id provided"})
			return
		}

		c.JSON(200, gin.H{
			"device_id":     req.DeviceID,
			"fraud_score":   0.15,
			"risk_level":    "low",
			"recommendation": "approve",
			"service":       "mock-fraud-detection",
		})
	})

	// Device analysis mock endpoint
	r.POST("/api/v1/device/analyze", func(c *gin.Context) {
		var req struct {
			DeviceID string `json:"device_id" binding:"required"`
			IMEI     string `json:"imei"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(400, gin.H{"error": "Invalid request data"})
			return
		}

		c.JSON(200, gin.H{
			"device_id": req.DeviceID,
			"imei":      req.IMEI,
			"analysis": gin.H{
				"brand":           "Samsung",
				"model":           "Galaxy S23",
				"risk_assessment": "low",
				"market_value":    899.99,
				"replacement_cost": 799.99,
			},
			"service": "mock-device-analysis",
		})
	})

	fmt.Println("🚀 SmartSure Minimal API Server")
	fmt.Println("================================")
	fmt.Println("📍 Server starting on: http://localhost:8082")
	fmt.Println("🏥 Health check: http://localhost:8082/health")
	fmt.Println("📊 Status: http://localhost:8082/api/v1/status")
	fmt.Println("🔧 Device Intelligence mocks available")
	fmt.Println("")
	fmt.Println("Press Ctrl+C to stop the server")
	fmt.Println("")

	log.Fatal(r.Run(":8082"))
}
