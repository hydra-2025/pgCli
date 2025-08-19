package output

import (
	"fmt"
	"os"
	"strings"
	"time"

	"pgcli/internal/database"
)

// Formatter handles output formatting
type Formatter struct {
	maxWidth int
}

// NewFormatter creates a new output formatter
func NewFormatter() *Formatter {
	return &Formatter{
		maxWidth: 120, // Default max width
	}
}

// PrintResult formats and prints query results
func (f *Formatter) PrintResult(result *database.QueryResult) {
	if result.Error != nil {
		f.printError(result.Error)
		return
	}

	// Print query results based on type
	if len(result.Columns) > 0 {
		f.printQueryResult(result)
	} else {
		f.printModificationResult(result)
	}

	// Print execution time
	f.printTiming(result.Duration)
}

// printQueryResult prints SELECT query results as a table
func (f *Formatter) printQueryResult(result *database.QueryResult) {
	if len(result.Rows) == 0 {
		fmt.Println("(0 rows)")
		return
	}

	// Calculate column widths
	colWidths := f.calculateColumnWidths(result.Columns, result.Rows)

	// Print header
	f.printTableHeader(result.Columns, colWidths)
	f.printSeparator(colWidths)

	// Print data rows
	for _, row := range result.Rows {
		f.printTableRow(row, colWidths)
	}

	// Print footer
	f.printSeparator(colWidths)
	fmt.Printf("(%d rows)\n", len(result.Rows))
}

// printModificationResult prints results for INSERT/UPDATE/DELETE queries
func (f *Formatter) printModificationResult(result *database.QueryResult) {
	if result.Affected == 0 {
		fmt.Println("Query completed successfully (0 rows affected)")
	} else if result.Affected == 1 {
		fmt.Println("Query completed successfully (1 row affected)")
	} else {
		fmt.Printf("Query completed successfully (%d rows affected)\n", result.Affected)
	}
}

// calculateColumnWidths determines optimal column widths
func (f *Formatter) calculateColumnWidths(columns []string, rows [][]interface{}) []int {
	widths := make([]int, len(columns))

	// Start with header lengths
	for i, col := range columns {
		widths[i] = len(col)
	}

	// Check data rows
	for _, row := range rows {
		for i, val := range row {
			if i < len(widths) {
				valStr := f.formatValue(val)
				if len(valStr) > widths[i] {
					widths[i] = len(valStr)
				}
			}
		}
	}

	// Apply maximum width constraints
	totalWidth := 0
	for i := range widths {
		if widths[i] > 50 { // Max column width
			widths[i] = 50
		}
		if widths[i] < 3 { // Min column width
			widths[i] = 3
		}
		totalWidth += widths[i] + 3 // +3 for borders and spaces
	}

	// If total width exceeds limit, proportionally reduce
	if totalWidth > f.maxWidth {
		ratio := float64(f.maxWidth-len(widths)*3) / float64(totalWidth-len(widths)*3)
		for i := range widths {
			widths[i] = int(float64(widths[i]) * ratio)
			if widths[i] < 3 {
				widths[i] = 3
			}
		}
	}

	return widths
}

// printTableHeader prints the table header
func (f *Formatter) printTableHeader(columns []string, widths []int) {
	fmt.Print("┌")
	for i, width := range widths {
		fmt.Print(strings.Repeat("─", width+2))
		if i < len(widths)-1 {
			fmt.Print("┬")
		}
	}
	fmt.Println("┐")

	fmt.Print("│")
	for i, col := range columns {
		fmt.Printf(" %-*s │", widths[i], f.truncateString(col, widths[i]))
	}
	fmt.Println()
}

// printSeparator prints a table row separator
func (f *Formatter) printSeparator(widths []int) {
	fmt.Print("├")
	for i, width := range widths {
		fmt.Print(strings.Repeat("─", width+2))
		if i < len(widths)-1 {
			fmt.Print("┼")
		}
	}
	fmt.Println("┤")
}

// printTableRow prints a data row
func (f *Formatter) printTableRow(row []interface{}, widths []int) {
	fmt.Print("│")
	for i, val := range row {
		if i < len(widths) {
			valStr := f.formatValue(val)
			fmt.Printf(" %-*s │", widths[i], f.truncateString(valStr, widths[i]))
		}
	}
	fmt.Println()
}

// formatValue converts a value to its string representation
func (f *Formatter) formatValue(val interface{}) string {
	if val == nil {
		return "NULL"
	}

	switch v := val.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	case time.Time:
		return v.Format("2006-01-02 15:04:05")
	case float64:
		return fmt.Sprintf("%.6g", v)
	case float32:
		return fmt.Sprintf("%.6g", v)
	default:
		return fmt.Sprintf("%v", v)
	}
}

// truncateString truncates a string to fit within the specified width
func (f *Formatter) truncateString(s string, width int) string {
	if len(s) <= width {
		return s
	}
	if width <= 3 {
		return s[:width]
	}
	return s[:width-3] + "..."
}

// printTiming prints query execution time
func (f *Formatter) printTiming(duration time.Duration) {
	if duration > 0 {
		fmt.Printf("\nTime: %v\n", duration.Round(time.Millisecond))
	}
}

// printError prints error messages with formatting
func (f *Formatter) printError(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
}

// PrintWelcome prints welcome message
func (f *Formatter) PrintWelcome() {
	fmt.Println("PostgreSQL CLI Client")
	fmt.Println("Type 'help' for help, '\\q' to quit")
	fmt.Println()
}

// PrintHelp prints help information
func (f *Formatter) PrintHelp() {
	fmt.Println("Commands:")
	fmt.Println("  help, \\h           Show this help")
	fmt.Println("  quit, exit, \\q     Exit the program")
	fmt.Println("  \\d [table]         Describe table(s)")
	fmt.Println("  \\l                 List databases")
	fmt.Println("  \\dt                List tables")
	fmt.Println("  \\timing            Toggle timing display")
	fmt.Println()
	fmt.Println("Enter SQL commands and press Enter to execute.")
	fmt.Println("Use semicolon (;) to end multi-line statements.")
	fmt.Println()
}

// PrintConnectionInfo prints connection information
func (f *Formatter) PrintConnectionInfo(connStr string) {
	fmt.Printf("Connected to: %s\n", connStr)
	fmt.Println()
}