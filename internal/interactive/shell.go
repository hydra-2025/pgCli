package interactive

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"pgcli/internal/database"
	"pgcli/internal/output"
)

// Shell represents the interactive shell
type Shell struct {
	client    database.ClientInterface
	formatter *output.Formatter
	scanner   *bufio.Scanner
	showTiming bool
	prompt     string
	history    []string
}

// NewShell creates a new interactive shell
func NewShell(client database.ClientInterface) *Shell {
	return &Shell{
		client:     client,
		formatter:  output.NewFormatter(),
		scanner:    bufio.NewScanner(os.Stdin),
		showTiming: true,
		prompt:     "pgcli> ",
		history:    make([]string, 0),
	}
}

// Run starts the interactive shell
func (s *Shell) Run() error {
	s.formatter.PrintWelcome()
	s.formatter.PrintConnectionInfo(s.client.GetConnectionInfo())

	fmt.Print(s.prompt)
	
	var multiLineInput strings.Builder
	inMultiLine := false

	for s.scanner.Scan() {
		line := strings.TrimSpace(s.scanner.Text())

		// Handle empty lines
		if line == "" {
			if !inMultiLine {
				fmt.Print(s.prompt)
				continue
			}
		}

		// Handle special commands (only when not in multi-line mode)
		if !inMultiLine {
			if s.handleSpecialCommand(line) {
				fmt.Print(s.prompt)
				continue
			}
		}

		// Handle multi-line input
		if inMultiLine {
			multiLineInput.WriteString(" ")
			multiLineInput.WriteString(line)
		} else {
			multiLineInput.WriteString(line)
		}

		// Check if statement is complete (ends with semicolon)
		fullInput := strings.TrimSpace(multiLineInput.String())
		if strings.HasSuffix(fullInput, ";") {
			// Remove trailing semicolon and execute
			query := strings.TrimSuffix(fullInput, ";")
			query = strings.TrimSpace(query)
			
			if query != "" {
				s.executeQuery(query)
				s.addToHistory(fullInput)
			}
			
			// Reset for next input
			multiLineInput.Reset()
			inMultiLine = false
			fmt.Print(s.prompt)
		} else {
			// Continue multi-line input
			if !inMultiLine {
				inMultiLine = true
			}
			fmt.Print("    -> ")
		}
	}

	if err := s.scanner.Err(); err != nil {
		return fmt.Errorf("input error: %w", err)
	}

	fmt.Println("\nGoodbye!")
	return nil
}

// handleSpecialCommand processes shell special commands
func (s *Shell) handleSpecialCommand(line string) bool {
	switch strings.ToLower(line) {
	case "\\q", "quit", "exit":
		fmt.Println("Goodbye!")
		os.Exit(0)
		return true

	case "\\h", "help":
		s.formatter.PrintHelp()
		return true

	case "\\timing":
		s.showTiming = !s.showTiming
		if s.showTiming {
			fmt.Println("Timing is on.")
		} else {
			fmt.Println("Timing is off.")
		}
		return true

	case "\\l":
		s.executeQuery("SELECT datname FROM pg_database WHERE datistemplate = false")
		return true

	case "\\dt":
		s.executeQuery(`SELECT schemaname, tablename, tableowner 
						FROM pg_tables 
						WHERE schemaname NOT IN ('information_schema', 'pg_catalog')`)
		return true

	case "\\d":
		s.executeQuery(`SELECT schemaname, tablename, tableowner 
						FROM pg_tables 
						WHERE schemaname NOT IN ('information_schema', 'pg_catalog')
						UNION ALL
						SELECT schemaname, viewname as tablename, viewowner as tableowner
						FROM pg_views 
						WHERE schemaname NOT IN ('information_schema', 'pg_catalog')
						ORDER BY schemaname, tablename`)
		return true

	default:
		// Handle \d [table] command
		if strings.HasPrefix(strings.ToLower(line), "\\d ") {
			tableName := strings.TrimSpace(line[3:])
			s.describeTable(tableName)
			return true
		}
	}

	return false
}

// executeQuery executes a SQL query and displays results
func (s *Shell) executeQuery(query string) {
	if query == "" {
		return
	}

	fmt.Println() // Add blank line before results

	result := s.client.Execute(query)

	// Override timing display if disabled
	if !s.showTiming {
		result.Duration = 0
	}

	s.formatter.PrintResult(result)
	fmt.Println() // Add blank line after results
}

// describeTable describes a specific table structure
func (s *Shell) describeTable(tableName string) {
	query := fmt.Sprintf(`
		SELECT 
			column_name,
			data_type,
			character_maximum_length,
			is_nullable,
			column_default
		FROM information_schema.columns 
		WHERE table_name = '%s'
		ORDER BY ordinal_position`, tableName)

	s.executeQuery(query)
}

// addToHistory adds a command to history (simple implementation)
func (s *Shell) addToHistory(command string) {
	s.history = append(s.history, command)
	
	// Keep only last 100 commands
	if len(s.history) > 100 {
		s.history = s.history[1:]
	}
}

// ExecuteCommand executes a single command (for non-interactive mode)
func (s *Shell) ExecuteCommand(command string) error {
	command = strings.TrimSpace(command)
	if command == "" {
		return nil
	}

	// Remove trailing semicolon if present
	if strings.HasSuffix(command, ";") {
		command = strings.TrimSuffix(command, ";")
		command = strings.TrimSpace(command)
	}

	result := s.client.Execute(command)
	s.formatter.PrintResult(result)
	
	if result.Error != nil {
		return result.Error
	}
	
	return nil
}

// Close cleans up the shell resources
func (s *Shell) Close() error {
	return s.client.Close()
}