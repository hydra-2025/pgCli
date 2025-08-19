package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/lib/pq" // PostgreSQL driver
)

// Client represents a database client
type Client struct {
	db     *sql.DB
	config string
}

// QueryResult holds query execution results
type QueryResult struct {
	Columns []string
	Rows    [][]interface{}
	Affected int64
	Duration time.Duration
	Error    error
}

// NewClient creates a new database client
func NewClient(connectionString string) (*Client, error) {
	db, err := sql.Open("postgres", connectionString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(5)
	db.SetMaxIdleConns(2)
	db.SetConnMaxLifetime(5 * time.Minute)

	client := &Client{
		db:     db,
		config: connectionString,
	}

	return client, nil
}

// TestConnection tests the database connection
func (c *Client) TestConnection() error {
	ctx, cancel := c.createContext()
	defer cancel()

	if err := c.db.PingContext(ctx); err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	// Test with a simple query
	var version string
	if err := c.db.QueryRowContext(ctx, "SELECT version()").Scan(&version); err != nil {
		return fmt.Errorf("version query failed: %w", err)
	}

	return nil
}

// Execute runs a SQL statement and returns results
func (c *Client) Execute(query string) *QueryResult {
	start := time.Now()
	result := &QueryResult{
		Duration: 0,
	}

	// Clean and validate query
	query = strings.TrimSpace(query)
	if query == "" {
		result.Error = fmt.Errorf("empty query")
		return result
	}

	ctx, cancel := c.createContext()
	defer cancel()

	// Determine if this is a SELECT query or a modification query
	queryType := strings.ToUpper(strings.Fields(query)[0])
	
	switch queryType {
	case "SELECT", "WITH", "SHOW", "DESCRIBE", "EXPLAIN":
		result = c.executeQuery(ctx, query)
	case "INSERT", "UPDATE", "DELETE", "CREATE", "DROP", "ALTER", "TRUNCATE":
		result = c.executeModification(ctx, query)
	default:
		// Try as query first, then as modification
		result = c.executeQuery(ctx, query)
		if result.Error != nil {
			result = c.executeModification(ctx, query)
		}
	}

	result.Duration = time.Since(start)
	return result
}

// executeQuery executes a SELECT-type query
func (c *Client) executeQuery(ctx interface{}, query string) *QueryResult {
	result := &QueryResult{}

	rows, err := c.db.QueryContext(ctx.(*timeoutContext).Context, query)
	if err != nil {
		result.Error = fmt.Errorf("query execution failed: %w", err)
		return result
	}
	defer rows.Close()

	// Get column names
	columns, err := rows.Columns()
	if err != nil {
		result.Error = fmt.Errorf("failed to get columns: %w", err)
		return result
	}
	result.Columns = columns

	// Get column types for proper value handling
	columnTypes, err := rows.ColumnTypes()
	if err != nil {
		result.Error = fmt.Errorf("failed to get column types: %w", err)
		return result
	}

	// Process rows
	for rows.Next() {
		// Create slice to hold values
		values := make([]interface{}, len(columns))
		scanArgs := make([]interface{}, len(columns))

		// Create proper scan targets based on column types
		for i := range columnTypes {
			scanArgs[i] = &values[i]
		}

		if err := rows.Scan(scanArgs...); err != nil {
			result.Error = fmt.Errorf("failed to scan row: %w", err)
			return result
		}

		// Convert values to proper types for display
		row := make([]interface{}, len(columns))
		for i, val := range values {
			row[i] = convertValue(val)
		}

		result.Rows = append(result.Rows, row)
	}

	if err := rows.Err(); err != nil {
		result.Error = fmt.Errorf("row iteration error: %w", err)
		return result
	}

	return result
}

// executeModification executes INSERT/UPDATE/DELETE type queries
func (c *Client) executeModification(ctx interface{}, query string) *QueryResult {
	result := &QueryResult{}

	sqlResult, err := c.db.ExecContext(ctx.(*timeoutContext).Context, query)
	if err != nil {
		result.Error = fmt.Errorf("statement execution failed: %w", err)
		return result
	}

	// Get affected rows count
	if affected, err := sqlResult.RowsAffected(); err == nil {
		result.Affected = affected
	}

	return result
}

// convertValue converts database values to display-friendly format
func convertValue(val interface{}) interface{} {
	if val == nil {
		return "NULL"
	}

	switch v := val.(type) {
	case []byte:
		return string(v)
	case time.Time:
		return v.Format("2006-01-02 15:04:05")
	default:
		return v
	}
}

// Close closes the database connection
func (c *Client) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}

// GetConnectionInfo returns connection information
func (c *Client) GetConnectionInfo() string {
	return c.config
}

// Helper types and functions for context handling
type timeoutContext struct {
	context.Context
}

func (c *Client) createContext() (*timeoutContext, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	return &timeoutContext{Context: ctx}, cancel
}