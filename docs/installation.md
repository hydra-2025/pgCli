# 安装指南 / Installation Guide

PostgreSQL CLI客户端安装和配置的完整指南。

This guide walks you through different ways to install and setup PostgreSQL CLI Client (pgcli).

## 📦 预编译二进制文件（推荐）/ Pre-built Binaries (Recommended)

最快的入门方式是使用预编译的二进制文件。

The fastest way to get started is using pre-built binaries.

### 从发布页面下载 / Download from Releases

1. 访问[发布页面](https://github.com/your-org/pgcli/releases) / Go to the [Releases page](https://github.com/your-org/pgcli/releases)
2. 为您的平台下载二进制文件：/ Download the binary for your platform:
   - `pgcli-linux-arm64` - Linux ARM64（服务器、树莓派）/ Linux ARM64 (servers, Raspberry Pi)
   - `pgcli-linux-amd64` - Linux AMD64（大多数Linux系统）/ Linux AMD64 (most Linux systems)
   - `pgcli-darwin-arm64` - macOS Apple Silicon（M1/M2）/ macOS Apple Silicon (M1/M2)
   - `pgcli-darwin-amd64` - macOS Intel
   - `pgcli-windows-amd64.exe` - Windows 64位 / Windows 64-bit

### Linux安装 / Linux Installation

```bash
# ARM64服务器（推荐用于您的使用场景）/ ARM64 servers (recommended for your use case)
wget https://github.com/your-org/pgcli/releases/latest/download/pgcli-linux-arm64
sudo mv pgcli-linux-arm64 /usr/local/bin/pgcli
sudo chmod +x /usr/local/bin/pgcli

# AMD64系统 / AMD64 systems
wget https://github.com/your-org/pgcli/releases/latest/download/pgcli-linux-amd64
sudo mv pgcli-linux-amd64 /usr/local/bin/pgcli
sudo chmod +x /usr/local/bin/pgcli

# 验证安装 / Verify installation
pgcli --help
```

### macOS安装 / macOS Installation

```bash
# Apple Silicon（M1/M2）/ Apple Silicon (M1/M2)
curl -L -o pgcli https://github.com/your-org/pgcli/releases/latest/download/pgcli-darwin-arm64
chmod +x pgcli
sudo mv pgcli /usr/local/bin/

# Intel Mac
curl -L -o pgcli https://github.com/your-org/pgcli/releases/latest/download/pgcli-darwin-amd64
chmod +x pgcli
sudo mv pgcli /usr/local/bin/

# 验证安装 / Verify installation
pgcli --help
```

### Windows安装 / Windows Installation

1. 下载`pgcli-windows-amd64.exe` / Download `pgcli-windows-amd64.exe`
2. 重命名为`pgcli.exe` / Rename to `pgcli.exe`
3. 移动到PATH环境变量中的目录 / Move to a directory in your PATH
4. 或创建批处理文件包装器 / Or create a batch file wrapper

## 🔨 从源码构建 / Build from Source

### 前置要求 / Prerequisites

- Go 1.19或更高版本 / Go 1.19 or later
- Git

### 构建步骤 / Build Steps

```bash
# 克隆仓库 / Clone the repository
git clone https://github.com/your-org/pgcli.git
cd pgcli

# 为当前平台构建 / Build for current platform
go build -o pgcli

# 或使用构建脚本构建所有平台 / Or use the build script for all platforms
./build.sh build

# 安装到系统PATH / Install to system PATH
sudo mv pgcli /usr/local/bin/
```

### 交叉编译 / Cross-compilation

```bash
# 为特定平台构建 / Build for specific platforms
GOOS=linux GOARCH=arm64 go build -o pgcli-linux-arm64
GOOS=linux GOARCH=amd64 go build -o pgcli-linux-amd64
GOOS=darwin GOARCH=arm64 go build -o pgcli-darwin-arm64
GOOS=darwin GOARCH=amd64 go build -o pgcli-darwin-amd64
GOOS=windows GOARCH=amd64 go build -o pgcli-windows-amd64.exe
```


## 📋 系统要求 / System Requirements

### 最低要求 / Minimum Requirements

- **操作系统 / OS**: Linux（任意发行版）、macOS 10.12+、Windows 10+ / Linux (any distribution), macOS 10.12+, Windows 10+
- **架构 / Architecture**: AMD64或ARM64 / AMD64 or ARM64
- **内存 / Memory**: 最低10MB RAM / 10MB RAM minimum
- **磁盘 / Disk**: 5MB磁盘空间 / 5MB disk space
- **网络 / Network**: 访问PostgreSQL服务器（默认端口5432）/ Access to PostgreSQL server (port 5432 by default)

### 支持的PostgreSQL版本 / Supported PostgreSQL Versions

- PostgreSQL 9.6+
- PostgreSQL 10, 11, 12, 13, 14, 15, 16
- Amazon RDS PostgreSQL
- Azure Database for PostgreSQL
- Google Cloud SQL for PostgreSQL
- CockroachDB（基本支持）/ CockroachDB (basic support)

## ⚙️ 安装后设置 / Post-Installation Setup

### 验证安装 / Verify Installation

```bash
# 检查版本和帮助 / Check version and help
pgcli --help

# 测试连接（替换为您的详细信息）/ Test connection (replace with your details)
pgcli -host localhost -database postgres -user postgres
```

### Shell自动完成（可选）/ Shell Completion (Optional)

#### Bash

```bash
# 添加到~/.bashrc / Add to ~/.bashrc
echo 'complete -C pgcli pgcli' >> ~/.bashrc
source ~/.bashrc
```

#### Zsh

```bash
# 添加到~/.zshrc / Add to ~/.zshrc
echo 'autoload -U +X bashcompinit && bashcompinit' >> ~/.zshrc
echo 'complete -C pgcli pgcli' >> ~/.zshrc
source ~/.zshrc
```

### 环境变量 / Environment Variables

设置常用的连接参数：/ Set commonly used connection parameters:

```bash
# 添加到~/.bashrc或~/.zshrc / Add to ~/.bashrc or ~/.zshrc
export PGHOST=localhost
export PGPORT=5432
export PGUSER=postgres
export PGDATABASE=mydb
export PGSSLMODE=prefer

# 用于pgcli测试 / For pgcli testing
export TEST_DATABASE_URL="postgres://user:pass@localhost:5432/test_db"
```

## 🔧 配置 / Configuration

### 基本配置 / Basic Configuration

创建配置文件（可选）：/ Create a config file (optional):

```bash
# Create config directory
mkdir -p ~/.config/pgcli

# Create basic config
cat > ~/.config/pgcli/config.yaml << EOF
default:
  host: localhost
  port: 5432
  user: postgres
  sslmode: prefer
  
profiles:
  local:
    host: localhost
    database: development
    
  staging:
    host: staging.example.com
    database: staging_db
    sslmode: require
    
  production:
    host: prod.example.com
    database: prod_db
    sslmode: require
EOF
```

### SSL Configuration

For secure connections:

```bash
# Require SSL
pgcli -host example.com -database mydb -sslmode require

# With client certificates
pgcli -dsn "postgres://user@host/db?sslmode=require&sslcert=client.crt&sslkey=client.key&sslrootcert=ca.crt"
```

## 🚨 Troubleshooting Installation

### Common Issues

**Permission Denied**
```bash
# Fix permissions
chmod +x pgcli
```

**Command Not Found**
```bash
# Check if binary is in PATH
which pgcli
echo $PATH

# Add to PATH
export PATH=$PATH:/usr/local/bin
```

**Connection Refused**
```bash
# Check PostgreSQL is running
pg_ctl status
systemctl status postgresql

# Check network connectivity
telnet hostname 5432
```

**SSL/TLS Issues**
```bash
# Test without SSL first
pgcli -host hostname -database db -sslmode disable

# Check SSL configuration
openssl s_client -connect hostname:5432 -starttls postgres
```

### 获得帮助 / Getting Help

如果您遇到问题：/ If you encounter issues:

1. 查看我们的[故障排除指南](troubleshooting.md) / Check our [Troubleshooting Guide](troubleshooting.md)
2. 搜索[现有问题](https://github.com/your-org/pgcli/issues) / Search [existing issues](https://github.com/your-org/pgcli/issues)
3. 创建[新问题](https://github.com/your-org/pgcli/issues/new) / Create a [new issue](https://github.com/your-org/pgcli/issues/new)
4. 加入我们的[社区讨论](https://github.com/your-org/pgcli/discussions) / Join our [community discussions](https://github.com/your-org/pgcli/discussions)

## ✅ 验证清单 / Verification Checklist

安装后，验证一切正常工作：/ After installation, verify everything works:

- [ ] `pgcli --help` 显示使用信息 / shows usage information
- [ ] `pgcli -host localhost -database postgres` 成功连接 / connects successfully
- [ ] 交互模式使用`\h`命令正常工作 / Interactive mode works with `\h` command
- [ ] 单个命令执行正常：/ Single command execution works: `pgcli -c "SELECT version()"`
- [ ] 与您的服务器SSL连接正常 / SSL connection works with your server
- [ ] 特殊命令正常工作：/ Special commands work: `\d`, `\dt`, `\l`

恭喜！您已经准备好使用pgcli了。接下来，查看[用户指南](user-guide.md)以了解如何使用所有功能。

Congratulations! You're ready to use pgcli. Next, check out the [User Guide](user-guide.md) to learn how to use all features.