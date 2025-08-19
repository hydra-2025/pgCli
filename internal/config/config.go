package config

import (
	"flag"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Config holds database connection configuration
type Config struct {
	Host     string
	Port     int
	User     string
	Password string
	Database string
	SSLMode  string
	DSN      string
	Command  string
	Interactive bool
}

// ParseFlags parses command line flags and returns configuration
func ParseFlags() (*Config, error) {
	config := &Config{
		Port:    5432,
		SSLMode: "prefer",
	}

	// Define command line flags
	flag.StringVar(&config.DSN, "dsn", "", "PostgreSQL connection string (postgres://user:pass@host:port/db)")
	flag.StringVar(&config.Host, "host", "localhost", "Database host")
	flag.IntVar(&config.Port, "port", 5432, "Database port")
	flag.StringVar(&config.User, "user", os.Getenv("USER"), "Database user")
	flag.StringVar(&config.Password, "password", "", "Database password")
	flag.StringVar(&config.Database, "database", "", "Database name")
	flag.StringVar(&config.SSLMode, "sslmode", "prefer", "SSL mode (disable, require, prefer)")
	flag.StringVar(&config.Command, "c", "", "Execute command and exit")

	// Custom usage message
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "PostgreSQL CLI Client\n\n")
		fmt.Fprintf(os.Stderr, "Usage: %s [options]\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nExamples:\n")
		fmt.Fprintf(os.Stderr, "  %s -dsn \"postgres://user:pass@host:5432/mydb\"\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -host localhost -port 5432 -user postgres -database mydb\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -dsn \"postgres://user:pass@host:5432/mydb\" -c \"SELECT version()\"\n", os.Args[0])
	}

	flag.Parse()

	// Parse DSN if provided
	if config.DSN != "" {
		if err := config.parseDSN(); err != nil {
			return nil, fmt.Errorf("failed to parse DSN: %w", err)
		}
	}

	// Set interactive mode
	config.Interactive = config.Command == ""

	// Validate configuration
	if err := config.validate(); err != nil {
		return nil, err
	}

	return config, nil
}

// parseDSN parses PostgreSQL connection string
func (c *Config) parseDSN() error {
	u, err := url.Parse(c.DSN)
	if err != nil {
		return fmt.Errorf("invalid DSN format: %w", err)
	}

	if u.Scheme != "postgres" && u.Scheme != "postgresql" {
		return fmt.Errorf("invalid scheme: %s (expected postgres or postgresql)", u.Scheme)
	}

	c.Host = u.Hostname()
	if u.Port() != "" {
		if c.Port, err = strconv.Atoi(u.Port()); err != nil {
			return fmt.Errorf("invalid port: %s", u.Port())
		}
	}

	if u.User != nil {
		c.User = u.User.Username()
		if password, ok := u.User.Password(); ok {
			c.Password = password
		}
	}

	c.Database = strings.TrimPrefix(u.Path, "/")

	// Parse query parameters for SSL mode
	query := u.Query()
	if sslmode := query.Get("sslmode"); sslmode != "" {
		c.SSLMode = sslmode
	}

	return nil
}

// validate checks if configuration is complete
func (c *Config) validate() error {
	if c.Host == "" {
		return fmt.Errorf("database host is required")
	}
	if c.User == "" {
		return fmt.Errorf("database user is required")
	}
	if c.Database == "" {
		return fmt.Errorf("database name is required")
	}
	if c.Port <= 0 || c.Port > 65535 {
		return fmt.Errorf("invalid port number: %d", c.Port)
	}

	validSSLModes := map[string]bool{
		"disable": true,
		"require": true,
		"prefer":  true,
	}
	if !validSSLModes[c.SSLMode] {
		return fmt.Errorf("invalid SSL mode: %s (allowed: disable, require, prefer)", c.SSLMode)
	}

	return nil
}

// ConnectionString builds a connection string for database/sql
func (c *Config) ConnectionString() string {
	params := make([]string, 0)

	params = append(params, fmt.Sprintf("host=%s", c.Host))
	params = append(params, fmt.Sprintf("port=%d", c.Port))
	params = append(params, fmt.Sprintf("user=%s", c.User))
	params = append(params, fmt.Sprintf("dbname=%s", c.Database))
	params = append(params, fmt.Sprintf("sslmode=%s", c.SSLMode))

	if c.Password != "" {
		params = append(params, fmt.Sprintf("password=%s", c.Password))
	}

	return strings.Join(params, " ")
}

// String returns a human-readable representation of the config
func (c *Config) String() string {
	return fmt.Sprintf("postgresql://%s@%s:%d/%s?sslmode=%s", 
		c.User, c.Host, c.Port, c.Database, c.SSLMode)
}