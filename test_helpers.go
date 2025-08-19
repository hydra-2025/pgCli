package main

import (
	"os"
	"testing"
	"time"

	"pgcli/internal/database"
)

// TestHelper provides utilities for integration testing
type TestHelper struct {
	client        *database.Client
	connectionStr string
}

// NewTestHelper creates a new test helper
func NewTestHelper(t *testing.T) *TestHelper {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}

	// Try to get test database connection from environment
	connStr := os.Getenv("TEST_DATABASE_URL")
	if connStr == "" {
		// Default test connection (assumes local PostgreSQL)
		connStr = "host=localhost port=5432 user=postgres dbname=postgres sslmode=disable"
	}

	client, err := database.NewClient(connStr)
	if err != nil {
		t.Skip("Skipping integration test: failed to create database client:", err)
	}

	// Test connection
	if err := client.TestConnection(); err != nil {
		client.Close()
		t.Skip("Skipping integration test: database connection failed:", err)
	}

	return &TestHelper{
		client:        client,
		connectionStr: connStr,
	}
}

// Close cleans up the test helper
func (h *TestHelper) Close() error {
	if h.client != nil {
		return h.client.Close()
	}
	return nil
}

// Client returns the database client
func (h *TestHelper) Client() *database.Client {
	return h.client
}

// SetupTestData creates test tables and data
func (h *TestHelper) SetupTestData(t *testing.T) {
	// Create test table
	createTableSQL := `
		CREATE TABLE IF NOT EXISTS test_users (
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			email VARCHAR(150) UNIQUE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`
	
	result := h.client.Execute(createTableSQL)
	if result.Error != nil {
		t.Fatalf("Failed to create test table: %v", result.Error)
	}

	// Insert test data
	insertSQL := `
		INSERT INTO test_users (name, email) VALUES 
			('John Doe', 'john@test.com'),
			('Jane Smith', 'jane@test.com'),
			('Bob Johnson', 'bob@test.com')
		ON CONFLICT (email) DO NOTHING
	`
	
	result = h.client.Execute(insertSQL)
	if result.Error != nil {
		t.Fatalf("Failed to insert test data: %v", result.Error)
	}
}

// CleanupTestData removes test tables and data
func (h *TestHelper) CleanupTestData(t *testing.T) {
	// Drop test table
	dropSQL := "DROP TABLE IF EXISTS test_users"
	result := h.client.Execute(dropSQL)
	if result.Error != nil {
		t.Logf("Warning: Failed to cleanup test table: %v", result.Error)
	}
}

// AssertQueryResult checks query result expectations
func (h *TestHelper) AssertQueryResult(t *testing.T, result *database.QueryResult, expectedRows int, expectedCols int) {
	if result.Error != nil {
		t.Fatalf("Query failed: %v", result.Error)
	}

	if expectedCols > 0 && len(result.Columns) != expectedCols {
		t.Errorf("Expected %d columns, got %d", expectedCols, len(result.Columns))
	}

	if expectedRows > 0 && len(result.Rows) != expectedRows {
		t.Errorf("Expected %d rows, got %d", expectedRows, len(result.Rows))
	}

	if result.Duration <= 0 {
		t.Error("Expected positive query duration")
	}
}

// AssertNoError checks that query executed without error
func (h *TestHelper) AssertNoError(t *testing.T, result *database.QueryResult) {
	if result.Error != nil {
		t.Fatalf("Query failed unexpectedly: %v", result.Error)
	}
}

// AssertError checks that query failed with expected error
func (h *TestHelper) AssertError(t *testing.T, result *database.QueryResult) {
	if result.Error == nil {
		t.Fatal("Expected query to fail, but it succeeded")
	}
}

// RunWithTimeout runs a function with timeout
func (h *TestHelper) RunWithTimeout(t *testing.T, timeout time.Duration, fn func()) {
	done := make(chan bool, 1)
	
	go func() {
		fn()
		done <- true
	}()
	
	select {
	case <-done:
		// Function completed successfully
	case <-time.After(timeout):
		t.Fatalf("Function timed out after %v", timeout)
	}
}

// GetTestConnectionString returns the test database connection string
func (h *TestHelper) GetTestConnectionString() string {
	return h.connectionStr
}

// ExecuteTestFile executes SQL commands from a test file
func (h *TestHelper) ExecuteTestFile(t *testing.T, filename string) {
	content, err := os.ReadFile(filename)
	if err != nil {
		t.Fatalf("Failed to read test file %s: %v", filename, err)
	}

	sql := string(content)
	result := h.client.Execute(sql)
	if result.Error != nil {
		t.Fatalf("Failed to execute test file %s: %v", filename, result.Error)
	}
}

// WaitForCondition waits for a condition to be true with timeout
func (h *TestHelper) WaitForCondition(t *testing.T, timeout time.Duration, condition func() bool) {
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	timeoutChan := time.After(timeout)

	for {
		select {
		case <-ticker.C:
			if condition() {
				return
			}
		case <-timeoutChan:
			t.Fatalf("Condition was not met within timeout %v", timeout)
		}
	}
}

// PrintTestInfo prints information about the test environment
func (h *TestHelper) PrintTestInfo(t *testing.T) {
	result := h.client.Execute("SELECT version()")
	if result.Error == nil && len(result.Rows) > 0 {
		version := result.Rows[0][0]
		t.Logf("PostgreSQL Version: %v", version)
	}
	
	t.Logf("Connection String: %s", h.connectionStr)
}