# 用户指南 / User Guide

PostgreSQL CLI客户端完整使用指南。

Complete guide to using PostgreSQL CLI Client (pgcli) for database operations.

## 📖 目录 / Table of Contents

- [快速开始 / Quick Start](#快速开始--quick-start)
- [连接方式 / Connection Methods](#连接方式--connection-methods)
- [交互模式 / Interactive Mode](#交互模式--interactive-mode)
- [命令行模式 / Command Line Mode](#命令行模式--command-line-mode)
- [特殊命令 / Special Commands](#特殊命令--special-commands)
- [高级功能 / Advanced Features](#高级功能--advanced-features)
- [技巧和诀窍 / Tips and Tricks](#技巧和诀窍--tips-and-tricks)

## 🚀 快速开始 / Quick Start

### 第一次连接 / First Connection

```bash
# 基本连接 / Basic connection
pgcli -host localhost -database mydb -user postgres

# 密码提示 / With password prompt
pgcli -host localhost -database mydb -user postgres -password

# 使用连接字符串 / Using connection string
pgcli -dsn "postgres://user:pass@host:5432/database"
```

### 第一个查询 / Your First Query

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

## 🔌 连接方式 / Connection Methods

### 方式1：独立参数 / Method 1: Individual Parameters

```bash
# 基本参数 / Basic parameters
pgcli -host db.example.com \
      -port 5432 \
      -user myuser \
      -database production \
      -sslmode require

# 带密码（会提示输入）/ With password (will prompt)
pgcli -host db.example.com -database mydb -user myuser -password
```

### 方式2：连接字符串 (DSN) / Method 2: Connection String (DSN)

```bash
# 基本DSN / Basic DSN
pgcli -dsn "postgres://user:pass@host:5432/database"

# 带SSL选项 / With SSL options
pgcli -dsn "postgres://user:pass@host:5432/db?sslmode=require"

# 完整DSN配置 / Complex DSN with all options
pgcli -dsn "postgres://user:pass@host:5432/db?sslmode=require&connect_timeout=10"
```

### 方式3：环境变量 / Method 3: Environment Variables

```bash
# 设置环境变量 / Set environment variables
export PGHOST=localhost
export PGPORT=5432
export PGUSER=postgres
export PGDATABASE=mydb
export PGPASSWORD=secret

# 简单连接 / Then connect simply
pgcli
```

### SSL/TLS 连接 / SSL/TLS Connections

```bash
# SSL模式 / SSL modes
pgcli -host secure.db.com -database mydb -sslmode disable   # 无SSL / No SSL
pgcli -host secure.db.com -database mydb -sslmode prefer    # 尝试SSL，降级到明文 / Try SSL, fallback to plain
pgcli -host secure.db.com -database mydb -sslmode require   # 要求SSL / Require SSL

# 带客户端证书 / With client certificates
pgcli -dsn "postgres://user@host/db?sslmode=require&sslcert=client.crt&sslkey=client.key"
```

## 💬 交互模式 / Interactive Mode

### 启动交互模式 / Starting Interactive Mode

```bash
# 开始交互会话 / Start interactive session
pgcli -dsn "postgres://user:pass@host:5432/mydb"

PostgreSQL CLI Client
Type 'help' for help, '\q' to quit

Connected to: postgresql://user@host:5432/mydb?sslmode=prefer

pgcli>
```

### 多行查询 / Multi-line Queries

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

### 命令历史 / Command History

- **↑/↓**: 导航命令历史 / Navigate command history
- **Ctrl+R**: 搜索历史 / Search history
- 历史自动保存（最近100条命令）/ History is automatically saved (last 100 commands)

### 时间控制 / Timing Control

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

## ⚡ 命令行模式 / Command Line Mode

执行单个命令并退出 / Execute single commands and exit:

### 基本用法 / Basic Usage

```bash
# 单个查询 / Single query
pgcli -dsn "postgres://user:pass@host:5432/db" -c "SELECT COUNT(*) FROM users"

# 多个语句（分号分隔）/ Multiple statements (separated by semicolon)
pgcli -dsn "postgres://user:pass@host:5432/db" -c "BEGIN; UPDATE users SET active = true; COMMIT;"

# 输出重定向 / With output redirection
pgcli -dsn "postgres://user:pass@host:5432/db" -c "SELECT * FROM users" > users.txt
```

### 脚本示例 / Scripting Examples

```bash
#!/bin/bash
# 备份用户数据 / Backup user data
pgcli -c "COPY users TO '/tmp/users.csv' CSV HEADER"

# 检查数据库大小 / Check database size
SIZE=$(pgcli -c "SELECT pg_size_pretty(pg_database_size('mydb'))" | grep -v "pg_size_pretty")
echo "Database size: $SIZE"

# 批量操作 / Batch operations
for table in users orders products; do
    echo "Processing $table..."
    pgcli -c "VACUUM ANALYZE $table"
done
```

## 🛠️ 特殊命令 / Special Commands

### 数据库检查 / Database Inspection

```sql
-- 列出所有数据库 / List all databases
pgcli> \l
┌─────────────┬──────────┬──────────┬─────────────┐
│ datname     │ datowner │ encoding │ datcollate  │
├─────────────┼──────────┼──────────┼─────────────┤
│ postgres    │ postgres │ UTF8     │ en_US.UTF-8 │
│ myapp       │ myuser   │ UTF8     │ en_US.UTF-8 │
│ testdb      │ testuser │ UTF8     │ en_US.UTF-8 │
└─────────────┴──────────┴──────────┴─────────────┘
(3 rows)

-- 列出所有表 / List all tables
pgcli> \dt
┌──────────────┬────────────┬──────────────┐
│ schemaname   │ tablename  │ tableowner   │
├──────────────┼────────────┼──────────────┤
│ public       │ users      │ postgres     │
│ public       │ orders     │ postgres     │
│ public       │ products   │ postgres     │
└──────────────┴────────────┴──────────────┘
(3 rows)

-- 描述表结构 / Describe table structure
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

### 帮助和导航 / Help and Navigation

```sql
-- 显示帮助 / Show help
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

-- 退出 / Exit
pgcli> \q
Goodbye!
```

## 🔍 高级功能 / Advanced Features

### 处理大结果集 / Working with Large Results

```sql
-- 结果自动格式化并截断以提高可读性 / Results are automatically formatted and truncated for readability
pgcli> SELECT * FROM large_table LIMIT 1000;
-- 宽列用"..."截断 / Wide columns are truncated with "..."
-- 长结果集在末尾显示行数 / Long result sets show row count at the end
```

### 事务管理 / Transaction Management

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

### 复杂数据类型 / Complex Data Types

```sql
-- JSON数据 / JSON data
pgcli> SELECT id, metadata FROM products WHERE metadata->>'category' = 'electronics';

-- 数组 / Arrays
pgcli> SELECT name, tags FROM articles WHERE 'tech' = ANY(tags);

-- 日期/时间格式化 / Date/Time formatting
pgcli> SELECT name, created_at::date as created_date FROM users;
```

## 💡 技巧和诀窍 / Tips and Tricks

### 连接技巧 / Connection Tips

```bash
# 快速本地连接 / Quick local connection
pgcli -d mydb  # 使用默认本地设置 / Uses default local settings

# 使用.pgpass文件连接（无密码提示）/ Connect with .pgpass file (no password prompt)
echo "localhost:5432:mydb:myuser:mypassword" >> ~/.pgpass
chmod 600 ~/.pgpass
pgcli -host localhost -database mydb -user myuser

# 测试连接不执行查询 / Test connection without queries
pgcli -dsn "postgres://user:pass@host/db" -c "SELECT 1" > /dev/null && echo "Connected!"
```

### 查询技巧 / Query Tips

```sql
-- 检查表大小 / Check table sizes
pgcli> SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- 查找慢查询（如果有权限）/ Find slow queries (if you have permissions)
pgcli> SELECT query, calls, total_time, mean_time 
FROM pg_stat_statements 
ORDER BY total_time DESC 
LIMIT 10;

-- 检查活动连接 / Check active connections
pgcli> SELECT pid, usename, application_name, state, query_start, query 
FROM pg_stat_activity 
WHERE state = 'active';
```

### 脚本技巧 / Scripting Tips

```bash
# 条件执行 / Conditional execution
if pgcli -c "SELECT 1 FROM users WHERE email = 'test@example.com'" | grep -q "1 row"; then
    echo "User exists"
else
    echo "User not found"
fi

# 导出结果为CSV / Export results as CSV
pgcli -c "COPY (SELECT * FROM users) TO STDOUT CSV HEADER" > users.csv

# 导入CSV数据 / Import CSV data
pgcli -c "COPY users FROM STDIN CSV HEADER" < users.csv

# 环境特定连接 / Environment-specific connections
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

### 性能技巧 / Performance Tips

```sql
-- 使用EXPLAIN理解查询计划 / Use EXPLAIN to understand query plans
pgcli> EXPLAIN ANALYZE SELECT * FROM users WHERE email = 'user@example.com';

-- 检查索引使用情况 / Check index usage
pgcli> SELECT schemaname, tablename, indexname, idx_tup_read, idx_tup_fetch 
FROM pg_stat_user_indexes 
ORDER BY idx_tup_read DESC;

-- 监控连接限制 / Monitor connection limits
pgcli> SELECT count(*) as current_connections, 
    setting::int as max_connections,
    setting::int - count(*) as available_connections
FROM pg_stat_activity, pg_settings 
WHERE name = 'max_connections'
GROUP BY setting;
```

## ⚠️ 常见陷阱 / Common Pitfalls

### 避免这些错误 / Avoid These Mistakes

```sql
-- ❌ 在交互模式中不要忘记分号 / Don't forget semicolons in interactive mode
pgcli> SELECT * FROM users
    -> \q  -- 这不会生效，你还在查询中 / This won't work, you're still in the query

-- ✅ 先完成查询 / Complete the query first
pgcli> SELECT * FROM users;  -- 以分号结束 / End with semicolon
pgcli> \q  -- 现在可以退出了 / Now you can quit

-- ❌ 在脚本中不要不小心使用生产凭据 / Don't use production credentials in scripts without care
#!/bin/bash
export PGPASSWORD="secret123"  # 在进程列表中可见！/ Visible in process list!

-- ✅ 使用.pgpass或提示输入密码 / Use .pgpass or prompt for password
pgcli -host prod-db -database mydb -user myuser -password  # 安全提示 / Prompts securely
```

### 安全考虑 / Security Considerations

- 永远不要在脚本中硬编码密码 / Never hardcode passwords in scripts
- 远程连接使用SSL/TLS / Use SSL/TLS for remote connections
- 适当限制用户权限 / Limit user permissions appropriately
- 应用程序使用连接池 / Use connection pooling for applications
- 监控和记录数据库访问 / Monitor and log database access

## 📚 下一步 / Next Steps

- 了解[配置](configuration.md)选项 / Learn about [Configuration](configuration.md) options
- 探索[命令参考](commands.md)了解所有功能 / Explore [Command Reference](commands.md) for all features  
- 查看[故障排除](troubleshooting.md)解决常见问题 / Check [Troubleshooting](troubleshooting.md) for common issues
- 参见[性能调优](performance.md)优化技巧 / See [Performance Tuning](performance.md) for optimization tips

需要帮助？查看我们的[FAQ](faq.md)或在GitHub上创建issue。

Need help? Check our [FAQ](faq.md) or create an issue on GitHub.