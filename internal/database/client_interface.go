package database

// ClientInterface defines the interface for database operations
// This allows for easy mocking in tests
type ClientInterface interface {
	Execute(query string) *QueryResult
	TestConnection() error
	Close() error
	GetConnectionInfo() string
}

// Ensure Client implements ClientInterface
var _ ClientInterface = (*Client)(nil)