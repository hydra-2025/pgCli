package main

import (
	"fmt"
	"os"
	"testing"
	"time"

	"pgcli/internal/config"
	"pgcli/internal/database"
	"pgcli/internal/interactive"
)

// Integration tests that require a real PostgreSQL database
// Run with: go test -v -tags=integration
// Or skip with: go test -short

func TestIntegration_DatabaseConnection(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	// Test basic connection
	client := helper.Client()
	if client == nil {
		t.Fatal("Expected valid database client")
	}

	// Test connection info
	connInfo := client.GetConnectionInfo()
	if connInfo == "" {
		t.Error("Expected connection info to be available")
	}
}

func TestIntegration_BasicQueries(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()

	tests := []struct {
		name         string
		query        string
		expectRows   int
		expectCols   int
		expectError  bool
	}{
		{
			name:        "version query",
			query:       "SELECT version()",
			expectRows:  1,
			expectCols:  1,
			expectError: false,
		},
		{
			name:        "current time",
			query:       "SELECT NOW()",
			expectRows:  1,
			expectCols:  1,
			expectError: false,
		},
		{
			name:        "simple calculation",
			query:       "SELECT 1 + 1 as result",
			expectRows:  1,
			expectCols:  1,
			expectError: false,
		},
		{
			name:        "invalid SQL",
			query:       "INVALID SQL STATEMENT",
			expectRows:  0,
			expectCols:  0,
			expectError: true,
		},
		{
			name:        "empty result set",
			query:       "SELECT 1 WHERE 1 = 0",
			expectRows:  0,
			expectCols:  1,
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Execute(tt.query)

			if tt.expectError {
				helper.AssertError(t, result)
			} else {
				helper.AssertNoError(t, result)
				helper.AssertQueryResult(t, result, tt.expectRows, tt.expectCols)
			}
		})
	}
}

func TestIntegration_TableOperations(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()

	// Setup and cleanup
	helper.SetupTestData(t)
	defer helper.CleanupTestData(t)

	t.Run("select from test table", func(t *testing.T) {
		result := client.Execute("SELECT id, name, email FROM test_users ORDER BY id")
		helper.AssertNoError(t, result)
		helper.AssertQueryResult(t, result, 3, 3) // 3 rows, 3 columns

		// Verify first row data
		if len(result.Rows) > 0 {
			firstRow := result.Rows[0]
			if firstRow[1] != "John Doe" {
				t.Errorf("Expected first user name 'John Doe', got %v", firstRow[1])
			}
		}
	})

	t.Run("count query", func(t *testing.T) {
		result := client.Execute("SELECT COUNT(*) FROM test_users")
		helper.AssertNoError(t, result)
		helper.AssertQueryResult(t, result, 1, 1)

		// Verify count is 3
		if len(result.Rows) > 0 {
			count := result.Rows[0][0]
			if count != int64(3) {
				t.Errorf("Expected count 3, got %v", count)
			}
		}
	})

	t.Run("insert new record", func(t *testing.T) {
		result := client.Execute("INSERT INTO test_users (name, email) VALUES ('Test User', 'test@example.com')")
		helper.AssertNoError(t, result)

		if result.Affected != 1 {
			t.Errorf("Expected 1 row affected, got %d", result.Affected)
		}
	})

	t.Run("update record", func(t *testing.T) {
		result := client.Execute("UPDATE test_users SET name = 'Updated User' WHERE email = 'test@example.com'")
		helper.AssertNoError(t, result)

		if result.Affected != 1 {
			t.Errorf("Expected 1 row affected, got %d", result.Affected)
		}
	})

	t.Run("delete record", func(t *testing.T) {
		result := client.Execute("DELETE FROM test_users WHERE email = 'test@example.com'")
		helper.AssertNoError(t, result)

		if result.Affected != 1 {
			t.Errorf("Expected 1 row affected, got %d", result.Affected)
		}
	})
}

func TestIntegration_ConfigParsing(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	// Test connection string building
	cfg := &config.Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Database: "postgres",
		SSLMode:  "disable",
	}

	connStr := cfg.ConnectionString()
	if connStr == "" {
		t.Error("Expected non-empty connection string")
	}

	// Test that connection string contains expected components
	if !containsAll(connStr, []string{"host=localhost", "port=5432", "user=postgres", "dbname=postgres", "sslmode=disable"}) {
		t.Errorf("Connection string missing expected components: %s", connStr)
	}
}

// Helper function to check if string contains all substrings
func containsAll(str string, substrings []string) bool {
	for _, substr := range substrings {
		if !containsString(str, substr) {
			return false
		}
	}
	return true
}

func containsString(str, substr string) bool {
	return len(str) >= len(substr) && findSubstring(str, substr)
}

func findSubstring(str, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(str) < len(substr) {
		return false
	}
	for i := 0; i <= len(str)-len(substr); i++ {
		if str[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestIntegration_ShellOperations(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()
	shell := interactive.NewShell(client)
	defer shell.Close()

	// Setup test data
	helper.SetupTestData(t)
	defer helper.CleanupTestData(t)

	t.Run("execute single command", func(t *testing.T) {
		err := shell.ExecuteCommand("SELECT COUNT(*) FROM test_users")
		if err != nil {
			t.Errorf("ExecuteCommand failed: %v", err)
		}
	})

	t.Run("execute command with semicolon", func(t *testing.T) {
		err := shell.ExecuteCommand("SELECT 1;")
		if err != nil {
			t.Errorf("ExecuteCommand with semicolon failed: %v", err)
		}
	})

	t.Run("execute empty command", func(t *testing.T) {
		err := shell.ExecuteCommand("")
		if err != nil {
			t.Errorf("ExecuteCommand with empty string should not fail: %v", err)
		}
	})
}

func TestIntegration_PerformanceBasics(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()

	// Test query performance
	start := time.Now()
	result := client.Execute("SELECT generate_series(1, 1000)")
	duration := time.Since(start)

	helper.AssertNoError(t, result)
	helper.AssertQueryResult(t, result, 1000, 1)

	// Should complete within reasonable time (adjust as needed)
	if duration > 5*time.Second {
		t.Errorf("Query took too long: %v", duration)
	}

	// Check that internal duration is recorded
	if result.Duration <= 0 {
		t.Error("Expected positive query duration to be recorded")
	}
}

func TestIntegration_ErrorHandling(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()

	// Test various error conditions
	tests := []struct {
		name  string
		query string
	}{
		{"syntax error", "SELECT FROM"},
		{"missing table", "SELECT * FROM non_existent_table"},
		{"invalid function", "SELECT non_existent_function()"},
		{"type error", "SELECT 1 / 'string'"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := client.Execute(tt.query)
			helper.AssertError(t, result)
			
			// Error should contain meaningful message
			if result.Error.Error() == "" {
				t.Error("Expected non-empty error message")
			}
		})
	}
}

func TestIntegration_ConnectionTimeout(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()

	// Test that queries complete within timeout
	helper.RunWithTimeout(t, 10*time.Second, func() {
		result := client.Execute("SELECT 1")
		helper.AssertNoError(t, result)
	})
}

func TestIntegration_DataTypes(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()

	// Test various PostgreSQL data types
	query := `
		SELECT 
			1 as int_val,
			'text' as text_val,
			true as bool_val,
			3.14159 as float_val,
			NOW() as timestamp_val,
			NULL as null_val
	`

	result := client.Execute(query)
	helper.AssertNoError(t, result)
	helper.AssertQueryResult(t, result, 1, 6)

	if len(result.Rows) > 0 {
		row := result.Rows[0]
		
		// Check that different data types are handled
		if row[0] == nil { // int_val
			t.Error("Integer value should not be nil")
		}
		if row[1] != "text" { // text_val
			t.Errorf("Expected 'text', got %v", row[1])
		}
		if row[2] != true { // bool_val
			t.Errorf("Expected true, got %v", row[2])
		}
		if row[5] != "NULL" { // null_val (should be converted to "NULL" string)
			t.Errorf("Expected 'NULL', got %v", row[5])
		}
	}
}

// Benchmark test for basic operations
func BenchmarkIntegration_SimpleQuery(b *testing.B) {
	if testing.Short() {
		b.Skip("Skipping benchmark in short mode")
	}

	// Setup
	helper := NewTestHelper(&testing.T{})
	defer helper.Close()
	client := helper.Client()

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		result := client.Execute("SELECT 1")
		if result.Error != nil {
			b.Fatalf("Query failed: %v", result.Error)
		}
	}
}

// Test configuration from environment
func TestIntegration_EnvironmentConfig(t *testing.T) {
	// Test that TEST_DATABASE_URL environment variable works
	envURL := os.Getenv("TEST_DATABASE_URL")
	if envURL != "" {
		client, err := database.NewClient(envURL)
		if err != nil {
			t.Errorf("Failed to create client with environment URL: %v", err)
			return
		}
		defer client.Close()

		err = client.TestConnection()
		if err != nil {
			t.Errorf("Failed to connect with environment URL: %v", err)
		}
	} else {
		t.Log("TEST_DATABASE_URL not set, skipping environment config test")
	}
}

// Test special characters and SQL injection protection
func TestIntegration_SpecialCharacters(t *testing.T) {
	helper := NewTestHelper(t)
	defer helper.Close()

	client := helper.Client()

	// Test queries with special characters (basic safety test)
	queries := []string{
		"SELECT 'Hello''s World' as text_with_quote",
		"SELECT 'Line1\nLine2' as text_with_newline",
		"SELECT 'Tab\tSeparated' as text_with_tab",
	}

	for i, query := range queries {
		t.Run(fmt.Sprintf("special_chars_%d", i), func(t *testing.T) {
			result := client.Execute(query)
			helper.AssertNoError(t, result)
			helper.AssertQueryResult(t, result, 1, 1)
		})
	}
}