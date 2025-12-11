# Liquibase-Go 文档

欢迎查阅 Liquibase-Go 的文档！

## 📚 文档索引

### 入门指南

- **[主 README](../README.md)** - 项目概述、快速开始、基本使用
  - 安装说明
  - 快速开始示例
  - 变更日志格式说明
  - 常见问题

### 架构与设计

- **[架构设计](./architecture.md)** - 系统架构和设计决策
  - 整体架构图
  - 核心组件详解
  - 插件系统设计
  - 数据库表设计
  - 错误处理策略
  - 性能优化

### 插件开发

- **[插件开发指南](./plugin-development.md)** - 如何开发数据库适配器插件
  - 插件工作原理
  - 开发步骤详解
  - 接口方法实现
  - 数据库特定注意事项
  - 测试策略
  - 完整示例

- **[插件目录 README](../plugins/README.md)** - 可用插件列表和使用说明
  - PostgreSQL 插件
  - MySQL 插件
  - 插件架构概述

## 🎯 快速导航

### 我想...

**开始使用 Liquibase-Go**
→ 阅读 [主 README](../README.md) 的快速开始部分

**了解系统如何工作**
→ 阅读 [架构设计](./architecture.md)

**开发新的数据库插件**
→ 阅读 [插件开发指南](./plugin-development.md)

**查看可用的数据库插件**
→ 阅读 [插件目录 README](../plugins/README.md)

**查看示例代码**
→ 查看 [examples 目录](../examples/)

## 📖 核心概念

### 变更集 (Changeset)

变更集是数据库迁移的基本单位，每个变更集包含：
- **ID**: 唯一标识符
- **Author**: 作者名称
- **SQL**: 要执行的 SQL 语句
- **Comment**: 描述（可选）
- **Preconditions**: 前置条件（可选）

### 插件系统

Liquibase-Go 使用插件化架构支持多种数据库：

```
用户代码
    ↓ (导入插件)
Plugin init() 函数
    ↓ (自动注册)
全局注册表
    ↓ (查找)
数据库适配器
```

### 分布式锁

使用数据库锁机制防止并发迁移：
- 执行前获取锁
- 执行完成后释放锁
- 超时机制防止死锁

### MD5 校验

通过 MD5 校验和检测变更集内容修改：
- 首次执行时计算并保存 MD5
- 再次执行时比对 MD5
- MD5 不匹配时发出警告

## 🔧 开发资源

### 示例代码

- [基础示例](../examples/basic/) - 最简单的使用示例

### 测试

```bash
# 运行所有测试
go test ./...

# 运行特定包的测试
go test ./pkg/liquibase -v
go test ./plugins/postgres -v

# 运行集成测试（需要真实数据库）
go test ./plugins/postgres -tags=integration -v
```

### 代码格式化

```bash
# 格式化所有代码
go fmt ./...

# 检查代码
go vet ./...
```

## 🤝 贡献

欢迎贡献！请参考：

1. [主 README](../README.md) 的贡献部分
2. [插件开发指南](./plugin-development.md) 如果你想贡献新插件

## 📝 变更日志格式参考

### 最小示例

```sql
--liquibase formatted sql

--changeset author:1
CREATE TABLE users (id INT PRIMARY KEY);
```

### 完整示例

```sql
--liquibase formatted sql

--changeset admin:1
--comment 创建用户表
--preconditions onFail:MARK_RAN onError:HALT
--precondition-sql-check expectedResult:0 SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'users'
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

--changeset admin:2
--comment 添加索引
CREATE INDEX idx_users_email ON users(email);
```

## 🔗 外部资源

- [Liquibase 官方文档](https://www.liquibase.org/)
- [Go database/sql 包](https://pkg.go.dev/database/sql)
- [Go 项目布局标准](https://github.com/golang-standards/project-layout)

## 📧 获取帮助

如果你遇到问题：

1. 查看 [常见问题](../README.md#常见问题)
2. 查看 [GitHub Issues](https://github.com/zhihuihu/liquibase-go/issues)
3. 提交新的 Issue

---

**最后更新**: 2025-12-11
