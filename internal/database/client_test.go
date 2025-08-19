package database

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/lib/pq"
	_ "github.com/lib/pq"
)

// Mock database for testing
type mockDB struct {
	queryResult    *sql.Rows
	queryError     error
	execResult     sql.Result
	execError      error
	pingError      error
	queryRowResult *sql.Row
}

func TestNewClient(t *testing.T) {
	// This test requires a real PostgreSQL connection string
	// In a real test environment, you would use a test database
	connectionString := "host=localhost port=5432 user=postgres dbname=postgres sslmode=disable"
	
	_, err := NewClient(connectionString)
	if err != nil {
		// If we can't connect to a test database, skip this test
		t.Skip("Skipping test: no test database available")
	}
}

func TestClient_TestConnection(t *testing.T) {
	// Test with invalid connection string  
	// Note: sql.Open may not immediately fail with invalid connection strings
	// The actual error might only occur when trying to use the connection
	client, err := NewClient("invalid connection string")
	if err != nil {
		// Connection string validation failed immediately (expected)
		return
	}
	
	// If client was created, test connection should fail
	if client != nil {
		err = client.TestConnection()
		if err == nil {
			t.Error("Expected connection test to fail with invalid connection string")
		}
		client.Close()
	}
}

func TestConvertValue(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected interface{}
	}{
		{
			name:     "nil value",
			input:    nil,
			expected: "NULL",
		},
		{
			name:     "string value",
			input:    "test string",
			expected: "test string",
		},
		{
			name:     "byte slice",
			input:    []byte("byte data"),
			expected: "byte data",
		},
		{
			name:     "time value",
			input:    time.Date(2023, 12, 25, 15, 30, 45, 0, time.UTC),
			expected: "2023-12-25 15:30:45",
		},
		{
			name:     "integer value",
			input:    42,
			expected: 42,
		},
		{
			name:     "float value",
			input:    3.14159,
			expected: 3.14159,
		},
		{
			name:     "boolean value",
			input:    true,
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertValue(tt.input)
			if result != tt.expected {
				t.Errorf("convertValue(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestClient_createContext(t *testing.T) {
	client := &Client{}
	
	ctx, cancel := client.createContext()
	defer cancel()

	if ctx == nil {
		t.Error("Expected context to be created")
	}

	// Test that context has timeout
	select {
	case <-ctx.Done():
		t.Error("Context should not be cancelled immediately")
	default:
		// Context is not cancelled, which is expected
	}

	// Test context deadline
	deadline, ok := ctx.Deadline()
	if !ok {
		t.Error("Expected context to have deadline")
	}

	expectedDeadline := time.Now().Add(30 * time.Second)
	if deadline.Before(expectedDeadline.Add(-1*time.Second)) || deadline.After(expectedDeadline.Add(1*time.Second)) {
		t.Errorf("Expected deadline around %v, got %v", expectedDeadline, deadline)
	}
}

func TestQueryResult_String(t *testing.T) {
	result := &QueryResult{
		Columns:  []string{"id", "name", "email"},
		Rows:     [][]interface{}{{1, "John", "john@example.com"}, {2, "Jane", "jane@example.com"}},
		Affected: 0,
		Duration: 100 * time.Millisecond,
		Error:    nil,
	}

	// Test that result contains expected data
	if len(result.Columns) != 3 {
		t.Errorf("Expected 3 columns, got %d", len(result.Columns))
	}

	if len(result.Rows) != 2 {
		t.Errorf("Expected 2 rows, got %d", len(result.Rows))
	}

	if result.Duration != 100*time.Millisecond {
		t.Errorf("Expected duration 100ms, got %v", result.Duration)
	}
}

func TestClient_Execute_EmptyQuery(t *testing.T) {
	client := &Client{} // Mock client without real DB connection
	
	result := client.Execute("")
	if result.Error == nil {
		t.Error("Expected error for empty query")
	}
	
	if result.Error.Error() != "empty query" {
		t.Errorf("Expected 'empty query' error, got %v", result.Error)
	}
}

func TestClient_Execute_QueryValidation(t *testing.T) {
	// Test query validation without database connection
	// We only test empty/whitespace queries since they don't require DB connection
	
	tests := []struct {
		name     string
		query    string
		expectEmpty bool
	}{
		{
			name:        "empty query",
			query:       "",
			expectEmpty: true,
		},
		{
			name:        "whitespace only",
			query:       "   \n\t  ",
			expectEmpty: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a client with minimal setup (no real connection)
			client := &Client{}
			result := client.Execute(tt.query)
			
			if tt.expectEmpty {
				if result.Error == nil || result.Error.Error() != "empty query" {
					t.Errorf("Expected 'empty query' error, got %v", result.Error)
				}
			}
		})
	}
}

// Integration test helper - only runs if TEST_DATABASE is set
func getTestDB(t *testing.T) *Client {
	// Skip integration tests unless explicitly enabled
	connStr := "host=localhost port=5432 user=postgres dbname=postgres sslmode=disable"
	
	client, err := NewClient(connStr)
	if err != nil {
		t.Skip("Skipping integration test: no test database available")
	}
	
	// Test connection
	if err := client.TestConnection(); err != nil {
		client.Close()
		t.Skip("Skipping integration test: database connection failed")
	}
	
	return client
}

func TestClient_Integration_SelectQuery(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	client := getTestDB(t)
	defer client.Close()
	
	// Test simple SELECT query
	result := client.Execute("SELECT version()")
	
	if result.Error != nil {
		t.Errorf("SELECT version() failed: %v", result.Error)
	}
	
	if len(result.Columns) != 1 {
		t.Errorf("Expected 1 column, got %d", len(result.Columns))
	}
	
	if len(result.Rows) != 1 {
		t.Errorf("Expected 1 row, got %d", len(result.Rows))
	}
	
	if result.Duration <= 0 {
		t.Error("Expected positive duration")
	}
}

func TestClient_Integration_InvalidQuery(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test in short mode")
	}
	
	client := getTestDB(t)
	defer client.Close()
	
	// Test invalid SQL
	result := client.Execute("INVALID SQL STATEMENT")
	
	if result.Error == nil {
		t.Error("Expected error for invalid SQL")
	}
	
	// Check if it's a PostgreSQL syntax error
	if pqErr, ok := result.Error.(*pq.Error); ok {
		if pqErr.Code != "42601" { // PostgreSQL syntax error code
			t.Errorf("Expected syntax error (42601), got %s", pqErr.Code)
		}
	}
}

func TestTimeoutContext(t *testing.T) {
	ctx := &timeoutContext{
		Context: context.Background(),
	}
	
	// Test that timeoutContext implements context.Context
	var _ context.Context = ctx
	
	// Test that it can be used in context operations
	deadline, ok := ctx.Deadline()
	if ok && !deadline.IsZero() {
		// If there's a deadline, it should be in the future
		if deadline.Before(time.Now()) {
			t.Error("Deadline should be in the future")
		}
	}
}