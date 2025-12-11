# Liquibase-Go

一个用 Go 语言实现的轻量级数据库迁移工具，灵感来自 Liquibase，支持多种数据库类型。使用 SQL 文件格式，通过特殊注释标记变更集。

## ✨ 特性

- ✅ **SQL 文件格式**: 使用标准 SQL 文件，通过注释标记变更集
- ✅ **插件化架构**: 灵活的数据库适配器插件系统
- ✅ **多数据库支持**: PostgreSQL、MySQL（可轻松扩展支持更多数据库）
- ✅ **变更集管理**: 跟踪和执行数据库变更集
- ✅ **分布式锁**: 防止并发迁移冲突
- ✅ **MD5 校验**: 检测变更集内容修改
- ✅ **前置条件**: 支持条件执行和错误处理
- ✅ **连接池配置**: 灵活的数据库连接池设置
- ✅ **自定义日志**: 支持自定义日志实现

## 📦 安装

```bash
go get github.com/zhihuihu/liquibase-go
```

## 🚀 快速开始

### 基本使用

```go
package main

import (
    "log"
    "github.com/zhihuihu/liquibase-go/pkg/liquibase"
    
    // 导入需要的数据库插件（通过 init() 函数自动注册）
    _ "github.com/zhihuihu/liquibase-go/plugins/postgres"
    // _ "github.com/zhihuihu/liquibase-go/plugins/mysql"
)

func main() {
    // 创建配置
    config := &liquibase.Config{
        DSN:          "postgres://user:password@localhost:5432/dbname?sslmode=disable",
        DatabaseType: "postgres", // 或 "mysql"
        LogLevel:     liquibase.INFO,
    }

    // 创建管理器
    manager, err := liquibase.NewManager(config)
    if err != nil {
        log.Fatalf("创建管理器失败: %v", err)
    }
    defer manager.Close()

    // 执行迁移
    if err := manager.ExecuteChangeLogFile("changelog.sql"); err != nil {
        log.Fatalf("执行迁移失败: %v", err)
    }

    log.Println("迁移成功完成！")
}
```

### 从字符串执行迁移

```go
changeLogSQL := `--liquibase formatted sql

--changeset developer:1
--comment 创建用户表
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL,
    email VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

--changeset developer:2
--comment 添加索引
CREATE INDEX idx_users_username ON users(username);
`

err := manager.ExecuteChangeLog(changeLogSQL, "changelog.sql")
if err != nil {
    log.Fatalf("执行迁移失败: %v", err)
}
```

### 高级配置

```go
import "time"

config := &liquibase.Config{
    DSN:             "postgres://user:password@localhost:5432/dbname",
    DatabaseType:    "postgres",
    LogLevel:        liquibase.DEBUG,
    MaxOpenConns:    50,              // 最大打开连接数
    MaxIdleConns:    10,              // 最大空闲连接数
    ConnMaxLifetime: 30 * time.Minute, // 连接最大生命周期
}
```

### 自定义日志

```go
type MyLogger struct{}

func (l *MyLogger) Debug(msg string, args ...interface{}) {
    // 自定义调试日志实现
}

func (l *MyLogger) Info(msg string, args ...interface{}) {
    // 自定义信息日志实现
}

func (l *MyLogger) Warning(msg string, args ...interface{}) {
    // 自定义警告日志实现
}

func (l *MyLogger) Error(msg string, args ...interface{}) {
    // 自定义错误日志实现
}

func (l *MyLogger) Fatalf(format string, v ...interface{}) {
    // 自定义致命错误日志实现
}

config := &liquibase.Config{
    DSN:    "postgres://...",
    Logger: &MyLogger{},
}
```

## 📝 变更日志格式

### 文件头

每个 SQL 变更日志文件必须以以下声明开头：

```sql
--liquibase formatted sql
```

### 基本变更集

```sql
--liquibase formatted sql

--changeset developer:1
--comment 创建示例表
CREATE TABLE example (
    id INT PRIMARY KEY,
    name VARCHAR(100)
);

--changeset developer:2
--comment 添加新列
ALTER TABLE example ADD COLUMN email VARCHAR(100);
```

### 变更集格式说明

- `--changeset author:id`: 定义变更集，格式为 `作者:ID`
- `--comment 说明`: 变更集的描述（可选）
- 后续行为 SQL 语句，直到下一个 `--changeset` 或文件结束

### 带前置条件的变更集

```sql
--changeset developer:3
--comment 条件创建表
--preconditions onFail:MARK_RAN onError:MARK_RAN
--precondition-sql-check expectedResult:0 SELECT COUNT(*) FROM information_schema.tables WHERE table_name = 'example'
CREATE TABLE example (
    id INT PRIMARY KEY,
    name VARCHAR(100)
);
```

### 前置条件说明

- `--preconditions`: 定义前置条件行为
  - `onFail:MARK_RAN`: 前置条件失败时标记为已执行
  - `onError:MARK_RAN`: 执行出错时标记为已执行
- `--precondition-sql-check`: SQL 检查条件
  - `expectedResult:N`: 期望的查询结果值
  - 后跟 SELECT 查询语句

### 完整示例

```sql
--liquibase formatted sql

--changeset admin:1
--comment 创建用户表
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username VARCHAR(50) NOT NULL UNIQUE,
    email VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

--changeset admin:2
--comment 创建订单表
CREATE TABLE orders (
    id SERIAL PRIMARY KEY,
    user_id INT NOT NULL,
    total_amount DECIMAL(10, 2),
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (user_id) REFERENCES users(id)
);

--changeset admin:3
--comment 添加索引
CREATE INDEX idx_orders_user_id ON orders(user_id);
CREATE INDEX idx_users_email ON users(email);
```

## 🏗️ 架构设计

### 插件化架构

本项目采用插件化架构，数据库适配器通过 `init()` 函数自动注册：

```
┌─────────────────────────────────────────────────────┐
│                  pkg/liquibase                      │
│  ┌──────────────────────────────────────────────┐  │
│  │  Manager (公共 API)                           │  │
│  │  - NewManager()                               │  │
│  │  - ExecuteChangeLog()                         │  │
│  │  - ExecuteChangeLogFile()                     │  │
│  │  - GetStatus()                                │  │
│  │                                               │  │
│  │  Plugin Registry (插件注册表)                 │  │
│  │  - RegisterAdapter()                          │  │
│  │  - GetAdapter()                               │  │
│  └──────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘
                        │
                        ▼
┌─────────────────────────────────────────────────────┐
│              pkg/liquibase/executor                 │
│  ┌──────────────────────────────────────────────┐  │
│  │  Executor (执行引擎)                          │  │
│  │  - ExecuteChangeset()                         │  │
│  │  - AcquireLock()                              │  │
│  │  - ReleaseLock()                              │  │
│  └──────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────┘
                        │
        ┌───────────────┴───────────────┐
        ▼                               ▼
┌──────────────────┐          ┌──────────────────┐
│ plugins/postgres │          │  plugins/mysql   │
│                  │          │                  │
│ - plugin.go      │          │ - plugin.go      │
│   (init 注册)    │          │   (init 注册)    │
│ - postgres.go    │          │ - mysql.go       │
│ - postgres_test  │          │ - mysql_test     │
└──────────────────┘          └──────────────────┘
```

### 核心组件

#### 1. Manager (`pkg/liquibase`)
- **职责**: 提供用户友好的公共 API
- **功能**: 
  - 配置管理
  - 日志初始化
  - 协调执行器和解析器
  - 插件注册表管理

#### 2. Executor (`pkg/liquibase`)
- **职责**: 执行迁移逻辑
- **功能**:
  - 变更集执行
  - 分布式锁管理
  - MD5 校验
  - 前置条件检查

#### 3. DatabaseAdapter (`pkg/liquibase`)
- **职责**: 定义数据库操作接口
- **方法**:
  - `InitializeChangeLog()`: 初始化变更日志表
  - `InitializeLock()`: 初始化锁表
  - `AcquireLock()`: 获取分布式锁
  - `ReleaseLock()`: 释放分布式锁
  - `ExecuteSQL()`: 执行 SQL 语句
  - `ChangesetExists()`: 检查变更集是否已执行
  - `RecordChangeset()`: 记录变更集执行

#### 4. Parser (`internal/parser`)
- **职责**: 解析 SQL 格式的变更日志
- **功能**:
  - SQL 文件解析
  - 注释标记识别
  - 变更集提取
  - 前置条件解析

## 🔌 开发数据库插件

### 插件工作原理

数据库插件通过 Go 的 `init()` 函数机制自动注册。当你导入插件包时，`init()` 函数会在程序启动时自动执行，将适配器注册到全局注册表中。

```go
// plugins/mysql/plugin.go
package mysql

import "github.com/zhihuihu/liquibase-go/pkg/liquibase"

func init() {
    // 自动注册 MySQL 适配器
    liquibase.RegisterAdapter("mysql", newAdapter)
}

func newAdapter(dsn string, poolConfig *liquibase.PoolConfig) (liquibase.DatabaseAdapter, error) {
    return NewMySQLAdapterWithConfig(dsn, poolConfig)
}
```

### 使用插件

只需使用 blank import (`_`) 导入插件包：

```go
import (
    _ "github.com/zhihuihu/liquibase-go/plugins/postgres"  // 自动注册
    _ "github.com/zhihuihu/liquibase-go/plugins/mysql"     // 自动注册
)
```

### 创建新的数据库插件

#### 步骤 1: 创建插件目录

```bash
mkdir -p plugins/sqlite
cd plugins/sqlite
```

#### 步骤 2: 实现 DatabaseAdapter 接口

```go
// plugins/sqlite/sqlite.go
package sqlite

import (
    "database/sql"
    "github.com/zhihuihu/liquibase-go/pkg/liquibase"
    _ "github.com/mattn/go-sqlite3"
)

type SQLiteAdapter struct {
    db *sql.DB
}

func NewSQLiteAdapterWithConfig(dsn string, poolConfig *liquibase.PoolConfig) (*SQLiteAdapter, error) {
    sqlDB, err := sql.Open("sqlite3", dsn)
    if err != nil {
        return nil, err
    }

    // 应用连接池配置
    if poolConfig != nil {
        if poolConfig.MaxOpenConns > 0 {
            sqlDB.SetMaxOpenConns(poolConfig.MaxOpenConns)
        }
        if poolConfig.MaxIdleConns > 0 {
            sqlDB.SetMaxIdleConns(poolConfig.MaxIdleConns)
        }
        if poolConfig.ConnMaxLifetime > 0 {
            sqlDB.SetConnMaxLifetime(poolConfig.ConnMaxLifetime)
        }
    }

    return &SQLiteAdapter{db: sqlDB}, nil
}

// 实现 DatabaseAdapter 接口的所有方法
// InitializeChangeLog, InitializeLock, AcquireLock, ReleaseLock,
// ChangesetExists, ChangesetExistsWithMD5, RecordChangeset,
// ExecuteSQL, CheckPrecondition, GetStatus, Close
```

#### 步骤 3: 创建插件注册文件

```go
// plugins/sqlite/plugin.go
package sqlite

import "github.com/zhihuihu/liquibase-go/pkg/liquibase"

func init() {
    // 注册 SQLite 适配器
    liquibase.RegisterAdapter("sqlite", newAdapter)
    liquibase.RegisterAdapter("sqlite3", newAdapter)
}

func newAdapter(dsn string, poolConfig *liquibase.PoolConfig) (liquibase.DatabaseAdapter, error) {
    return NewSQLiteAdapterWithConfig(dsn, poolConfig)
}
```

#### 步骤 4: 使用新插件

```go
import (
    "github.com/zhihuihu/liquibase-go/pkg/liquibase"
    _ "github.com/zhihuihu/liquibase-go/plugins/sqlite"  // 导入即注册
)

config := &liquibase.Config{
    DSN:          "./mydb.sqlite",
    DatabaseType: "sqlite",
}

manager, err := liquibase.NewManager(config)
// ... 使用管理器
```

### 插件开发注意事项

#### 1. 锁机制
不同数据库的锁实现可能不同：
- **PostgreSQL**: 使用行级锁 + UPDATE
- **MySQL**: 使用 SELECT FOR UPDATE 事务
- **SQLite**: 可能需要文件锁或应用级锁

#### 2. SQL 语法差异
注意各数据库的 SQL 语法差异：
- 自增主键: `SERIAL` (PostgreSQL) vs `AUTO_INCREMENT` (MySQL)
- 时间戳: `CURRENT_TIMESTAMP` vs `NOW()`
- 布尔类型: `BOOLEAN` vs `TINYINT(1)`

#### 3. 连接池配置
根据数据库特性调整默认连接池参数。

## 📁 项目结构

```
liquibase-go/
├── pkg/
│   └── liquibase/          # 公共 API
│       ├── manager.go      # 主管理器
│       ├── executor.go     # 执行引擎
│       ├── adapter.go      # 适配器接口和注册表
│       ├── config.go       # 配置定义
│       ├── logger.go       # 日志实现
│       └── pool.go         # 连接池配置
├── plugins/                # 数据库插件
│   ├── postgres/
│   │   ├── plugin.go       # 插件注册
│   │   ├── postgres.go     # PostgreSQL 适配器
│   │   └── postgres_test.go
│   ├── mysql/
│   │   ├── plugin.go       # 插件注册
│   │   ├── mysql.go        # MySQL 适配器
│   │   └── mysql_test.go
│   └── README.md           # 插件开发指南
├── internal/
│   └── parser/
│       ├── parser.go       # SQL 解析器
│       └── parser_test.go
├── examples/               # 示例代码
│   └── basic/
│       ├── main.go
│       └── changelog.sql
├── docs/                   # 文档
├── go.mod
├── go.sum
└── README.md
```

## 🧪 测试

运行所有测试：

```bash
go test ./...
```

运行特定包的测试：

```bash
go test ./pkg/liquibase -v
go test ./internal/parser -v
go test ./plugins/postgres -v
```

## 🤝 贡献

欢迎贡献！请遵循以下步骤：

1. Fork 本仓库
2. 创建特性分支 (`git checkout -b feature/amazing-feature`)
3. 提交更改 (`git commit -m 'Add some amazing feature'`)
4. 推送到分支 (`git push origin feature/amazing-feature`)
5. 开启 Pull Request

## 📄 许可证

本项目采用 MIT 许可证。

## ❓ 常见问题

### Q: 如何处理迁移失败？
A: 系统会自动回滚失败的变更集。您可以检查日志了解失败原因，修复后重新执行。

### Q: 可以并发执行迁移吗？
A: 系统使用分布式锁机制防止并发执行，确保同一时间只有一个实例在执行迁移。

### Q: 如何跳过已执行的变更集？
A: 系统会自动跟踪已执行的变更集，不会重复执行。如果变更集内容被修改（MD5 不匹配），系统会发出警告并跳过。

### Q: 支持事务吗？
A: 每个变更集在单独的事务中执行。如果需要多个变更集在同一事务中执行，请将它们合并到一个变更集中。

### Q: init() 函数是如何工作的？
A: `init()` 函数是 Go 的特殊函数，在包被导入时自动执行。插件使用 `init()` 函数将自己注册到全局注册表中，无需手动调用。只需使用 `import _ "package"` 导入插件包即可。

## 🔗 相关资源

- [Liquibase 官方文档](https://www.liquibase.org/)
- [Go 项目布局标准](https://github.com/golang-standards/project-layout)
- [示例代码](./examples/)
