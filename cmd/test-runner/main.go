package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"time"

	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("🚀 SmartSure Comprehensive Test Runner")
	fmt.Println("=====================================")

	// Load environment variables
	if err := godotenv.Load("../../config.yaml"); err != nil {
		log.Println("Warning: Could not load config.yaml, using environment variables")
	}

	// Check if database is available
	fmt.Println("🔍 Checking database connectivity...")
	if !checkDatabase() {
		fmt.Println("❌ Database not available. Please ensure PostgreSQL is running.")
		os.Exit(1)
	}

	// Seed test data
	fmt.Println("🌱 Seeding production test data...")
	if err := seedTestData(); err != nil {
		fmt.Printf("❌ Failed to seed test data: %v\n", err)
		os.Exit(1)
	}

	// Start the API server in background
	fmt.Println("🖥️ Starting API server...")
	serverCmd := startAPIServer()
	defer serverCmd.Process.Kill()

	// Wait for server to start
	time.Sleep(5 * time.Second)

	// Run comprehensive tests
	fmt.Println("🧪 Running comprehensive API tests...")
	if err := runTests(); err != nil {
		fmt.Printf("❌ Tests failed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("✅ All tests passed successfully!")
}

func checkDatabase() bool {
	// Simple database connectivity check
	cmd := exec.Command("pg_isready",
		"-h", getEnvOrDefault("DB_HOST", "localhost"),
		"-p", getEnvOrDefault("DB_PORT", "5432"),
		"-U", getEnvOrDefault("DB_USER", "postgres"),
		"-d", getEnvOrDefault("DB_NAME", "smartsure_test"))

	err := cmd.Run()
	return err == nil
}

func seedTestData() error {
	// Run the production data seeder
	cmd := exec.Command("go", "run", "../../scripts/seed/production_data.go")
	cmd.Dir = "../../"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func startAPIServer() *exec.Cmd {
	// Start the API server
	cmd := exec.Command("go", "run", "../api/main.go")
	cmd.Dir = "../../"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		log.Fatalf("Failed to start API server: %v", err)
	}

	fmt.Printf("API server started with PID: %d\n", cmd.Process.Pid)
	return cmd
}

func runTests() error {
	// Run the comprehensive test suite
	cmd := exec.Command("go", "test", "-v", "../../tests/e2e/comprehensive_test.go",
		"-timeout", "30m",
		"-run", "TestComprehensiveTestSuite")

	cmd.Dir = "../../"
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}