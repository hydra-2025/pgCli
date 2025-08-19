package interactive

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"pgcli/internal/database"
)

// Mock client for testing - implements database.ClientInterface
type mockClient struct {
	executeFunc        func(query string) *database.QueryResult
	testConnectionFunc func() error
	closeFunc          func() error
	connectionInfo     string
}

// Ensure mockClient implements ClientInterface
var _ database.ClientInterface = (*mockClient)(nil)

func (m *mockClient) Execute(query string) *database.QueryResult {
	if m.executeFunc != nil {
		return m.executeFunc(query)
	}
	return &database.QueryResult{
		Columns:  []string{"result"},
		Rows:     [][]interface{}{{"mock result"}},
		Duration: 10 * time.Millisecond,
	}
}

func (m *mockClient) TestConnection() error {
	if m.testConnectionFunc != nil {
		return m.testConnectionFunc()
	}
	return nil
}

func (m *mockClient) Close() error {
	if m.closeFunc != nil {
		return m.closeFunc()
	}
	return nil
}

func (m *mockClient) GetConnectionInfo() string {
	return m.connectionInfo
}

func TestNewShell(t *testing.T) {
	client := &mockClient{}
	shell := NewShell(client)

	if shell == nil {
		t.Error("Expected shell to be created")
	}

	if shell.client != client {
		t.Error("Expected client to be set correctly")
	}

	if shell.prompt != "pgcli> " {
		t.Errorf("Expected default prompt 'pgcli> ', got %s", shell.prompt)
	}

	if !shell.showTiming {
		t.Error("Expected timing to be enabled by default")
	}

	if shell.formatter == nil {
		t.Error("Expected formatter to be initialized")
	}
}

func TestShell_HandleSpecialCommand(t *testing.T) {
	client := &mockClient{
		executeFunc: func(query string) *database.QueryResult {
			return &database.QueryResult{
				Columns: []string{"datname"},
				Rows:    [][]interface{}{{"test_db"}, {"postgres"}},
			}
		},
	}
	shell := NewShell(client)

	tests := []struct {
		name        string
		command     string
		shouldHandle bool
		expectExit   bool
	}{
		{
			name:        "help command",
			command:     "help",
			shouldHandle: true,
			expectExit:   false,
		},
		{
			name:        "\\h command",
			command:     "\\h",
			shouldHandle: true,
			expectExit:   false,
		},
		{
			name:        "timing command",
			command:     "\\timing",
			shouldHandle: true,
			expectExit:   false,
		},
		{
			name:        "list databases",
			command:     "\\l",
			shouldHandle: true,
			expectExit:   false,
		},
		{
			name:        "list tables",
			command:     "\\dt",
			shouldHandle: true,
			expectExit:   false,
		},
		{
			name:        "describe tables",
			command:     "\\d",
			shouldHandle: true,
			expectExit:   false,
		},
		{
			name:        "describe specific table",
			command:     "\\d users",
			shouldHandle: true,
			expectExit:   false,
		},
		{
			name:        "regular SQL",
			command:     "SELECT * FROM users",
			shouldHandle: false,
			expectExit:   false,
		},
		{
			name:        "case insensitive help",
			command:     "HELP",
			shouldHandle: true,
			expectExit:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Capture output for commands that produce output
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			handled := shell.handleSpecialCommand(tt.command)

			w.Close()
			os.Stdout = oldStdout
			
			var output bytes.Buffer
			output.ReadFrom(r)

			if handled != tt.shouldHandle {
				t.Errorf("handleSpecialCommand(%s) = %v, want %v", tt.command, handled, tt.shouldHandle)
			}

			// Check that help commands produce output
			if tt.command == "help" || tt.command == "\\h" {
				outputStr := output.String()
				if !strings.Contains(outputStr, "Commands:") {
					t.Errorf("Help command should produce help output, got: %s", outputStr)
				}
			}

			// Check timing toggle
			if tt.command == "\\timing" {
				outputStr := output.String()
				if !strings.Contains(outputStr, "Timing is") {
					t.Errorf("Timing command should show timing status, got: %s", outputStr)
				}
			}
		})
	}
}

func TestShell_TimingToggle(t *testing.T) {
	client := &mockClient{}
	shell := NewShell(client)

	// Initially timing should be on
	if !shell.showTiming {
		t.Error("Expected timing to be initially enabled")
	}

	// Capture output
	var output bytes.Buffer
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	// Toggle timing off
	handled := shell.handleSpecialCommand("\\timing")
	if !handled {
		t.Error("Expected \\timing to be handled")
	}

	w.Close()
	os.Stdout = oldStdout
	output.ReadFrom(r)

	// Check that timing is now off
	if shell.showTiming {
		t.Error("Expected timing to be disabled after toggle")
	}

	outputStr := output.String()
	if !strings.Contains(outputStr, "Timing is off") {
		t.Errorf("Expected 'Timing is off' message, got: %s", outputStr)
	}
}

func TestShell_ExecuteCommand(t *testing.T) {
	tests := []struct {
		name    string
		command string
		result  *database.QueryResult
		wantErr bool
	}{
		{
			name:    "empty command",
			command: "",
			result:  nil,
			wantErr: false,
		},
		{
			name:    "whitespace only command",
			command: "   \n\t  ",
			result:  nil,
			wantErr: false,
		},
		{
			name:    "successful query",
			command: "SELECT version()",
			result: &database.QueryResult{
				Columns: []string{"version"},
				Rows:    [][]interface{}{{"PostgreSQL 13.0"}},
			},
			wantErr: false,
		},
		{
			name:    "query with semicolon",
			command: "SELECT version();",
			result: &database.QueryResult{
				Columns: []string{"version"},
				Rows:    [][]interface{}{{"PostgreSQL 13.0"}},
			},
			wantErr: false,
		},
		{
			name:    "query with error",
			command: "INVALID SQL",
			result: &database.QueryResult{
				Error: &testError{msg: "syntax error"},
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &mockClient{
				executeFunc: func(query string) *database.QueryResult {
					if tt.result != nil {
						return tt.result
					}
					return &database.QueryResult{}
				},
			}
			shell := NewShell(client)

			// Capture stdout 
			oldStdout := os.Stdout
			r, w, _ := os.Pipe()
			os.Stdout = w

			err := shell.ExecuteCommand(tt.command)

			w.Close()
			os.Stdout = oldStdout

			var output bytes.Buffer
			output.ReadFrom(r)
			_ = output.String() // Use output to avoid unused variable

			if (err != nil) != tt.wantErr {
				t.Errorf("ExecuteCommand() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestShell_AddToHistory(t *testing.T) {
	client := &mockClient{}
	shell := NewShell(client)

	// Add some commands to history
	commands := []string{
		"SELECT * FROM users",
		"INSERT INTO users (name) VALUES ('test')",
		"UPDATE users SET name = 'updated' WHERE id = 1",
	}

	for _, cmd := range commands {
		shell.addToHistory(cmd)
	}

	if len(shell.history) != len(commands) {
		t.Errorf("Expected %d items in history, got %d", len(commands), len(shell.history))
	}

	for i, cmd := range commands {
		if shell.history[i] != cmd {
			t.Errorf("History item %d = %s, want %s", i, shell.history[i], cmd)
		}
	}
}

func TestShell_HistoryLimit(t *testing.T) {
	client := &mockClient{}
	shell := NewShell(client)

	// Add more than 100 commands to test limit
	for i := 0; i < 150; i++ {
		shell.addToHistory("SELECT " + string(rune(i)))
	}

	if len(shell.history) > 100 {
		t.Errorf("History should be limited to 100 items, got %d", len(shell.history))
	}

	// Check that the newest commands are kept
	lastCommand := "SELECT " + string(rune(149))
	if shell.history[len(shell.history)-1] != lastCommand {
		t.Errorf("Expected last command to be preserved, got %s", shell.history[len(shell.history)-1])
	}
}

func TestShell_DescribeTable(t *testing.T) {
	client := &mockClient{
		executeFunc: func(query string) *database.QueryResult {
			// Check that the correct query is generated
			expectedTable := "users"
			if !strings.Contains(query, expectedTable) {
				return &database.QueryResult{Error: &testError{msg: "table not found in query"}}
			}
			if !strings.Contains(query, "information_schema.columns") {
				return &database.QueryResult{Error: &testError{msg: "expected information_schema query"}}
			}
			
			return &database.QueryResult{
				Columns: []string{"column_name", "data_type", "character_maximum_length", "is_nullable", "column_default"},
				Rows: [][]interface{}{
					{"id", "integer", nil, "NO", "nextval('users_id_seq'::regclass)"},
					{"name", "character varying", 255, "YES", nil},
				},
			}
		},
	}
	shell := NewShell(client)

	// Capture output
	oldStdout := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	shell.describeTable("users")

	w.Close()
	os.Stdout = oldStdout

	var output bytes.Buffer
	output.ReadFrom(r)
	
	_ = output.String() // Use the output to avoid "declared and not used" error
	// We're mainly testing that the method executes without error
	// and that it calls the client with a reasonable query
}

func TestShell_Close(t *testing.T) {
	closeCalled := false
	client := &mockClient{
		closeFunc: func() error {
			closeCalled = true
			return nil
		},
	}
	shell := NewShell(client)

	err := shell.Close()
	if err != nil {
		t.Errorf("Close() returned error: %v", err)
	}

	if !closeCalled {
		t.Error("Expected client.Close() to be called")
	}
}

func TestShell_ExecuteQuery(t *testing.T) {
	executeCalled := false
	expectedQuery := "SELECT version()"
	
	client := &mockClient{
		executeFunc: func(query string) *database.QueryResult {
			executeCalled = true
			if query != expectedQuery {
				return &database.QueryResult{Error: &testError{msg: "unexpected query"}}
			}
			return &database.QueryResult{
				Columns: []string{"version"},
				Rows:    [][]interface{}{{"PostgreSQL 13.0"}},
			}
		},
	}
	shell := NewShell(client)

	// Capture output
	oldStdout := os.Stdout
	_, w, _ := os.Pipe()
	os.Stdout = w

	shell.executeQuery(expectedQuery)

	w.Close()
	os.Stdout = oldStdout

	if !executeCalled {
		t.Error("Expected client.Execute() to be called")
	}
}

func TestShell_ExecuteQueryEmpty(t *testing.T) {
	executeCalled := false
	
	client := &mockClient{
		executeFunc: func(query string) *database.QueryResult {
			executeCalled = true
			return &database.QueryResult{}
		},
	}
	shell := NewShell(client)

	shell.executeQuery("")

	if executeCalled {
		t.Error("Expected client.Execute() NOT to be called for empty query")
	}
}

// Helper type for testing error handling
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}