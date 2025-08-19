# User Guide

Complete guide to using PostgreSQL CLI Client (pgcli) for database operations.

## 📖 Table of Contents

- [Quick Start](#quick-start)
- [Connection Methods](#connection-methods)
- [Interactive Mode](#interactive-mode)
- [Command Line Mode](#command-line-mode)
- [Special Commands](#special-commands)
- [Advanced Features](#advanced-features)
- [Tips and Tricks](#tips-and-tricks)

## 🚀 Quick Start

### First Connection

```bash
# Basic connection
pgcli -host localhost -database mydb -user postgres

# With password prompt
pgcli -host localhost -database mydb -user postgres -password

# Using connection string
pgcli -dsn "postgres://user:pass@host:5432/database"
```

### Your First Query

```sql
pgcli> SELECT version();
┌─────────────────────────────────────────────────────┐
│ version                                             │
├─────────────────────────────────────────────────────┤
│ PostgreSQL 15.0 on x86_64-pc-linux-gnu, compiled  │
│ by gcc (GCC) 4.4.7 20120313 (Red Hat 4.4.7-18)   │
└─────────────────────────────────────────────────────┘
(1 row)

Time: 15ms
```

## 🔌 Connection Methods

### Method 1: Individual Parameters

```bash
# Basic parameters
pgcli -host db.example.com \
      -port 5432 \
      -user myuser \
      -database production \
      -sslmode require

# With password (will prompt)
pgcli -host db.example.com -database mydb -user myuser -password
```

### Method 2: Connection String (DSN)

```bash
# Basic DSN
pgcli -dsn "postgres://user:pass@host:5432/database"

# With SSL options
pgcli -dsn "postgres://user:pass@host:5432/db?sslmode=require"

# Complex DSN with all options
pgcli -dsn "postgres://user:pass@host:5432/db?sslmode=require&connect_timeout=10"
```

### Method 3: Environment Variables

```bash
# Set environment variables
export PGHOST=localhost
export PGPORT=5432
export PGUSER=postgres
export PGDATABASE=mydb
export PGPASSWORD=secret

# Then connect simply
pgcli
```

### SSL/TLS Connections

```bash
# SSL modes
pgcli -host secure.db.com -database mydb -sslmode disable   # No SSL
pgcli -host secure.db.com -database mydb -sslmode prefer    # Try SSL, fallback to plain
pgcli -host secure.db.com -database mydb -sslmode require   # Require SSL

# With client certificates
pgcli -dsn "postgres://user@host/db?sslmode=require&sslcert=client.crt&sslkey=client.key"
```

## 💬 Interactive Mode

### Starting Interactive Mode

```bash
# Start interactive session
pgcli -dsn "postgres://user:pass@host:5432/mydb"

PostgreSQL CLI Client
Type 'help' for help, '\q' to quit

Connected to: postgresql://user@host:5432/mydb?sslmode=prefer

pgcli>
```

### Multi-line Queries

```sql
pgcli> SELECT id, name, email
    -> FROM users 
    -> WHERE created_at > '2023-01-01'
    -> ORDER BY name;
┌────┬─────────────┬─────────────────────┐
│ id │ name        │ email               │
├────┼─────────────┼─────────────────────┤
│ 1  │ Alice Smith │ alice@example.com   │
│ 2  │ Bob Johnson │ bob@example.com     │
└────┴─────────────┴─────────────────────┘
(2 rows)

Time: 45ms

pgcli>
```

### Command History

- **↑/↓**: Navigate command history
- **Ctrl+R**: Search history
- History is automatically saved (last 100 commands)

### Timing Control

```sql
pgcli> \timing
Timing is on.

pgcli> SELECT COUNT(*) FROM large_table;
┌─────────┐
│ count   │
├─────────┤
│ 1000000 │
└─────────┘
(1 row)

Time: 245ms

pgcli> \timing
Timing is off.
```

## ⚡ Command Line Mode

Execute single commands and exit:

### Basic Usage

```bash
# Single query
pgcli -dsn "postgres://user:pass@host:5432/db" -c "SELECT COUNT(*) FROM users"

# Multiple statements (separated by semicolon)
pgcli -dsn "postgres://user:pass@host:5432/db" -c "BEGIN; UPDATE users SET active = true; COMMIT;"

# With output redirection
pgcli -dsn "postgres://user:pass@host:5432/db" -c "SELECT * FROM users" > users.txt
```

### Scripting Examples

```bash
#!/bin/bash
# Backup user data
pgcli -c "COPY users TO '/tmp/users.csv' CSV HEADER"

# Check database size
SIZE=$(pgcli -c "SELECT pg_size_pretty(pg_database_size('mydb'))" | grep -v "pg_size_pretty")
echo "Database size: $SIZE"

# Batch operations
for table in users orders products; do
    echo "Processing $table..."
    pgcli -c "VACUUM ANALYZE $table"
done
```

## 🛠️ Special Commands

### Database Inspection

```sql
-- List all databases
pgcli> \l
┌─────────────┬──────────┬──────────┬─────────────┐
│ datname     │ datowner │ encoding │ datcollate  │
├─────────────┼──────────┼──────────┼─────────────┤
│ postgres    │ postgres │ UTF8     │ en_US.UTF-8 │
│ myapp       │ myuser   │ UTF8     │ en_US.UTF-8 │
│ testdb      │ testuser │ UTF8     │ en_US.UTF-8 │
└─────────────┴──────────┴──────────┴─────────────┘
(3 rows)

-- List all tables
pgcli> \dt
┌──────────────┬────────────┬──────────────┐
│ schemaname   │ tablename  │ tableowner   │
├──────────────┼────────────┼──────────────┤
│ public       │ users      │ postgres     │
│ public       │ orders     │ postgres     │
│ public       │ products   │ postgres     │
└──────────────┴────────────┴──────────────┘
(3 rows)

-- Describe table structure
pgcli> \d users
┌─────────────────────┬─────────────────────┬──────────────────────┬─────────────┬──────────────────────────────────────┐
│ column_name         │ data_type           │ character_maximum... │ is_nullable │ column_default                       │
├─────────────────────┼─────────────────────┼──────────────────────┼─────────────┼──────────────────────────────────────┤
│ id                  │ integer             │ NULL                 │ NO          │ nextval('users_id_seq'::regclass)    │
│ name                │ character varying   │ 100                  │ NO          │ NULL                                 │
│ email               │ character varying   │ 255                  │ YES         │ NULL                                 │
│ created_at          │ timestamp           │ NULL                 │ YES         │ CURRENT_TIMESTAMP                    │
└─────────────────────┴─────────────────────┴──────────────────────┴─────────────┴──────────────────────────────────────┘
(4 rows)
```

### Help and Navigation

```sql
-- Show help
pgcli> help
Commands:
  help, \h           Show this help
  quit, exit, \q     Exit the program
  \d [table]         Describe table(s)
  \l                 List databases
  \dt                List tables
  \timing            Toggle timing display

Enter SQL commands and press Enter to execute.
Use semicolon (;) to end multi-line statements.

-- Exit
pgcli> \q
Goodbye!
```

## 🔍 Advanced Features

### Working with Large Results

```sql
-- Results are automatically formatted and truncated for readability
pgcli> SELECT * FROM large_table LIMIT 1000;
-- Wide columns are truncated with "..."
-- Long result sets show row count at the end
```

### Transaction Management

```sql
pgcli> BEGIN;
Query completed successfully (0 rows affected)

pgcli> UPDATE users SET email = 'new@example.com' WHERE id = 1;
Query completed successfully (1 row affected)

pgcli> SELECT * FROM users WHERE id = 1;
┌────┬───────────┬─────────────────┬─────────────────────┐
│ id │ name      │ email           │ created_at          │
├────┼───────────┼─────────────────┼─────────────────────┤
│ 1  │ John Doe  │ new@example.com │ 2023-01-15 10:30:00 │
└────┴───────────┴─────────────────┴─────────────────────┘
(1 row)

pgcli> COMMIT;
Query completed successfully (0 rows affected)
```

### Complex Data Types

```sql
-- JSON data
pgcli> SELECT id, metadata FROM products WHERE metadata->>'category' = 'electronics';

-- Arrays
pgcli> SELECT name, tags FROM articles WHERE 'tech' = ANY(tags);

-- Date/Time formatting
pgcli> SELECT name, created_at::date as created_date FROM users;
```

## 💡 Tips and Tricks

### Connection Tips

```bash
# Quick local connection
pgcli -d mydb  # Uses default local settings

# Connect with .pgpass file (no password prompt)
echo "localhost:5432:mydb:myuser:mypassword" >> ~/.pgpass
chmod 600 ~/.pgpass
pgcli -host localhost -database mydb -user myuser

# Test connection without queries
pgcli -dsn "postgres://user:pass@host/db" -c "SELECT 1" > /dev/null && echo "Connected!"
```

### Query Tips

```sql
-- Check table sizes
pgcli> SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Find slow queries (if you have permissions)
pgcli> SELECT query, calls, total_time, mean_time 
FROM pg_stat_statements 
ORDER BY total_time DESC 
LIMIT 10;

-- Check active connections
pgcli> SELECT pid, usename, application_name, state, query_start, query 
FROM pg_stat_activity 
WHERE state = 'active';
```

### Scripting Tips

```bash
# Conditional execution
if pgcli -c "SELECT 1 FROM users WHERE email = 'test@example.com'" | grep -q "1 row"; then
    echo "User exists"
else
    echo "User not found"
fi

# Export results as CSV
pgcli -c "COPY (SELECT * FROM users) TO STDOUT CSV HEADER" > users.csv

# Import CSV data
pgcli -c "COPY users FROM STDIN CSV HEADER" < users.csv

# Environment-specific connections
case "$ENV" in
    dev)
        DB_URL="postgres://dev_user:dev_pass@localhost/dev_db"
        ;;
    staging)  
        DB_URL="postgres://staging_user:staging_pass@staging-db/staging_db"
        ;;
    prod)
        DB_URL="postgres://prod_user:prod_pass@prod-db/prod_db"
        ;;
esac

pgcli -dsn "$DB_URL" -c "$QUERY"
```

### Performance Tips

```sql
-- Use EXPLAIN to understand query plans
pgcli> EXPLAIN ANALYZE SELECT * FROM users WHERE email = 'user@example.com';

-- Check index usage
pgcli> SELECT schemaname, tablename, indexname, idx_tup_read, idx_tup_fetch 
FROM pg_stat_user_indexes 
ORDER BY idx_tup_read DESC;

-- Monitor connection limits
pgcli> SELECT count(*) as current_connections, 
    setting::int as max_connections,
    setting::int - count(*) as available_connections
FROM pg_stat_activity, pg_settings 
WHERE name = 'max_connections'
GROUP BY setting;
```

## ⚠️ Common Pitfalls

### Avoid These Mistakes

```sql
-- ❌ Don't forget semicolons in interactive mode
pgcli> SELECT * FROM users
    -> \q  -- This won't work, you're still in the query

-- ✅ Complete the query first
pgcli> SELECT * FROM users;  -- End with semicolon
pgcli> \q  -- Now you can quit

-- ❌ Don't use production credentials in scripts without care
#!/bin/bash
export PGPASSWORD="secret123"  # Visible in process list!

-- ✅ Use .pgpass or prompt for password
pgcli -host prod-db -database mydb -user myuser -password  # Prompts securely
```

### Security Considerations

- Never hardcode passwords in scripts
- Use SSL/TLS for remote connections
- Limit user permissions appropriately
- Use connection pooling for applications
- Monitor and log database access

## 📚 Next Steps

- Learn about [Configuration](configuration.md) options
- Explore [Command Reference](commands.md) for all features  
- Check [Troubleshooting](troubleshooting.md) for common issues
- See [Performance Tuning](performance.md) for optimization tips

Need help? Check our [FAQ](faq.md) or create an issue on GitHub.