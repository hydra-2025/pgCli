# 贡献指南 / Contributing Guide

感谢你对PostgreSQL CLI客户端项目的关注！我们欢迎各种形式的贡献。

Thank you for your interest in the PostgreSQL CLI Client project! We welcome all forms of contributions.

## 📖 目录 / Table of Contents

- [贡献方式 / Ways to Contribute](#贡献方式--ways-to-contribute)
- [开始之前 / Before You Start](#开始之前--before-you-start)
- [提交问题 / Reporting Issues](#提交问题--reporting-issues)
- [提交代码 / Contributing Code](#提交代码--contributing-code)
- [代码审查 / Code Review Process](#代码审查--code-review-process)
- [社区指导原则 / Community Guidelines](#社区指导原则--community-guidelines)

## 🤝 贡献方式 / Ways to Contribute

### 代码贡献 / Code Contributions
- 🐛 修复bug / Bug fixes
- ✨ 添加新功能 / New features
- ⚡ 性能改进 / Performance improvements
- 🔧 重构代码 / Code refactoring

### 非代码贡献 / Non-Code Contributions
- 📝 改进文档 / Documentation improvements
- 🌐 翻译 / Translations
- 🧪 测试和报告bug / Testing and bug reports
- 💡 功能建议 / Feature suggestions
- 📢 推广项目 / Project promotion

## 🚀 开始之前 / Before You Start

### 1. 了解项目 / Understand the Project

```bash
# 阅读项目文档 / Read project documentation
- README.md           # 项目概述 / Project overview
- docs/user-guide.md  # 用户指南 / User guide
- docs/development.md # 开发指南 / Development guide
- docs/architecture.md # 架构设计 / Architecture design
```

### 2. 搭建开发环境 / Setup Development Environment

```bash
# 克隆项目 / Clone project
git clone https://github.com/your-org/pgcli.git
cd pgcli

# 安装依赖 / Install dependencies
go mod download

# 运行测试确保环境正常 / Run tests to ensure environment works
make test-unit
```

### 3. 查找任务 / Find Tasks

查看以下地方寻找贡献机会：

Check these places for contribution opportunities:

- [Issues标记为"good first issue"](https://github.com/your-org/pgcli/labels/good%20first%20issue) / Issues labeled "good first issue"
- [Issues标记为"help wanted"](https://github.com/your-org/pgcli/labels/help%20wanted) / Issues labeled "help wanted"
- [项目路线图](docs/roadmap.md) / [Project Roadmap](docs/roadmap.md)
- [讨论区](https://github.com/your-org/pgcli/discussions) / [Discussions](https://github.com/your-org/pgcli/discussions)

## 🐛 提交问题 / Reporting Issues

### Bug报告 / Bug Reports

使用[Bug报告模板](.github/ISSUE_TEMPLATE/bug_report.md)提交：

Use the [Bug Report Template](.github/ISSUE_TEMPLATE/bug_report.md) to submit:

```markdown
**描述bug / Describe the bug**
简短清晰的bug描述
A clear and concise description of what the bug is.

**重现步骤 / To Reproduce**
1. 执行 '...' / Go to '...'
2. 点击 '....' / Click on '....'
3. 滚动到 '....' / Scroll down to '....'
4. 看到错误 / See error

**期望行为 / Expected behavior**
期望发生什么的清晰描述
A clear and concise description of what you expected to happen.

**环境信息 / Environment**
- OS: [如 Ubuntu 20.04] / [e.g. Ubuntu 20.04]
- pgcli版本 / pgcli version: [如 v1.0.0] / [e.g. v1.0.0]
- PostgreSQL版本 / PostgreSQL version: [如 13.8] / [e.g. 13.8]
- Go版本 / Go version: [如 1.19] / [e.g. 1.19]
```

### 功能请求 / Feature Requests

使用[功能请求模板](.github/ISSUE_TEMPLATE/feature_request.md)：

Use the [Feature Request Template](.github/ISSUE_TEMPLATE/feature_request.md):

```markdown
**功能描述 / Feature Description**
你希望添加什么功能？
What feature would you like to see added?

**问题解决 / Problem Solving**
这个功能解决什么问题？
What problem does this feature solve?

**建议解决方案 / Suggested Solution**
你认为应该如何实现？
How do you think this should be implemented?

**替代方案 / Alternatives**
你考虑过其他解决方案吗？
Have you considered alternative solutions?
```

## 💻 提交代码 / Contributing Code

### 1. Fork和克隆 / Fork and Clone

```bash
# 在GitHub上Fork项目 / Fork the project on GitHub
# 然后克隆你的fork / Then clone your fork
git clone https://github.com/yourusername/pgcli.git
cd pgcli

# 添加上游仓库 / Add upstream repository
git remote add upstream https://github.com/original-org/pgcli.git
```

### 2. 创建分支 / Create Branch

```bash
# 从main分支创建功能分支 / Create feature branch from main
git checkout -b feature/awesome-new-feature

# 分支命名约定 / Branch naming convention:
feature/feature-name    # 新功能 / New features
fix/bug-description     # Bug修复 / Bug fixes
docs/documentation-update # 文档更新 / Documentation updates
refactor/code-improvement # 重构 / Refactoring
```

### 3. 编写代码 / Write Code

遵循[开发指南](docs/development.md)中的代码规范：

Follow coding standards from [Development Guide](docs/development.md):

```go
// ✅ 好的示例 / Good example
func (c *Client) Execute(query string) *QueryResult {
    // 输入验证 / Input validation
    query = strings.TrimSpace(query)
    if query == "" {
        return &QueryResult{
            Error: fmt.Errorf("empty query"),
        }
    }

    // 记录调试信息 / Log debug info
    debugLog("Executing query: %s", query)

    // 执行查询 / Execute query
    return c.executeQuery(query)
}
```

### 4. 编写测试 / Write Tests

为新功能或修复添加测试：

Add tests for new features or fixes:

```go
func TestClient_Execute_EmptyQuery(t *testing.T) {
    client := &Client{}
    
    result := client.Execute("")
    
    if result.Error == nil {
        t.Error("Expected error for empty query")
    }
    
    if result.Error.Error() != "empty query" {
        t.Errorf("Expected 'empty query' error, got %v", result.Error)
    }
}
```

### 5. 运行测试 / Run Tests

```bash
# 代码格式化 / Format code
go fmt ./...

# 代码检查 / Lint code
make lint

# 运行所有测试 / Run all tests
make test

# 检查测试覆盖率 / Check test coverage
make coverage
```

### 6. 提交更改 / Commit Changes

使用[约定式提交](https://www.conventionalcommits.org/)格式：

Use [Conventional Commits](https://www.conventionalcommits.org/) format:

```bash
# 好的提交信息示例 / Good commit message examples
git commit -m "feat(database): add connection pooling support

- Implement configurable connection pool
- Add connection timeout and retry logic
- Improve concurrent query performance by 40%

Closes #123"

git commit -m "fix(config): handle empty DSN string gracefully

When DSN is empty, fall back to individual connection parameters
instead of returning parsing error.

Fixes #456"

git commit -m "docs(readme): add ARM64 installation instructions

Add specific steps for ARM64 architecture deployment
and common troubleshooting tips.

Co-authored-by: Jane Doe <jane@example.com>"
```

### 7. 推送和创建PR / Push and Create PR

```bash
# 推送到你的fork / Push to your fork
git push origin feature/awesome-new-feature

# 在GitHub上创建Pull Request / Create Pull Request on GitHub
```

## 🔍 代码审查 / Code Review Process

### PR要求 / PR Requirements

在提交PR之前，确保：

Before submitting a PR, ensure:

- [ ] 代码遵循项目规范 / Code follows project standards
- [ ] 添加了适当的测试 / Added appropriate tests
- [ ] 所有测试通过 / All tests pass
- [ ] 文档已更新（如需要）/ Documentation updated (if needed)
- [ ] 提交信息清晰描述性 / Commit messages are clear and descriptive
- [ ] 没有合并冲突 / No merge conflicts

### PR模板 / PR Template

```markdown
## 更改概述 / Summary of Changes
简要描述这个PR的内容
Brief description of what this PR does

## 更改类型 / Type of Change
- [ ] 🐛 Bug修复 / Bug fix
- [ ] ✨ 新功能 / New feature  
- [ ] 💥 破坏性更改 / Breaking change
- [ ] 📝 文档更新 / Documentation update
- [ ] 🔧 重构 / Refactoring

## 测试计划 / Test Plan
- [ ] 单元测试通过 / Unit tests pass
- [ ] 集成测试通过 / Integration tests pass
- [ ] 手动测试步骤：/ Manual testing steps:
  1. ...
  2. ...

## 相关Issue / Related Issues
Closes #123
Fixes #456

## 截图 / Screenshots
如果是UI相关更改，请提供截图
If UI changes, please provide screenshots

## 检查清单 / Checklist
- [ ] 我的代码遵循项目的代码规范 / My code follows the project's style guidelines
- [ ] 我已经对我的代码进行了自我审查 / I have performed a self-review of my code
- [ ] 我已经添加了解释我的更改的注释 / I have commented my code, particularly in hard-to-understand areas
- [ ] 我已经更新了相关文档 / I have updated relevant documentation
- [ ] 我的更改不会产生新的警告 / My changes generate no new warnings
- [ ] 我已经添加了证明我的修复有效或功能有效的测试 / I have added tests that prove my fix is effective or that my feature works
```

### 审查流程 / Review Process

1. **自动检查 / Automated Checks**
   - CI/CD流水线运行 / CI/CD pipeline runs
   - 代码质量检查 / Code quality checks
   - 安全扫描 / Security scanning

2. **人工审查 / Manual Review**
   - 至少一个维护者审查 / At least one maintainer review
   - 代码质量和设计反馈 / Code quality and design feedback
   - 功能和逻辑验证 / Functionality and logic verification

3. **合并要求 / Merge Requirements**
   - 所有检查通过 / All checks pass
   - 至少一个批准 / At least one approval
   - 解决所有审查意见 / All review comments addressed

## 📋 社区指导原则 / Community Guidelines

### 行为准则 / Code of Conduct

我们致力于为每个人提供友好、安全和受欢迎的环境。

We are committed to providing a friendly, safe and welcoming environment for everyone.

#### 我们的标准 / Our Standards

**积极行为包括：/ Positive behaviors include:**

- 使用友好和包容的语言 / Using welcoming and inclusive language
- 尊重不同的观点和经验 / Being respectful of differing viewpoints and experiences
- 优雅地接受建设性批评 / Gracefully accepting constructive criticism
- 专注于对社区最有利的事情 / Focusing on what is best for the community
- 对其他社区成员表现出同理心 / Showing empathy towards other community members

**不可接受的行为包括：/ Unacceptable behaviors include:**

- 使用性化语言或图像 / The use of sexualized language or imagery
- 人身攻击或政治攻击 / Personal or political attacks
- 公开或私人骚扰 / Public or private harassment
- 未经许可发布他人信息 / Publishing others' private information without permission

### 沟通方式 / Communication

#### 中文社区 / Chinese Community
- 使用友好、专业的语言 / Use friendly, professional language
- 提供详细的问题描述和环境信息 / Provide detailed problem descriptions and environment info
- 耐心等待回复，维护者也需要时间 / Be patient with responses, maintainers need time too

#### English Community
- Use clear, concise English
- Be respectful of non-native speakers
- Provide context and examples when asking questions

### 获得帮助 / Getting Help

如果你需要帮助：

If you need help:

1. **查看现有文档 / Check existing documentation**
   - [用户指南](docs/user-guide-zh.md) / [User Guide](docs/user-guide.md)
   - [FAQ](docs/faq.md)
   - [故障排除](docs/troubleshooting.md) / [Troubleshooting](docs/troubleshooting.md)

2. **搜索现有issues / Search existing issues**
   - 你的问题可能已经被报告或解决 / Your issue might already be reported or solved

3. **参与讨论 / Join discussions**
   - [GitHub讨论区](https://github.com/your-org/pgcli/discussions) / [GitHub Discussions](https://github.com/your-org/pgcli/discussions)

4. **联系维护者 / Contact maintainers**
   - 通过GitHub issues / Via GitHub issues
   - 社区论坛 / Community forums

## 🎯 特殊贡献机会 / Special Contribution Opportunities

### 适合新手 / Good for Beginners

- 修复文档中的拼写错误 / Fix typos in documentation
- 改进错误信息的清晰度 / Improve error message clarity
- 添加更多测试用例 / Add more test cases
- 翻译文档到其他语言 / Translate documentation to other languages

### 中级贡献者 / Intermediate Contributors

- 实现新的SQL功能支持 / Implement new SQL feature support
- 改进性能和内存使用 / Improve performance and memory usage
- 添加新的输出格式 / Add new output formats
- 改进错误处理 / Improve error handling

### 高级贡献者 / Advanced Contributors

- 设计和实现主要新功能 / Design and implement major new features
- 重构核心架构 / Refactor core architecture
- 性能优化和基准测试 / Performance optimization and benchmarking
- 安全审计和改进 / Security audit and improvements

## 📞 联系我们 / Contact Us

- **GitHub Issues**: 报告bug和功能请求 / Report bugs and feature requests
- **GitHub Discussions**: 一般讨论和问题 / General discussions and questions
- **Email**: maintainers@example.com (重要事项) / (important matters)

感谢你的贡献！🎉

Thank you for your contributions! 🎉