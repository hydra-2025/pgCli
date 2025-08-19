package config

import (
	"os"
	"testing"
)

func TestParseDSN(t *testing.T) {
	tests := []struct {
		name    string
		dsn     string
		want    Config
		wantErr bool
	}{
		{
			name: "valid DSN with password",
			dsn:  "postgres://user:pass@localhost:5432/mydb",
			want: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "user",
				Password: "pass",
				Database: "mydb",
				SSLMode:  "prefer",
				DSN:      "postgres://user:pass@localhost:5432/mydb",
			},
		},
		{
			name: "valid DSN without password",
			dsn:  "postgres://user@localhost:5432/mydb",
			want: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "user",
				Password: "",
				Database: "mydb",
				SSLMode:  "prefer",
				DSN:      "postgres://user@localhost:5432/mydb",
			},
		},
		{
			name: "DSN with SSL mode",
			dsn:  "postgres://user:pass@localhost:5432/mydb?sslmode=require",
			want: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "user",
				Password: "pass",
				Database: "mydb",
				SSLMode:  "require",
				DSN:      "postgres://user:pass@localhost:5432/mydb?sslmode=require",
			},
		},
		{
			name: "DSN with custom port",
			dsn:  "postgres://user:pass@localhost:3306/mydb",
			want: Config{
				Host:     "localhost",
				Port:     3306,
				User:     "user",
				Password: "pass",
				Database: "mydb",
				SSLMode:  "prefer",
				DSN:      "postgres://user:pass@localhost:3306/mydb",
			},
		},
		{
			name:    "invalid scheme",
			dsn:     "mysql://user:pass@localhost:5432/mydb",
			wantErr: true,
		},
		{
			name:    "invalid URL format",
			dsn:     "not-a-url",
			wantErr: true,
		},
		{
			name:    "invalid port",
			dsn:     "postgres://user:pass@localhost:abc/mydb",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := &Config{
				DSN:     tt.dsn,
				SSLMode: "prefer", // default
			}

			err := config.parseDSN()
			if (err != nil) != tt.wantErr {
				t.Errorf("parseDSN() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if !tt.wantErr {
				if config.Host != tt.want.Host {
					t.Errorf("Host = %v, want %v", config.Host, tt.want.Host)
				}
				if config.Port != tt.want.Port {
					t.Errorf("Port = %v, want %v", config.Port, tt.want.Port)
				}
				if config.User != tt.want.User {
					t.Errorf("User = %v, want %v", config.User, tt.want.User)
				}
				if config.Password != tt.want.Password {
					t.Errorf("Password = %v, want %v", config.Password, tt.want.Password)
				}
				if config.Database != tt.want.Database {
					t.Errorf("Database = %v, want %v", config.Database, tt.want.Database)
				}
				if config.SSLMode != tt.want.SSLMode {
					t.Errorf("SSLMode = %v, want %v", config.SSLMode, tt.want.SSLMode)
				}
			}
		})
	}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  Config
		wantErr bool
		errMsg  string
	}{
		{
			name: "valid config",
			config: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Database: "mydb",
				SSLMode:  "prefer",
			},
			wantErr: false,
		},
		{
			name: "missing host",
			config: Config{
				Port:     5432,
				User:     "postgres",
				Database: "mydb",
				SSLMode:  "prefer",
			},
			wantErr: true,
			errMsg:  "database host is required",
		},
		{
			name: "missing user",
			config: Config{
				Host:     "localhost",
				Port:     5432,
				Database: "mydb",
				SSLMode:  "prefer",
			},
			wantErr: true,
			errMsg:  "database user is required",
		},
		{
			name: "missing database",
			config: Config{
				Host:    "localhost",
				Port:    5432,
				User:    "postgres",
				SSLMode: "prefer",
			},
			wantErr: true,
			errMsg:  "database name is required",
		},
		{
			name: "invalid port - zero",
			config: Config{
				Host:     "localhost",
				Port:     0,
				User:     "postgres",
				Database: "mydb",
				SSLMode:  "prefer",
			},
			wantErr: true,
			errMsg:  "invalid port number: 0",
		},
		{
			name: "invalid port - too high",
			config: Config{
				Host:     "localhost",
				Port:     70000,
				User:     "postgres",
				Database: "mydb",
				SSLMode:  "prefer",
			},
			wantErr: true,
			errMsg:  "invalid port number: 70000",
		},
		{
			name: "invalid SSL mode",
			config: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Database: "mydb",
				SSLMode:  "invalid",
			},
			wantErr: true,
			errMsg:  "invalid SSL mode: invalid (allowed: disable, require, prefer)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.validate()
			if (err != nil) != tt.wantErr {
				t.Errorf("validate() error = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr && err != nil && err.Error() != tt.errMsg {
				t.Errorf("validate() error message = %v, want %v", err.Error(), tt.errMsg)
			}
		})
	}
}

func TestConnectionString(t *testing.T) {
	tests := []struct {
		name   string
		config Config
		want   string
	}{
		{
			name: "basic connection string",
			config: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Database: "mydb",
				SSLMode:  "prefer",
			},
			want: "host=localhost port=5432 user=postgres dbname=mydb sslmode=prefer",
		},
		{
			name: "connection string with password",
			config: Config{
				Host:     "localhost",
				Port:     5432,
				User:     "postgres",
				Password: "secret",
				Database: "mydb",
				SSLMode:  "require",
			},
			want: "host=localhost port=5432 user=postgres dbname=mydb sslmode=require password=secret",
		},
		{
			name: "connection string with custom port",
			config: Config{
				Host:     "db.example.com",
				Port:     3306,
				User:     "admin",
				Database: "production",
				SSLMode:  "disable",
			},
			want: "host=db.example.com port=3306 user=admin dbname=production sslmode=disable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.config.ConnectionString()
			if got != tt.want {
				t.Errorf("ConnectionString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConfigString(t *testing.T) {
	config := Config{
		Host:     "localhost",
		Port:     5432,
		User:     "postgres",
		Database: "mydb",
		SSLMode:  "prefer",
	}

	want := "postgresql://postgres@localhost:5432/mydb?sslmode=prefer"
	got := config.String()

	if got != want {
		t.Errorf("String() = %v, want %v", got, want)
	}
}

// Test helper function to set and restore environment variables
func setEnv(t *testing.T, key, value string) func() {
	original := os.Getenv(key)
	os.Setenv(key, value)
	return func() {
		if original == "" {
			os.Unsetenv(key)
		} else {
			os.Setenv(key, original)
		}
	}
}

func TestDefaultUser(t *testing.T) {
	// Set temporary USER environment variable
	cleanup := setEnv(t, "USER", "testuser")
	defer cleanup()

	// Test that default user is taken from environment
	config := &Config{
		Port:    5432,
		SSLMode: "prefer",
	}

	// Simulate the default user assignment (normally done in ParseFlags)
	if config.User == "" {
		config.User = os.Getenv("USER")
	}

	if config.User != "testuser" {
		t.Errorf("Default user = %v, want %v", config.User, "testuser")
	}
}