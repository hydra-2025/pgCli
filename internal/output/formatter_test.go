package output

import (
	"bytes"
	"os"
	"strings"
	"testing"
	"time"

	"pgcli/internal/database"
)

// Helper function to capture stdout
func captureOutput(f func()) string {
	old := os.Stdout
	r, w, _ := os.Pipe()
	os.Stdout = w

	f()

	w.Close()
	os.Stdout = old

	buf := new(bytes.Buffer)
	buf.ReadFrom(r)
	return buf.String()
}

func TestNewFormatter(t *testing.T) {
	formatter := NewFormatter()
	
	if formatter == nil {
		t.Error("Expected formatter to be created")
	}
	
	if formatter.maxWidth != 120 {
		t.Errorf("Expected default maxWidth 120, got %d", formatter.maxWidth)
	}
}

func TestFormatter_FormatValue(t *testing.T) {
	formatter := NewFormatter()
	
	tests := []struct {
		name     string
		input    interface{}
		expected string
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
			expected: "42",
		},
		{
			name:     "float64 value",
			input:    3.14159,
			expected: "3.14159",
		},
		{
			name:     "float32 value",
			input:    float32(2.718),
			expected: "2.718",
		},
		{
			name:     "boolean true",
			input:    true,
			expected: "true",
		},
		{
			name:     "boolean false",
			input:    false,
			expected: "false",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.formatValue(tt.input)
			if result != tt.expected {
				t.Errorf("formatValue(%v) = %v, want %v", tt.input, result, tt.expected)
			}
		})
	}
}

func TestFormatter_TruncateString(t *testing.T) {
	formatter := NewFormatter()
	
	tests := []struct {
		name     string
		input    string
		width    int
		expected string
	}{
		{
			name:     "string fits",
			input:    "hello",
			width:    10,
			expected: "hello",
		},
		{
			name:     "string exactly fits",
			input:    "hello",
			width:    5,
			expected: "hello",
		},
		{
			name:     "string needs truncation",
			input:    "hello world",
			width:    8,
			expected: "hello...",
		},
		{
			name:     "very narrow width",
			input:    "hello",
			width:    3,
			expected: "hel",
		},
		{
			name:     "width too small for ellipsis",
			input:    "hello",
			width:    2,
			expected: "he",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := formatter.truncateString(tt.input, tt.width)
			if result != tt.expected {
				t.Errorf("truncateString(%v, %d) = %v, want %v", tt.input, tt.width, result, tt.expected)
			}
		})
	}
}

func TestFormatter_CalculateColumnWidths(t *testing.T) {
	formatter := NewFormatter()
	
	columns := []string{"id", "name", "email"}
	rows := [][]interface{}{
		{1, "John", "john@example.com"},
		{2, "Jane Smith", "jane.smith@example.com"},
		{100, "A", "a@b.co"},
	}
	
	widths := formatter.calculateColumnWidths(columns, rows)
	
	if len(widths) != len(columns) {
		t.Errorf("Expected %d column widths, got %d", len(columns), len(widths))
	}
	
	// Check minimum widths
	for i, width := range widths {
		if width < 3 {
			t.Errorf("Column %d width should be at least 3, got %d", i, width)
		}
		if width > 50 {
			t.Errorf("Column %d width should not exceed 50, got %d", i, width)
		}
	}
}

func TestFormatter_PrintResult_EmptyQuery(t *testing.T) {
	formatter := NewFormatter()
	result := &database.QueryResult{
		Columns:  []string{},
		Rows:     [][]interface{}{},
		Affected: 0,
		Duration: 100 * time.Millisecond,
		Error:    nil,
	}
	
	output := captureOutput(func() {
		formatter.PrintResult(result)
	})
	
	if !strings.Contains(output, "Query completed successfully (0 rows affected)") {
		t.Errorf("Expected modification result message, got: %s", output)
	}
}

func TestFormatter_PrintResult_WithError(t *testing.T) {
	formatter := NewFormatter()
	result := &database.QueryResult{
		Error: &testError{msg: "test error message"},
	}
	
	// Capture stderr for error output
	oldStderr := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w
	
	formatter.PrintResult(result)
	
	w.Close()
	os.Stderr = oldStderr
	
	buf := new(bytes.Buffer)
	buf.ReadFrom(r)
	output := buf.String()
	
	if !strings.Contains(output, "Error: test error message") {
		t.Errorf("Expected error message, got: %s", output)
	}
}

func TestFormatter_PrintResult_SelectQuery(t *testing.T) {
	formatter := NewFormatter()
	result := &database.QueryResult{
		Columns:  []string{"id", "name"},
		Rows:     [][]interface{}{{1, "John"}, {2, "Jane"}},
		Affected: 0,
		Duration: 50 * time.Millisecond,
		Error:    nil,
	}
	
	output := captureOutput(func() {
		formatter.PrintResult(result)
	})
	
	if !strings.Contains(output, "id") || !strings.Contains(output, "name") {
		t.Errorf("Expected column headers in output, got: %s", output)
	}
	
	if !strings.Contains(output, "John") || !strings.Contains(output, "Jane") {
		t.Errorf("Expected row data in output, got: %s", output)
	}
	
	if !strings.Contains(output, "(2 rows)") {
		t.Errorf("Expected row count in output, got: %s", output)
	}
	
	if !strings.Contains(output, "Time:") {
		t.Errorf("Expected timing information in output, got: %s", output)
	}
}

func TestFormatter_PrintResult_NoRows(t *testing.T) {
	formatter := NewFormatter()
	result := &database.QueryResult{
		Columns:  []string{"id", "name"},
		Rows:     [][]interface{}{},
		Affected: 0,
		Duration: 50 * time.Millisecond,
		Error:    nil,
	}
	
	output := captureOutput(func() {
		formatter.PrintResult(result)
	})
	
	if !strings.Contains(output, "(0 rows)") {
		t.Errorf("Expected zero rows message, got: %s", output)
	}
}

func TestFormatter_PrintResult_ModificationQuery(t *testing.T) {
	formatter := NewFormatter()
	result := &database.QueryResult{
		Columns:  []string{},
		Rows:     [][]interface{}{},
		Affected: 3,
		Duration: 25 * time.Millisecond,
		Error:    nil,
	}
	
	output := captureOutput(func() {
		formatter.PrintResult(result)
	})
	
	if !strings.Contains(output, "Query completed successfully (3 rows affected)") {
		t.Errorf("Expected affected rows message, got: %s", output)
	}
}

func TestFormatter_PrintWelcome(t *testing.T) {
	formatter := NewFormatter()
	
	output := captureOutput(func() {
		formatter.PrintWelcome()
	})
	
	if !strings.Contains(output, "PostgreSQL CLI Client") {
		t.Errorf("Expected welcome message, got: %s", output)
	}
	
	if !strings.Contains(output, "help") {
		t.Errorf("Expected help instructions in welcome message, got: %s", output)
	}
}

func TestFormatter_PrintHelp(t *testing.T) {
	formatter := NewFormatter()
	
	output := captureOutput(func() {
		formatter.PrintHelp()
	})
	
	expectedCommands := []string{"help", "quit", "\\d", "\\l", "\\dt", "\\timing"}
	
	for _, cmd := range expectedCommands {
		if !strings.Contains(output, cmd) {
			t.Errorf("Expected command '%s' in help output, got: %s", cmd, output)
		}
	}
}

func TestFormatter_PrintConnectionInfo(t *testing.T) {
	formatter := NewFormatter()
	connStr := "postgresql://user@localhost:5432/mydb"
	
	output := captureOutput(func() {
		formatter.PrintConnectionInfo(connStr)
	})
	
	if !strings.Contains(output, "Connected to:") {
		t.Errorf("Expected connection info header, got: %s", output)
	}
	
	if !strings.Contains(output, connStr) {
		t.Errorf("Expected connection string in output, got: %s", output)
	}
}

func TestFormatter_PrintTiming(t *testing.T) {
	formatter := NewFormatter()
	
	tests := []struct {
		name     string
		duration time.Duration
		expect   string
	}{
		{
			name:     "positive duration",
			duration: 150 * time.Millisecond,
			expect:   "Time: 150ms",
		},
		{
			name:     "zero duration",
			duration: 0,
			expect:   "",
		},
		{
			name:     "negative duration",
			duration: -1 * time.Millisecond,
			expect:   "",
		},
	}
	
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output := captureOutput(func() {
				formatter.printTiming(tt.duration)
			})
			
			if tt.expect == "" {
				if strings.TrimSpace(output) != "" {
					t.Errorf("Expected no output for %v, got: %s", tt.duration, output)
				}
			} else {
				if !strings.Contains(output, tt.expect) {
					t.Errorf("Expected '%s' in timing output, got: %s", tt.expect, output)
				}
			}
		})
	}
}

// Helper type for testing error handling
type testError struct {
	msg string
}

func (e *testError) Error() string {
	return e.msg
}

func TestFormatter_LongColumnWidths(t *testing.T) {
	formatter := NewFormatter()
	
	// Test with very long column content
	columns := []string{"short", "very_very_very_very_very_very_long_column_name"}
	rows := [][]interface{}{
		{"a", "This is an extremely long piece of text that should be truncated because it exceeds the maximum column width limit"},
	}
	
	widths := formatter.calculateColumnWidths(columns, rows)
	
	// Check that no column exceeds the maximum width
	for i, width := range widths {
		if width > 50 {
			t.Errorf("Column %d width %d exceeds maximum of 50", i, width)
		}
	}
}