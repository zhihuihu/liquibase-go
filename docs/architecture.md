# Liquibase-Go 架构设计

本文档详细描述了 Liquibase-Go 的架构设计、核心组件和设计决策。

## 设计目标

1. **简单易用**: 提供简洁的 API，降低使用门槛
2. **插件化**: 支持灵活的数据库适配器扩展
3. **类型安全**: 充分利用 Go 的类型系统
4. **可测试**: 易于编写单元测试和集成测试
5. **高性能**: 高效的数据库操作和连接池管理

## 整体架构

```
┌─────────────────────────────────────────────────────────────┐
│                         用户代码                              │
│  import _ "github.com/zhihuihu/liquibase-go/plugins/postgres"│
│  manager, _ := liquibase.NewManager(config)                  │
│  manager.ExecuteChangeLogFile("changelog.sql")              │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                    pkg/liquibase (公共 API)                  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  Manager                                              │  │
│  │  - NewManager(config)                                 │  │
│  │  - ExecuteChangeLog(sql, filename)                    │  │
│  │  - ExecuteChangeLogFile(path)                         │  │
│  │  - GetStatus(filename)                                │  │
│  │  - Close()                                            │  │
│  └──────────────────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  Plugin Registry (插件注册表)                         │  │
│  │  - RegisterAdapter(name, factory)                     │  │
│  │  - GetAdapter(name, dsn, config)                      │  │
│  └──────────────────────────────────────────────────────┘  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │  Executor (执行引擎)                                  │  │
│  │  - ExecuteChangeset(changeset, filename)              │  │
│  │  - AcquireLock(lockID, timeout)                       │  │
│  │  - ReleaseLock(lockID)                                │  │
│  └──────────────────────────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                  internal/parser (SQL 解析器)                │
│  - ParseChangeLog(content)                                  │
│  - ParseChangeset(lines)                                    │
│  - ParsePreconditions(lines)                                │
└─────────────────────────────────────────────────────────────┘
                              │
                              ▼
┌─────────────────────────────────────────────────────────────┐
│                  DatabaseAdapter Interface                  │
│  - InitializeChangeLog()                                    │
│  - InitializeLock()                                         │
│  - AcquireLock(lockID, timeout, logger)                     │
│  - ReleaseLock(lockID, logger)                              │
│  - ChangesetExists(id, author, filename)                    │
│  - ChangesetExistsWithMD5(id, author, filename)             │
│  - RecordChangeset(changeset, filename, execType, md5)      │
│  - ExecuteSQL(sql)                                          │
│  - CheckPrecondition(precond)                               │
│  - GetStatus(filename)                                      │
│  - Close()                                                  │
└─────────────────────────────────────────────────────────────┘
                              │
                 ┌────────────┴────────────┐
                 ▼                         ▼
┌──────────────────────────┐  ┌──────────────────────────┐
│  plugins/postgres        │  │  plugins/mysql           │
│  ┌────────────────────┐  │  │  ┌────────────────────┐  │
│  │ plugin.go          │  │  │  │ plugin.go          │  │
│  │ - init()           │  │  │  │ - init()           │  │
│  │   RegisterAdapter  │  │  │  │   RegisterAdapter  │  │
│  └────────────────────┘  │  │  └────────────────────┘  │
│  ┌────────────────────┐  │  │  ┌────────────────────┐  │
│  │ postgres.go        │  │  │  │ mysql.go           │  │
│  │ PostgresAdapter    │  │  │  │ MySQLAdapter       │  │
│  │ - 实现接口方法     │  │  │  │ - 实现接口方法     │  │
│  └────────────────────┘  │  │  └────────────────────┘  │
└──────────────────────────┘  └──────────────────────────┘
```

## 核心组件

### 1. Manager (管理器)

**位置**: `pkg/liquibase/manager.go`

**职责**:
- 提供用户友好的公共 API
- 管理配置和生命周期
- 协调执行器和适配器

**关键方法**:

```go
type Manager struct {
    executor *Executor
    logger   Logger
}

// NewManager 创建管理器实例
func NewManager(config *Config) (*Manager, error)

// ExecuteChangeLog 执行变更日志（从字符串）
func (m *Manager) ExecuteChangeLog(changeLogContent string, filename string) error

// ExecuteChangeLogFile 执行变更日志（从文件）
func (m *Manager) ExecuteChangeLogFile(filepath string) error

// GetStatus 获取变更集状态
func (m *Manager) GetStatus(filename string) ([]map[string]interface{}, error)

// Close 关闭管理器
func (m *Manager) Close() error
```

**设计决策**:
- 使用 `Config` 结构体统一配置管理
- 提供两种执行方式：字符串和文件
- 自动管理资源生命周期

### 2. Plugin Registry (插件注册表)

**位置**: `pkg/liquibase/adapter.go`

**职责**:
- 管理数据库适配器注册
- 提供适配器查找和创建

**实现**:

```go
var adapters = make(map[string]AdapterFactory)

type AdapterFactory func(dsn string, poolConfig *PoolConfig) (DatabaseAdapter, error)

// RegisterAdapter 注册数据库适配器
func RegisterAdapter(name string, factory AdapterFactory) {
    adapters[name] = factory
}

// GetAdapter 获取数据库适配器
func GetAdapter(name string, dsn string, poolConfig *PoolConfig) (DatabaseAdapter, error) {
    factory, ok := adapters[name]
    if !ok {
        return nil, fmt.Errorf("unsupported database type: %s", name)
    }
    return factory(dsn, poolConfig)
}
```

**设计决策**:
- 使用全局注册表存储适配器工厂函数
- 通过 `init()` 函数实现自动注册
- 支持运行时动态查找适配器

### 3. Executor (执行引擎)

**位置**: `pkg/liquibase/executor.go`

**职责**:
- 执行变更集
- 管理分布式锁
- 处理事务和回滚
- MD5 校验
- 前置条件检查

**关键方法**:

```go
type Executor struct {
    adapter DatabaseAdapter
    logger  Logger
}

// NewExecutor 创建执行器
func NewExecutor(adapter DatabaseAdapter, logger Logger) *Executor

// ExecuteChangeset 执行单个变更集
func (e *Executor) ExecuteChangeset(changeset *parser.Changeset, filename string) error

// AcquireLock 获取分布式锁
func (e *Executor) AcquireLock(lockID string, timeout time.Duration) error

// ReleaseLock 释放分布式锁
func (e *Executor) ReleaseLock(lockID string) error
```

**执行流程**:

```
ExecuteChangeset
    │
    ├─> 检查变更集是否已执行
    │   └─> 如果已执行，检查 MD5
    │       └─> MD5 不匹配则警告并跳过
    │
    ├─> 检查前置条件
    │   └─> 失败则根据策略处理 (HALT/MARK_RAN)
    │
    ├─> 开始事务
    │   ├─> 执行 SQL
    │   ├─> 记录变更集
    │   └─> 提交事务
    │
    └─> 错误处理
        └─> 回滚事务
```

### 4. Parser (解析器)

**位置**: `internal/parser/parser.go`

**职责**:
- 解析 SQL 格式的变更日志
- 提取变更集信息
- 解析前置条件

**数据结构**:

```go
type ChangeLog struct {
    Changesets []*Changeset
}

type Changeset struct {
    ID            string
    Author        string
    Comment       string
    SQL           string
    Preconditions *Precondition
}

type Precondition struct {
    OnFail   string
    OnError  string
    SQLCheck *SQLCheck
}

type SQLCheck struct {
    ExpectedResult string
    SQL            string
}
```

**解析流程**:

```
ParseChangeLog
    │
    ├─> 验证文件头 (--liquibase formatted sql)
    │
    ├─> 按行扫描
    │   ├─> 识别 --changeset 标记
    │   ├─> 解析作者和 ID
    │   ├─> 解析 --comment
    │   ├─> 解析 --preconditions
    │   └─> 收集 SQL 语句
    │
    └─> 返回 ChangeLog 对象
```

### 5. DatabaseAdapter (数据库适配器接口)

**位置**: `pkg/liquibase/adapter.go`

**职责**:
- 定义数据库操作的统一接口
- 由各数据库插件实现

**接口定义**:

```go
type DatabaseAdapter interface {
    // 初始化
    InitializeChangeLog() error
    InitializeLock() error
    
    // 锁管理
    AcquireLock(lockID string, timeout time.Duration, logger Logger) error
    ReleaseLock(lockID string, logger Logger) error
    
    // 变更集管理
    ChangesetExists(id, author, filename string) (bool, error)
    ChangesetExistsWithMD5(id, author, filename string) (bool, string, error)
    RecordChangeset(changeset *parser.Changeset, filename string, execType string, md5sum string) error
    
    // SQL 执行
    ExecuteSQL(sql string) error
    
    // 前置条件
    CheckPrecondition(precond *parser.Precondition) error
    
    // 状态查询
    GetStatus(filename string) ([]map[string]interface{}, error)
    
    // 资源管理
    Close() error
}
```

## 插件系统设计

### init() 函数注册机制

**原理**:

1. Go 在导入包时自动执行 `init()` 函数
2. 插件在 `init()` 中调用 `RegisterAdapter` 注册自己
3. 用户通过 blank import (`_`) 导入插件
4. 主程序可以通过名称查找已注册的适配器

**示例**:

```go
// plugins/postgres/plugin.go
package postgres

import "github.com/zhihuihu/liquibase-go/pkg/liquibase"

func init() {
    liquibase.RegisterAdapter("postgres", newAdapter)
    liquibase.RegisterAdapter("postgresql", newAdapter)
}

func newAdapter(dsn string, poolConfig *liquibase.PoolConfig) (liquibase.DatabaseAdapter, error) {
    return NewPostgresAdapterWithConfig(dsn, poolConfig)
}
```

**优势**:
- ✅ 零配置：用户只需导入即可使用
- ✅ 松耦合：插件与核心代码分离
- ✅ 易扩展：添加新插件无需修改核心代码
- ✅ 类型安全：编译时检查接口实现

**劣势**:
- ⚠️ 必须导入才能使用（不支持动态加载）
- ⚠️ 全局状态（注册表是全局变量）

## 数据库表设计

### databasechangelog (变更日志表)

```sql
CREATE TABLE databasechangelog (
    id VARCHAR(255) NOT NULL,           -- 变更集 ID
    author VARCHAR(255) NOT NULL,       -- 作者
    filename VARCHAR(255) NOT NULL,     -- 文件名
    dateexecuted TIMESTAMP DEFAULT CURRENT_TIMESTAMP,  -- 执行时间
    orderexecuted INT NOT NULL,         -- 执行顺序
    exectype VARCHAR(10) NOT NULL,      -- 执行类型 (EXECUTED/MARK_RAN)
    description VARCHAR(255),           -- 描述
    comments VARCHAR(255),              -- 注释
    md5sum VARCHAR(35),                 -- MD5 校验和
    PRIMARY KEY (id, author, filename)
);
```

### databasechangeloglock (锁表)

```sql
CREATE TABLE databasechangeloglock (
    id INT PRIMARY KEY,                 -- 锁 ID (固定为 1)
    locked BOOLEAN NOT NULL,            -- 是否已锁定
    lockgranted TIMESTAMP,              -- 锁定时间
    lockedby VARCHAR(255)               -- 锁定者标识
);
```

## 错误处理策略

### 1. 变更集执行错误

- **策略**: 回滚当前变更集的事务
- **记录**: 不记录失败的变更集
- **返回**: 返回错误给调用者

### 2. MD5 校验失败

- **策略**: 警告并跳过
- **记录**: 不重新执行
- **日志**: 记录警告信息

### 3. 前置条件失败

根据 `onFail` 策略：
- `HALT`: 停止执行，返回错误
- `MARK_RAN`: 标记为已执行，继续

### 4. 锁获取超时

- **策略**: 返回超时错误
- **重试**: 在超时时间内重试
- **日志**: 记录等待状态

## 并发控制

### 分布式锁机制

**目的**: 防止多个实例同时执行迁移

**实现**:

1. 在执行迁移前获取锁
2. 使用数据库行级锁或事务锁
3. 超时机制防止死锁
4. 执行完成后释放锁

**PostgreSQL 实现**:

```sql
-- 获取锁
UPDATE databasechangeloglock 
SET locked = true, lockgranted = CURRENT_TIMESTAMP, lockedby = $1
WHERE id = 1 AND locked = false;

-- 释放锁
UPDATE databasechangeloglock 
SET locked = false, lockgranted = NULL, lockedby = NULL
WHERE id = 1;
```

## 性能优化

### 1. 连接池管理

```go
type PoolConfig struct {
    MaxOpenConns    int           // 最大打开连接数
    MaxIdleConns    int           // 最大空闲连接数
    ConnMaxLifetime time.Duration // 连接最大生命周期
}
```

**默认值**:
- MaxOpenConns: 25
- MaxIdleConns: 5
- ConnMaxLifetime: 5 分钟

### 2. 批量操作

- 使用事务批量执行 SQL
- 减少数据库往返次数

### 3. MD5 缓存

- 只在需要时计算 MD5
- 避免重复计算

## 测试策略

### 1. 单元测试

使用 `sqlmock` 模拟数据库操作：

```go
func TestExecutor_ExecuteChangeset(t *testing.T) {
    db, mock, _ := sqlmock.New()
    defer db.Close()
    
    // 设置期望
    mock.ExpectExec("CREATE TABLE").WillReturnResult(sqlmock.NewResult(0, 0))
    
    // 执行测试
    // ...
    
    // 验证期望
    if err := mock.ExpectationsWereMet(); err != nil {
        t.Errorf("unfulfilled expectations: %v", err)
    }
}
```

### 2. 集成测试

使用真实数据库进行集成测试：

```go
// +build integration

func TestPostgresAdapter_Integration(t *testing.T) {
    // 使用真实 PostgreSQL 连接
    adapter, _ := NewPostgresAdapterWithConfig(testDSN, nil)
    defer adapter.Close()
    
    // 测试实际操作
}
```

## 未来扩展

### 1. 回滚支持

- 添加 `--rollback` 标记
- 记录回滚 SQL
- 实现回滚执行

### 2. 标签系统

- 支持变更集标签
- 按标签执行/回滚

### 3. 变更集验证

- 语法检查
- 依赖检查
- 冲突检测

### 4. 更多数据库支持

- SQLite
- Oracle
- SQL Server
- MongoDB (NoSQL)

## 参考资料

- [Liquibase 官方文档](https://www.liquibase.org/)
- [Go database/sql 包](https://pkg.go.dev/database/sql)
- [Go 项目布局标准](https://github.com/golang-standards/project-layout)
