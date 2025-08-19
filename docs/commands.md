# 命令参考 / Command Reference

PostgreSQL CLI客户端完整命令和选项参考。

Complete command and options reference for PostgreSQL CLI Client.

## 📖 目录 / Table of Contents

- [命令行选项 / Command Line Options](#命令行选项--command-line-options)
- [交互式命令 / Interactive Commands](#交互式命令--interactive-commands)
- [SQL命令支持 / SQL Command Support](#sql命令支持--sql-command-support)
- [配置选项 / Configuration Options](#配置选项--configuration-options)
- [环境变量 / Environment Variables](#环境变量--environment-variables)
- [退出码 / Exit Codes](#退出码--exit-codes)

## 🚀 命令行选项 / Command Line Options

### 基本语法 / Basic Syntax

```bash
pgcli [选项] [数据库名]
pgcli [options] [database]
```

### 连接选项 / Connection Options

| 选项 Option | 参数 Argument | 描述 Description |
|-------------|---------------|------------------|
| `-h`, `--host` | HOST | 数据库服务器主机 / Database server host |
| `-p`, `--port` | PORT | 数据库端口号（默认：5432）/ Database port (default: 5432) |
| `-U`, `--user` | USER | 数据库用户名 / Database username |
| `-d`, `--database` | DATABASE | 数据库名称 / Database name |
| `-W`, `--password` | - | 强制密码提示 / Force password prompt |
| `--dsn` | DSN | PostgreSQL连接字符串 / PostgreSQL connection string |

### SSL/安全选项 / SSL/Security Options

| 选项 Option | 参数 Argument | 描述 Description |
|-------------|---------------|------------------|
| `--sslmode` | MODE | SSL模式：disable, prefer, require / SSL mode: disable, prefer, require |
| `--sslcert` | FILE | 客户端证书文件 / Client certificate file |
| `--sslkey` | FILE | 客户端密钥文件 / Client key file |
| `--sslrootcert` | FILE | 根证书文件 / Root certificate file |

### 执行选项 / Execution Options

| 选项 Option | 参数 Argument | 描述 Description |
|-------------|---------------|------------------|
| `-c`, `--command` | COMMAND | 执行SQL命令并退出 / Execute SQL command and exit |
| `-f`, `--file` | FILE | 从文件执行SQL命令 / Execute SQL commands from file |
| `-1`, `--single-transaction` | - | 在单个事务中执行 / Execute in single transaction |

### 输出选项 / Output Options

| 选项 Option | 参数 Argument | 描述 Description |
|-------------|---------------|------------------|
| `-o`, `--output` | FILE | 输出重定向到文件 / Redirect output to file |
| `-q`, `--quiet` | - | 静默模式，减少输出 / Quiet mode, reduce output |
| `-v`, `--verbose` | - | 详细模式，增加输出 / Verbose mode, increase output |
| `--no-timing` | - | 禁用查询时间显示 / Disable query timing display |

### 帮助选项 / Help Options

| 选项 Option | 描述 Description |
|-------------|------------------|
| `--help` | 显示帮助信息并退出 / Show help message and exit |
| `--version` | 显示版本信息并退出 / Show version information and exit |

## 💬 交互式命令 / Interactive Commands

### 数据库导航命令 / Database Navigation Commands

| 命令 Command | 描述 Description | 示例 Example |
|--------------|------------------|--------------|
| `\l` | 列出所有数据库 / List all databases | `\l` |
| `\dt` | 列出所有表 / List all tables | `\dt` |
| `\dv` | 列出所有视图 / List all views | `\dv` |
| `\d [table]` | 描述表结构 / Describe table structure | `\d users` |
| `\d+` | 详细描述表 / Detailed table description | `\d+ users` |
| `\dn` | 列出所有模式 / List all schemas | `\dn` |
| `\df` | 列出所有函数 / List all functions | `\df` |

### 系统信息命令 / System Information Commands

| 命令 Command | 描述 Description | 示例 Example |
|--------------|------------------|--------------|
| `\conninfo` | 显示连接信息 / Show connection information | `\conninfo` |
| `\du` | 列出所有用户 / List all users | `\du` |
| `\dp` | 显示表权限 / Show table permissions | `\dp users` |
| `\dS` | 列出系统表 / List system tables | `\dS` |

### 会话控制命令 / Session Control Commands

| 命令 Command | 描述 Description | 示例 Example |
|--------------|------------------|--------------|
| `\q`, `quit`, `exit` | 退出pgcli / Exit pgcli | `\q` |
| `\timing` | 切换时间显示 / Toggle timing display | `\timing` |
| `\h`, `help` | 显示帮助信息 / Show help information | `\h` |
| `\?` | 显示所有命令 / Show all commands | `\?` |

### 查询历史命令 / Query History Commands

| 命令 Command | 描述 Description | 示例 Example |
|--------------|------------------|--------------|
| `\s` | 显示命令历史 / Show command history | `\s` |
| `\g` | 重新执行上一个查询 / Re-execute last query | `\g` |

## 🗄️ SQL命令支持 / SQL Command Support

### 完全支持的SQL命令 / Fully Supported SQL Commands

#### 查询命令 / Query Commands
```sql
-- 基本查询 / Basic queries
SELECT * FROM users WHERE active = true;
SELECT COUNT(*) FROM orders GROUP BY status;

-- 连接查询 / Join queries
SELECT u.name, o.total 
FROM users u 
JOIN orders o ON u.id = o.user_id;

-- 子查询 / Subqueries
SELECT * FROM users 
WHERE id IN (SELECT user_id FROM orders WHERE total > 1000);

-- 窗口函数 / Window functions
SELECT name, salary, 
    ROW_NUMBER() OVER (ORDER BY salary DESC) as rank
FROM employees;
```

#### 数据修改命令 / Data Modification Commands
```sql
-- 插入数据 / Insert data
INSERT INTO users (name, email) VALUES ('John', 'john@example.com');

-- 更新数据 / Update data
UPDATE users SET active = true WHERE email LIKE '%@company.com';

-- 删除数据 / Delete data
DELETE FROM users WHERE last_login < '2023-01-01';

-- 批量插入 / Bulk insert
INSERT INTO products (name, price) VALUES 
    ('Product A', 99.99),
    ('Product B', 149.99),
    ('Product C', 79.99);
```

#### 模式定义命令 / Schema Definition Commands
```sql
-- 创建表 / Create table
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    email VARCHAR(255) UNIQUE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 修改表 / Alter table
ALTER TABLE users ADD COLUMN phone VARCHAR(20);
ALTER TABLE users DROP COLUMN phone;

-- 创建索引 / Create index
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_name_active ON users(name, active) WHERE active = true;

-- 创建视图 / Create view
CREATE VIEW active_users AS 
SELECT * FROM users WHERE active = true;
```

#### 事务命令 / Transaction Commands
```sql
-- 事务控制 / Transaction control
BEGIN;
SAVEPOINT sp1;
ROLLBACK TO sp1;
COMMIT;

-- 锁定 / Locking
LOCK TABLE users IN ACCESS EXCLUSIVE MODE;
```

### 管理命令 / Administrative Commands
```sql
-- 数据库管理 / Database administration
VACUUM ANALYZE users;
REINDEX INDEX idx_users_email;

-- 权限管理 / Permission management
GRANT SELECT ON users TO readonly_user;
REVOKE INSERT ON orders FROM app_user;

-- 统计信息 / Statistics
SELECT * FROM pg_stat_user_tables WHERE relname = 'users';
```

## ⚙️ 配置选项 / Configuration Options

### 连接配置 / Connection Configuration

```bash
# 连接超时（秒）/ Connection timeout (seconds)
pgcli -dsn "postgres://user:pass@host/db?connect_timeout=30"

# 语句超时（秒）/ Statement timeout (seconds) 
pgcli -dsn "postgres://user:pass@host/db?statement_timeout=60000"

# 应用程序名称 / Application name
pgcli -dsn "postgres://user:pass@host/db?application_name=pgcli_admin"
```

### 输出格式配置 / Output Format Configuration

```bash
# 最大列宽 / Maximum column width
export PGCLI_MAX_WIDTH=120

# 禁用彩色输出 / Disable colored output
export PGCLI_NO_COLOR=1

# 设置分页器 / Set pager
export PAGER=less
export PGCLI_PAGER=cat  # 禁用分页 / Disable paging
```

## 🌍 环境变量 / Environment Variables

### PostgreSQL标准环境变量 / Standard PostgreSQL Environment Variables

| 变量 Variable | 描述 Description | 示例 Example |
|---------------|------------------|--------------|
| `PGHOST` | 默认数据库主机 / Default database host | `export PGHOST=localhost` |
| `PGPORT` | 默认数据库端口 / Default database port | `export PGPORT=5432` |
| `PGUSER` | 默认数据库用户 / Default database user | `export PGUSER=postgres` |
| `PGDATABASE` | 默认数据库名 / Default database name | `export PGDATABASE=myapp` |
| `PGPASSWORD` | 默认密码 / Default password | `export PGPASSWORD=secret` |
| `PGSSLMODE` | 默认SSL模式 / Default SSL mode | `export PGSSLMODE=require` |

### pgcli特定环境变量 / pgcli-specific Environment Variables

| 变量 Variable | 描述 Description | 示例 Example |
|---------------|------------------|--------------|
| `PGCLI_CONFIG` | 配置文件路径 / Configuration file path | `export PGCLI_CONFIG=~/.pgcli` |
| `PGCLI_MAX_WIDTH` | 最大输出宽度 / Maximum output width | `export PGCLI_MAX_WIDTH=120` |
| `PGCLI_NO_COLOR` | 禁用彩色输出 / Disable colored output | `export PGCLI_NO_COLOR=1` |
| `PGCLI_PAGER` | 分页器程序 / Pager program | `export PGCLI_PAGER=less` |
| `TEST_DATABASE_URL` | 测试数据库URL / Test database URL | `export TEST_DATABASE_URL=postgres://...` |

## 🚪 退出码 / Exit Codes

pgcli使用以下退出码：

pgcli uses the following exit codes:

| 码 Code | 含义 Meaning |
|---------|--------------|
| `0` | 成功执行 / Successful execution |
| `1` | 一般错误（SQL错误、连接失败等）/ General error (SQL error, connection failure, etc.) |
| `2` | 配置错误（无效参数、配置文件错误）/ Configuration error (invalid arguments, config file error) |
| `3` | 连接错误（无法连接到数据库）/ Connection error (cannot connect to database) |
| `130` | 用户中断（Ctrl+C）/ User interruption (Ctrl+C) |

### 退出码示例 / Exit Code Examples

```bash
#!/bin/bash
# 检查退出码的脚本示例 / Script example checking exit codes

pgcli -c "SELECT 1" > /dev/null 2>&1
case $? in
    0)
        echo "查询成功 / Query successful"
        ;;
    1)
        echo "SQL错误或连接问题 / SQL error or connection problem"
        ;;
    2)
        echo "配置错误 / Configuration error"
        ;;
    3)
        echo "无法连接数据库 / Cannot connect to database"
        ;;
    130)
        echo "用户取消操作 / User cancelled operation"
        ;;
    *)
        echo "未知错误：$? / Unknown error: $?"
        ;;
esac
```

## 🔍 使用示例 / Usage Examples

### 基本连接示例 / Basic Connection Examples

```bash
# 最简连接 / Minimal connection
pgcli mydb

# 完整连接参数 / Full connection parameters
pgcli -h db.example.com -p 5432 -U myuser -d production

# 使用DSN / Using DSN
pgcli --dsn "postgresql://user:pass@localhost:5432/mydb?sslmode=require"

# 带密码提示 / With password prompt
pgcli -h localhost -d mydb -U postgres -W
```

### 命令执行示例 / Command Execution Examples

```bash
# 单个命令 / Single command
pgcli -c "SELECT version()"

# 多个命令 / Multiple commands
pgcli -c "BEGIN; UPDATE users SET active = true WHERE id = 1; COMMIT;"

# 从文件执行 / Execute from file
pgcli -f setup.sql

# 输出到文件 / Output to file
pgcli -c "SELECT * FROM users" -o users_export.txt
```

### 高级用法示例 / Advanced Usage Examples

```bash
# 在事务中执行脚本 / Execute script in transaction
pgcli -1 -f migration.sql

# 静默模式批处理 / Silent batch processing
pgcli -q -c "VACUUM ANALYZE" > /dev/null

# 详细模式调试 / Verbose mode for debugging
pgcli -v -c "EXPLAIN ANALYZE SELECT * FROM large_table"

# 组合多种选项 / Combining multiple options
pgcli -h prod-db -d myapp -U readonly -W -q -c "SELECT COUNT(*) FROM users"
```

## 📚 相关文档 / Related Documentation

- [用户指南 / User Guide](user-guide-zh.md) - 详细使用说明 / Detailed usage instructions
- [安装指南 / Installation Guide](installation.md) - 安装和配置 / Installation and configuration  
- [故障排除 / Troubleshooting](troubleshooting.md) - 常见问题解决 / Common problem solutions
- [配置文档 / Configuration](configuration.md) - 高级配置选项 / Advanced configuration options

需要更多帮助？查看[FAQ](faq.md)或在GitHub上提交issue。

Need more help? Check [FAQ](faq.md) or submit an issue on GitHub.