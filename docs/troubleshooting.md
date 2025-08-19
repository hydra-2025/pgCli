# 故障排除 / Troubleshooting

PostgreSQL CLI客户端常见问题解决指南。

Common issues and solutions for PostgreSQL CLI Client.

## 📖 目录 / Table of Contents

- [连接问题 / Connection Issues](#连接问题--connection-issues)
- [认证问题 / Authentication Issues](#认证问题--authentication-issues)
- [SSL/TLS问题 / SSL/TLS Issues](#ssltls问题--ssltls-issues)
- [查询执行问题 / Query Execution Issues](#查询执行问题--query-execution-issues)
- [性能问题 / Performance Issues](#性能问题--performance-issues)
- [安装问题 / Installation Issues](#安装问题--installation-issues)
- [配置问题 / Configuration Issues](#配置问题--configuration-issues)
- [诊断工具 / Diagnostic Tools](#诊断工具--diagnostic-tools)

## 🔌 连接问题 / Connection Issues

### 问题1：无法连接到数据库服务器 / Cannot connect to database server

**症状 / Symptoms:**
```
Error: connection failed: dial tcp [host]:5432: connect: connection refused
```

**可能原因 / Possible Causes:**
1. PostgreSQL服务未启动 / PostgreSQL service not running
2. 错误的主机地址或端口 / Wrong host address or port
3. 防火墙阻止连接 / Firewall blocking connections
4. 网络连接问题 / Network connectivity issues

**解决方案 / Solutions:**

```bash
# 1. 检查PostgreSQL服务状态 / Check PostgreSQL service status
sudo systemctl status postgresql
# 或 / or
sudo service postgresql status

# 2. 启动PostgreSQL服务 / Start PostgreSQL service
sudo systemctl start postgresql
# 或 / or
sudo service postgresql start

# 3. 验证端口监听 / Verify port listening
sudo netstat -tlnp | grep 5432
# 或 / or
sudo ss -tlnp | grep 5432

# 4. 测试网络连接 / Test network connection
telnet your-db-host 5432
# 或 / or
nc -zv your-db-host 5432

# 5. 检查防火墙规则 / Check firewall rules
sudo ufw status
# 或 / or
sudo iptables -L
```

### 问题2：连接超时 / Connection timeout

**症状 / Symptoms:**
```
Error: connection failed: dial tcp [host]:5432: i/o timeout
```

**解决方案 / Solutions:**

```bash
# 增加连接超时时间 / Increase connection timeout
pgcli -dsn "postgres://user:pass@host:5432/db?connect_timeout=30"

# 检查网络延迟 / Check network latency
ping your-db-host

# 尝试其他端口或主机 / Try alternative port or host
pgcli -host backup-db-host -port 5433 -database mydb -user myuser
```

### 问题3：DNS解析失败 / DNS resolution failure

**症状 / Symptoms:**
```
Error: connection failed: dial tcp: lookup db.example.com: no such host
```

**解决方案 / Solutions:**

```bash
# 验证DNS解析 / Verify DNS resolution
nslookup db.example.com
# 或 / or
dig db.example.com

# 使用IP地址替代主机名 / Use IP address instead of hostname
pgcli -host 192.168.1.100 -database mydb -user myuser

# 检查/etc/hosts文件 / Check /etc/hosts file
cat /etc/hosts
```

## 🔐 认证问题 / Authentication Issues

### 问题1：密码认证失败 / Password authentication failed

**症状 / Symptoms:**
```
Error: pq: password authentication failed for user "myuser"
```

**解决方案 / Solutions:**

```bash
# 1. 确认用户名和密码 / Verify username and password
pgcli -host localhost -database mydb -user myuser -password

# 2. 检查pg_hba.conf配置 / Check pg_hba.conf configuration
sudo cat /etc/postgresql/15/main/pg_hba.conf | grep -v "^#"

# 3. 重置用户密码（如果有管理员权限）/ Reset user password (if admin access)
sudo -u postgres psql -c "ALTER USER myuser PASSWORD 'newpassword';"

# 4. 创建新用户（如果需要）/ Create new user (if needed)
sudo -u postgres createuser -P myuser
```

### 问题2：用户不存在 / User does not exist

**症状 / Symptoms:**
```
Error: pq: role "myuser" does not exist
```

**解决方案 / Solutions:**

```bash
# 列出所有用户 / List all users
sudo -u postgres psql -c "\du"

# 创建用户 / Create user
sudo -u postgres createuser -P myuser
# 或 / or
sudo -u postgres psql -c "CREATE USER myuser WITH PASSWORD 'password';"

# 授予数据库访问权限 / Grant database access
sudo -u postgres psql -c "GRANT CONNECT ON DATABASE mydb TO myuser;"
```

### 问题3：权限不足 / Insufficient permissions

**症状 / Symptoms:**
```
Error: pq: permission denied for table users
```

**解决方案 / Solutions:**

```sql
-- 以管理员身份连接 / Connect as admin
sudo -u postgres psql mydb

-- 授予表权限 / Grant table permissions
GRANT SELECT, INSERT, UPDATE, DELETE ON TABLE users TO myuser;

-- 授予模式权限 / Grant schema permissions
GRANT USAGE ON SCHEMA public TO myuser;

-- 授予所有表权限 / Grant permissions on all tables
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO myuser;

-- 为新创建的表授予默认权限 / Grant default permissions for new tables
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT ALL ON TABLES TO myuser;
```

## 🔒 SSL/TLS问题 / SSL/TLS Issues

### 问题1：SSL连接失败 / SSL connection failed

**症状 / Symptoms:**
```
Error: pq: SSL is not enabled on the server
```

**解决方案 / Solutions:**

```bash
# 1. 禁用SSL要求 / Disable SSL requirement
pgcli -host db.example.com -database mydb -user myuser -sslmode disable

# 2. 使用prefer模式（尝试SSL，失败则使用明文）/ Use prefer mode
pgcli -host db.example.com -database mydb -user myuser -sslmode prefer

# 3. 检查服务器SSL配置 / Check server SSL configuration
sudo -u postgres psql -c "SHOW ssl;"
sudo -u postgres psql -c "SHOW ssl_cert_file;"
```

### 问题2：证书验证失败 / Certificate verification failed

**症状 / Symptoms:**
```
Error: x509: certificate signed by unknown authority
```

**解决方案 / Solutions:**

```bash
# 1. 跳过证书验证（仅用于测试）/ Skip certificate verification (testing only)
pgcli -dsn "postgres://user:pass@host/db?sslmode=require&sslrootcert="

# 2. 使用自定义根证书 / Use custom root certificate
pgcli -dsn "postgres://user:pass@host/db?sslmode=require&sslrootcert=/path/to/ca.crt"

# 3. 下载服务器证书 / Download server certificate
openssl s_client -connect db.example.com:5432 -starttls postgres -showcerts
```

## 🔍 查询执行问题 / Query Execution Issues

### 问题1：查询语法错误 / Query syntax error

**症状 / Symptoms:**
```
Error: pq: syntax error at or near "SELCT"
```

**解决方案 / Solutions:**

```sql
-- 检查SQL语法 / Check SQL syntax
-- 常见错误：/ Common errors:
-- 1. 拼写错误 / Typos
SELECT * FROM users;  -- 正确 / Correct
SELCT * FROM users;   -- 错误 / Wrong

-- 2. 缺少分号（交互模式）/ Missing semicolon (interactive mode)
SELECT * FROM users;  -- 需要分号 / Semicolon required

-- 3. 引号不匹配 / Unmatched quotes
SELECT name FROM users WHERE email = 'user@example.com';  -- 正确 / Correct
```

### 问题2：表或列不存在 / Table or column does not exist

**症状 / Symptoms:**
```
Error: pq: relation "user" does not exist
Error: pq: column "nam" does not exist
```

**解决方案 / Solutions:**

```sql
-- 列出所有表 / List all tables
\dt

-- 查看表结构 / View table structure
\d users

-- 使用正确的表名和列名 / Use correct table and column names
SELECT name FROM users;  -- 正确 / Correct
SELECT nam FROM user;    -- 错误 / Wrong

-- 检查模式 / Check schema
SET search_path TO public, other_schema;
```

### 问题3：查询超时 / Query timeout

**症状 / Symptoms:**
```
Error: pq: canceling statement due to statement timeout
```

**解决方案 / Solutions:**

```bash
# 增加查询超时时间 / Increase query timeout
pgcli -dsn "postgres://user:pass@host/db?statement_timeout=300000"

# 优化查询性能 / Optimize query performance
pgcli -c "EXPLAIN ANALYZE SELECT * FROM large_table WHERE indexed_column = 'value';"

# 添加适当索引 / Add appropriate indexes
pgcli -c "CREATE INDEX idx_large_table_indexed_column ON large_table(indexed_column);"
```

## ⚡ 性能问题 / Performance Issues

### 问题1：查询执行缓慢 / Slow query execution

**诊断步骤 / Diagnostic Steps:**

```sql
-- 1. 分析查询计划 / Analyze query plan
EXPLAIN ANALYZE SELECT * FROM users WHERE email = 'user@example.com';

-- 2. 检查索引使用 / Check index usage
SELECT schemaname, tablename, indexname, idx_tup_read, idx_tup_fetch
FROM pg_stat_user_indexes 
WHERE schemaname = 'public'
ORDER BY idx_tup_read DESC;

-- 3. 查看表统计信息 / View table statistics
SELECT schemaname, tablename, n_tup_ins, n_tup_upd, n_tup_del, last_analyze
FROM pg_stat_user_tables 
WHERE schemaname = 'public';
```

**解决方案 / Solutions:**

```sql
-- 1. 创建索引 / Create indexes
CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_orders_user_id ON orders(user_id);

-- 2. 更新表统计信息 / Update table statistics
ANALYZE users;
VACUUM ANALYZE users;

-- 3. 重写查询以使用索引 / Rewrite queries to use indexes
-- 避免 / Avoid:
SELECT * FROM users WHERE LOWER(email) = 'user@example.com';
-- 使用 / Use:
SELECT * FROM users WHERE email = 'user@example.com';
```

### 问题2：连接数过多 / Too many connections

**症状 / Symptoms:**
```
Error: pq: sorry, too many clients already
```

**解决方案 / Solutions:**

```sql
-- 1. 检查当前连接数 / Check current connections
SELECT count(*) as current_connections, 
       setting::int as max_connections
FROM pg_stat_activity, pg_settings 
WHERE name = 'max_connections'
GROUP BY setting;

-- 2. 查看活动连接 / View active connections
SELECT pid, usename, application_name, state, backend_start, query_start
FROM pg_stat_activity 
ORDER BY backend_start;

-- 3. 终止空闲连接 / Terminate idle connections
SELECT pg_terminate_backend(pid)
FROM pg_stat_activity
WHERE state = 'idle'
  AND backend_start < NOW() - INTERVAL '1 hour';
```

```bash
# 4. 配置连接池 / Configure connection pooling
# 安装pgbouncer / Install pgbouncer
sudo apt-get install pgbouncer

# 5. 增加最大连接数（需要重启）/ Increase max connections (requires restart)
sudo -u postgres psql -c "ALTER SYSTEM SET max_connections = 200;"
sudo systemctl restart postgresql
```

## 📦 安装问题 / Installation Issues

### 问题1：二进制文件无法执行 / Binary file cannot execute

**症状 / Symptoms:**
```bash
$ ./pgcli
bash: ./pgcli: cannot execute binary file: Exec format error
```

**解决方案 / Solutions:**

```bash
# 1. 检查文件架构 / Check file architecture
file pgcli
# 输出示例 / Sample output:
# pgcli: ELF 64-bit LSB executable, x86-64, version 1 (POSIX)

# 2. 检查系统架构 / Check system architecture
uname -m
# 输出示例 / Sample output:
# x86_64

# 3. 下载正确架构的版本 / Download correct architecture version
wget https://github.com/your-org/pgcli/releases/download/v1.0.0/pgcli-linux-arm64
chmod +x pgcli-linux-arm64
mv pgcli-linux-arm64 pgcli
```

### 问题2：权限不足 / Permission denied

**症状 / Symptoms:**
```bash
$ ./pgcli
bash: ./pgcli: Permission denied
```

**解决方案 / Solutions:**

```bash
# 添加执行权限 / Add execute permission
chmod +x pgcli

# 验证权限 / Verify permissions
ls -la pgcli
# 应该显示 / Should show: -rwxr-xr-x ... pgcli
```

### 问题3：依赖库缺失 / Missing dependencies

**症状 / Symptoms:**
```bash
$ ./pgcli
./pgcli: error while loading shared libraries: libc.so.6: cannot open shared object file
```

**解决方案 / Solutions:**

```bash
# 检查依赖库 / Check dependencies
ldd pgcli

# 安装缺失的库 / Install missing libraries
sudo apt-get update
sudo apt-get install libc6-dev

# 使用静态链接版本 / Use statically linked version
wget https://github.com/your-org/pgcli/releases/download/v1.0.0/pgcli-static-linux-amd64
```

## ⚙️ 配置问题 / Configuration Issues

### 问题1：环境变量不生效 / Environment variables not working

**症状 / Symptoms:**
```bash
$ export PGHOST=localhost
$ export PGUSER=myuser
$ pgcli  # 仍然提示输入主机和用户 / Still prompts for host and user
```

**解决方案 / Solutions:**

```bash
# 1. 验证环境变量 / Verify environment variables
env | grep PG

# 2. 确保变量导出 / Ensure variables are exported
export PGHOST=localhost
export PGPORT=5432
export PGUSER=postgres
export PGDATABASE=mydb

# 3. 在shell配置中永久设置 / Set permanently in shell config
echo "export PGHOST=localhost" >> ~/.bashrc
echo "export PGUSER=postgres" >> ~/.bashrc
source ~/.bashrc

# 4. 使用.pgpass文件 / Use .pgpass file
echo "localhost:5432:mydb:myuser:mypassword" >> ~/.pgpass
chmod 600 ~/.pgpass
```

### 问题2：配置文件路径问题 / Configuration file path issues

**解决方案 / Solutions:**

```bash
# 1. 检查配置文件位置 / Check config file location
ls -la ~/.pgcli*
ls -la /etc/pgcli*

# 2. 创建配置目录 / Create config directory
mkdir -p ~/.config/pgcli

# 3. 使用自定义配置路径 / Use custom config path
export PGCLI_CONFIG=~/.config/pgcli/config
```

## 🔧 诊断工具 / Diagnostic Tools

### 启用调试模式 / Enable Debug Mode

```bash
# 设置调试环境变量 / Set debug environment variable
export PGCLI_DEBUG=1
pgcli -host localhost -database mydb -user postgres

# 查看详细连接信息 / View detailed connection info
pgcli -dsn "postgres://user:pass@host/db?application_name=pgcli_debug"
```

### 连接测试脚本 / Connection Test Script

```bash
#!/bin/bash
# 连接诊断脚本 / Connection diagnostic script

HOST="${1:-localhost}"
PORT="${2:-5432}"
USER="${3:-postgres}"
DATABASE="${4:-postgres}"

echo "Testing connection to $HOST:$PORT..."

# 1. 网络连接测试 / Network connectivity test
if nc -zv "$HOST" "$PORT" 2>/dev/null; then
    echo "✓ Network connection successful"
else
    echo "✗ Network connection failed"
    exit 1
fi

# 2. PostgreSQL连接测试 / PostgreSQL connection test
if pgcli -host "$HOST" -port "$PORT" -user "$USER" -database "$DATABASE" -c "SELECT 1" >/dev/null 2>&1; then
    echo "✓ PostgreSQL connection successful"
else
    echo "✗ PostgreSQL connection failed"
    exit 1
fi

# 3. 权限测试 / Permission test
if pgcli -host "$HOST" -port "$PORT" -user "$USER" -database "$DATABASE" -c "SELECT current_user, current_database()" >/dev/null 2>&1; then
    echo "✓ Database access successful"
else
    echo "✗ Database access failed"
fi

echo "Connection diagnostic completed"
```

### 性能分析脚本 / Performance Analysis Script

```bash
#!/bin/bash
# 性能诊断脚本 / Performance diagnostic script

DSN="$1"

if [ -z "$DSN" ]; then
    echo "Usage: $0 <dsn>"
    exit 1
fi

echo "Performance diagnostic for: $DSN"

# 1. 连接数检查 / Connection count check
echo "=== Connection Status ==="
pgcli -dsn "$DSN" -c "
SELECT 
    count(*) as current_connections,
    setting::int as max_connections,
    setting::int - count(*) as available_connections
FROM pg_stat_activity, pg_settings 
WHERE name = 'max_connections'
GROUP BY setting;"

# 2. 数据库大小 / Database sizes
echo "=== Database Sizes ==="
pgcli -dsn "$DSN" -c "
SELECT 
    datname,
    pg_size_pretty(pg_database_size(datname)) as size
FROM pg_database 
ORDER BY pg_database_size(datname) DESC;"

# 3. 最大表 / Largest tables
echo "=== Largest Tables ==="
pgcli -dsn "$DSN" -c "
SELECT 
    schemaname,
    tablename,
    pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE schemaname = 'public'
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC 
LIMIT 10;"

echo "Performance diagnostic completed"
```

## 📞 获得帮助 / Getting Help

### 收集诊断信息 / Collecting Diagnostic Information

提交bug报告时，请包含以下信息：

When reporting bugs, please include the following information:

```bash
# 1. pgcli版本 / pgcli version
./pgcli --version

# 2. 系统信息 / System information
uname -a
cat /etc/os-release

# 3. Go版本（如果从源码构建）/ Go version (if building from source)
go version

# 4. PostgreSQL版本 / PostgreSQL version
pgcli -c "SELECT version();"

# 5. 连接字符串（隐藏敏感信息）/ Connection string (hide sensitive info)
# 例如 / Example: postgres://user:***@host:5432/database

# 6. 错误日志 / Error logs
pgcli -dsn "your-connection-string" 2>&1 | tee pgcli-error.log
```

### 常用资源 / Common Resources

- **GitHub Issues**: https://github.com/your-org/pgcli/issues
- **用户指南 / User Guide**: [user-guide-zh.md](user-guide-zh.md)
- **命令参考 / Command Reference**: [commands.md](commands.md)
- **开发文档 / Development**: [development.md](development.md)

### 社区支持 / Community Support

- **GitHub讨论区 / GitHub Discussions**: 一般问题和讨论 / General questions and discussions
- **Stack Overflow**: 标签 `pgcli` / Tag `pgcli`
- **PostgreSQL社区论坛 / PostgreSQL Community**: https://www.postgresql.org/community/

---

如果本指南没有解决你的问题，请在GitHub上创建issue并提供详细的错误信息和环境描述。

If this guide doesn't solve your problem, please create an issue on GitHub with detailed error information and environment description.