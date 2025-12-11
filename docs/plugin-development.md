# Liquibase-Go 插件开发指南

本指南将帮助你为 Liquibase-Go 开发新的数据库适配器插件。

## 插件架构概述

Liquibase-Go 使用基于 Go `init()` 函数的插件注册机制。这种设计允许：

- **零配置注册**: 只需导入插件包，无需手动注册
- **松耦合**: 插件与核心代码分离
- **易于扩展**: 添加新数据库支持无需修改核心代码

## 插件工作原理

### 1. 自动注册机制

```go
// plugins/mysql/plugin.go
package mysql

import "github.com/zhihuihu/liquibase-go/pkg/liquibase"

func init() {
    // init() 函数在包被导入时自动执行
    liquibase.RegisterAdapter("mysql", newAdapter)
}

func newAdapter(dsn string, poolConfig *liquibase.PoolConfig) (liquibase.DatabaseAdapter, error) {
    return NewMySQLAdapterWithConfig(dsn, poolConfig)
}
```

### 2. 使用插件

```go
import (
    "github.com/zhihuihu/liquibase-go/pkg/liquibase"
    
    // 使用 blank import (_) 导入插件
    // init() 函数会自动执行并注册适配器
    _ "github.com/zhihuihu/liquibase-go/plugins/mysql"
    _ "github.com/zhihuihu/liquibase-go/plugins/postgres"
)

func main() {
    config := &liquibase.Config{
        DatabaseType: "mysql",  // 可以使用已注册的适配器
        DSN:          "...",
    }
    
    manager, _ := liquibase.NewManager(config)
    // ...
}
```

### 3. 执行流程

```
程序启动
    ↓
导入 plugins/mysql 包
    ↓
自动执行 init() 函数
    ↓
调用 liquibase.RegisterAdapter("mysql", newAdapter)
    ↓
MySQL 适配器已注册到全局注册表
    ↓
main() 函数执行
    ↓
liquibase.NewManager() 可以找到 "mysql" 适配器
```

## 开发新插件

### 步骤 1: 创建插件目录结构

```bash
mkdir -p plugins/yourdb
cd plugins/yourdb
```

推荐的文件结构：

```
plugins/yourdb/
├── plugin.go          # 插件注册
├── yourdb.go          # 适配器实现
├── yourdb_test.go     # 单元测试
└── README.md          # 插件文档（可选）
```

### 步骤 2: 实现 DatabaseAdapter 接口

创建 `yourdb.go` 文件：

```go
package yourdb

import (
    "database/sql"
    "time"
    
    "github.com/zhihuihu/liquibase-go/internal/parser"
    "github.com/zhihuihu/liquibase-go/pkg/liquibase"
    
    // 导入数据库驱动
    _ "github.com/your/database/driver"
)

// YourDBAdapter 实现 DatabaseAdapter 接口
type YourDBAdapter struct {
    db *sql.DB
}

// NewYourDBAdapterWithConfig 创建适配器实例
func NewYourDBAdapterWithConfig(dsn string, poolConfig *liquibase.PoolConfig) (*YourDBAdapter, error) {
    sqlDB, err := sql.Open("yourdb", dsn)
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

    // 测试连接
    if err := sqlDB.Ping(); err != nil {
        sqlDB.Close()
        return nil, err
    }

    return &YourDBAdapter{db: sqlDB}, nil
}
```

### 步骤 3: 实现必需的接口方法

#### 3.1 InitializeChangeLog

创建变更日志表：

```go
func (a *YourDBAdapter) InitializeChangeLog() error {
    query := `
    CREATE TABLE IF NOT EXISTS databasechangelog (
        id VARCHAR(255) NOT NULL,
        author VARCHAR(255) NOT NULL,
        filename VARCHAR(255) NOT NULL,
        dateexecuted TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        orderexecuted INT NOT NULL,
        exectype VARCHAR(10) NOT NULL,
        description VARCHAR(255),
        comments VARCHAR(255),
        md5sum VARCHAR(35),
        PRIMARY KEY (id, author, filename)
    )`
    
    _, err := a.db.Exec(query)
    return err
}
```

#### 3.2 InitializeLock

创建锁表：

```go
func (a *YourDBAdapter) InitializeLock() error {
    // 创建锁表
    createTableQuery := `
    CREATE TABLE IF NOT EXISTS databasechangeloglock (
        id INT PRIMARY KEY,
        locked BOOLEAN NOT NULL,
        lockgranted TIMESTAMP,
        lockedby VARCHAR(255)
    )`
    
    if _, err := a.db.Exec(createTableQuery); err != nil {
        return err
    }

    // 插入初始锁记录
    insertQuery := `
    INSERT INTO databasechangeloglock (id, locked) 
    VALUES (1, false)
    ON CONFLICT (id) DO NOTHING`  // 根据数据库调整语法
    
    _, err := a.db.Exec(insertQuery)
    return err
}
```

#### 3.3 AcquireLock

获取分布式锁：

```go
func (a *YourDBAdapter) AcquireLock(lockID string, timeout time.Duration, logger liquibase.Logger) error {
    deadline := time.Now().Add(timeout)
    
    for time.Now().Before(deadline) {
        // 尝试获取锁
        query := `
        UPDATE databasechangeloglock 
        SET locked = true, 
            lockgranted = CURRENT_TIMESTAMP, 
            lockedby = $1
        WHERE id = 1 AND locked = false`
        
        result, err := a.db.Exec(query, lockID)
        if err != nil {
            return err
        }
        
        rowsAffected, err := result.RowsAffected()
        if err != nil {
            return err
        }
        
        if rowsAffected > 0 {
            logger.Info("成功获取数据库锁")
            return nil
        }
        
        // 等待后重试
        logger.Debug("等待获取数据库锁...")
        time.Sleep(1 * time.Second)
    }
    
    return fmt.Errorf("获取锁超时")
}
```

#### 3.4 ReleaseLock

释放锁：

```go
func (a *YourDBAdapter) ReleaseLock(lockID string, logger liquibase.Logger) error {
    query := `
    UPDATE databasechangeloglock 
    SET locked = false, 
        lockgranted = NULL, 
        lockedby = NULL
    WHERE id = 1 AND lockedby = $1`
    
    _, err := a.db.Exec(query, lockID)
    if err != nil {
        return err
    }
    
    logger.Info("成功释放数据库锁")
    return nil
}
```

#### 3.5 ChangesetExists

检查变更集是否已执行：

```go
func (a *YourDBAdapter) ChangesetExists(id, author, filename string) (bool, error) {
    query := `
    SELECT EXISTS(
        SELECT 1 FROM databasechangelog 
        WHERE id = $1 AND author = $2 AND filename = $3
    )`
    
    var exists bool
    err := a.db.QueryRow(query, id, author, filename).Scan(&exists)
    return exists, err
}
```

#### 3.6 ChangesetExistsWithMD5

检查变更集并返回 MD5：

```go
func (a *YourDBAdapter) ChangesetExistsWithMD5(id, author, filename string) (bool, string, error) {
    query := `
    SELECT md5sum FROM databasechangelog 
    WHERE id = $1 AND author = $2 AND filename = $3`
    
    var md5sum sql.NullString
    err := a.db.QueryRow(query, id, author, filename).Scan(&md5sum)
    
    if err == sql.ErrNoRows {
        return false, "", nil
    }
    if err != nil {
        return false, "", err
    }
    
    return true, md5sum.String, nil
}
```

#### 3.7 RecordChangeset

记录变更集执行：

```go
func (a *YourDBAdapter) RecordChangeset(changeset *parser.Changeset, filename string, execType string, md5sum string) error {
    // 获取下一个执行顺序号
    var nextOrder int
    orderQuery := `SELECT COALESCE(MAX(orderexecuted), 0) + 1 FROM databasechangelog`
    if err := a.db.QueryRow(orderQuery).Scan(&nextOrder); err != nil {
        return err
    }

    // 插入记录
    insertQuery := `
    INSERT INTO databasechangelog 
    (id, author, filename, orderexecuted, exectype, description, comments, md5sum)
    VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`
    
    _, err := a.db.Exec(
        insertQuery,
        changeset.ID,
        changeset.Author,
        filename,
        nextOrder,
        execType,
        changeset.Comment,
        "",
        md5sum,
    )
    
    return err
}
```

#### 3.8 ExecuteSQL

执行 SQL 语句：

```go
func (a *YourDBAdapter) ExecuteSQL(sql string) error {
    _, err := a.db.Exec(sql)
    return err
}
```

#### 3.9 CheckPrecondition

检查前置条件：

```go
func (a *YourDBAdapter) CheckPrecondition(precond *parser.Precondition) error {
    if precond.SQLCheck == nil {
        return nil
    }

    var result string
    err := a.db.QueryRow(precond.SQLCheck.SQL).Scan(&result)
    if err != nil {
        return err
    }

    if result != precond.SQLCheck.ExpectedResult {
        return fmt.Errorf(
            "前置条件失败: 期望 %s, 实际 %s",
            precond.SQLCheck.ExpectedResult,
            result,
        )
    }

    return nil
}
```

#### 3.10 GetStatus

获取变更集状态：

```go
func (a *YourDBAdapter) GetStatus(filename string) ([]map[string]interface{}, error) {
    query := `
    SELECT id, author, filename, dateexecuted, exectype, description
    FROM databasechangelog
    WHERE filename = $1
    ORDER BY orderexecuted`

    rows, err := a.db.Query(query, filename)
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var statuses []map[string]interface{}
    for rows.Next() {
        var id, author, filename, exectype, description string
        var dateexecuted time.Time

        err := rows.Scan(&id, &author, &filename, &dateexecuted, &exectype, &description)
        if err != nil {
            return nil, err
        }

        status := map[string]interface{}{
            "id":           id,
            "author":       author,
            "filename":     filename,
            "dateexecuted": dateexecuted,
            "exectype":     exectype,
            "description":  description,
        }
        statuses = append(statuses, status)
    }

    return statuses, rows.Err()
}
```

#### 3.11 Close

关闭数据库连接：

```go
func (a *YourDBAdapter) Close() error {
    return a.db.Close()
}
```

### 步骤 4: 创建插件注册文件

创建 `plugin.go` 文件：

```go
package yourdb

import "github.com/zhihuihu/liquibase-go/pkg/liquibase"

func init() {
    // 注册适配器
    // 可以注册多个别名
    liquibase.RegisterAdapter("yourdb", newAdapter)
    liquibase.RegisterAdapter("yourdb-alias", newAdapter)
}

func newAdapter(dsn string, poolConfig *liquibase.PoolConfig) (liquibase.DatabaseAdapter, error) {
    return NewYourDBAdapterWithConfig(dsn, poolConfig)
}
```

### 步骤 5: 编写测试

创建 `yourdb_test.go` 文件：

```go
package yourdb

import (
    "testing"
    "time"
    
    "github.com/DATA-DOG/go-sqlmock"
    "github.com/zhihuihu/liquibase-go/internal/parser"
)

func TestYourDBAdapter_InitializeChangeLog(t *testing.T) {
    db, mock, err := sqlmock.New()
    if err != nil {
        t.Fatalf("failed to create mock: %v", err)
    }
    defer db.Close()

    adapter := &YourDBAdapter{db: db}

    mock.ExpectExec("CREATE TABLE IF NOT EXISTS databasechangelog").
        WillReturnResult(sqlmock.NewResult(0, 0))

    err = adapter.InitializeChangeLog()
    if err != nil {
        t.Errorf("InitializeChangeLog failed: %v", err)
    }

    if err := mock.ExpectationsWereMet(); err != nil {
        t.Errorf("unfulfilled expectations: %v", err)
    }
}

// 添加更多测试...
```

## 数据库特定注意事项

### SQL 语法差异

不同数据库的 SQL 语法可能有差异，需要特别注意：

| 特性 | PostgreSQL | MySQL | SQLite |
|------|-----------|-------|--------|
| 自增主键 | `SERIAL` | `AUTO_INCREMENT` | `AUTOINCREMENT` |
| 布尔类型 | `BOOLEAN` | `TINYINT(1)` | `INTEGER` |
| 当前时间 | `CURRENT_TIMESTAMP` | `CURRENT_TIMESTAMP` | `CURRENT_TIMESTAMP` |
| 参数占位符 | `$1, $2` | `?, ?` | `?, ?` |
| UPSERT | `ON CONFLICT` | `ON DUPLICATE KEY` | `ON CONFLICT` |

### 锁机制实现

不同数据库的锁机制实现方式：

**PostgreSQL**:
```go
// 使用行级锁
UPDATE databasechangeloglock 
SET locked = true 
WHERE id = 1 AND locked = false
```

**MySQL**:
```go
// 使用事务 + SELECT FOR UPDATE
BEGIN;
SELECT * FROM databasechangeloglock WHERE id = 1 FOR UPDATE;
UPDATE databasechangeloglock SET locked = true WHERE id = 1;
COMMIT;
```

**SQLite**:
```go
// SQLite 使用文件锁，可能需要应用级锁
// 或使用 BEGIN EXCLUSIVE 事务
```

### 连接池配置

根据数据库特性调整默认值：

```go
func NewYourDBAdapterWithConfig(dsn string, poolConfig *liquibase.PoolConfig) (*YourDBAdapter, error) {
    sqlDB, err := sql.Open("yourdb", dsn)
    if err != nil {
        return nil, err
    }

    // 设置默认值
    if poolConfig == nil {
        poolConfig = &liquibase.PoolConfig{
            MaxOpenConns:    25,
            MaxIdleConns:    5,
            ConnMaxLifetime: 5 * time.Minute,
        }
    }

    sqlDB.SetMaxOpenConns(poolConfig.MaxOpenConns)
    sqlDB.SetMaxIdleConns(poolConfig.MaxIdleConns)
    sqlDB.SetConnMaxLifetime(poolConfig.ConnMaxLifetime)

    return &YourDBAdapter{db: sqlDB}, nil
}
```

## 测试插件

### 单元测试

使用 `sqlmock` 进行单元测试：

```bash
go get github.com/DATA-DOG/go-sqlmock
go test ./plugins/yourdb -v
```

### 集成测试

创建集成测试（需要真实数据库）：

```go
// +build integration

func TestYourDBAdapter_Integration(t *testing.T) {
    if testing.Short() {
        t.Skip("跳过集成测试")
    }
    
    // 使用真实数据库连接
    adapter, err := NewYourDBAdapterWithConfig("real-dsn", nil)
    if err != nil {
        t.Fatalf("连接失败: %v", err)
    }
    defer adapter.Close()
    
    // 测试实际操作
}
```

运行集成测试：

```bash
go test ./plugins/yourdb -tags=integration -v
```

## 发布插件

### 1. 添加文档

在 `plugins/yourdb/README.md` 中添加：

- 支持的数据库版本
- DSN 格式说明
- 特殊配置说明
- 已知限制

### 2. 更新主 README

在项目主 README.md 中添加你的插件到支持列表。

### 3. 提交 Pull Request

1. Fork 主仓库
2. 创建特性分支
3. 提交你的插件代码
4. 开启 Pull Request

## 示例：完整的插件实现

参考现有插件实现：

- [`plugins/postgres/`](../../plugins/postgres/) - PostgreSQL 适配器
- [`plugins/mysql/`](../../plugins/mysql/) - MySQL 适配器

## 常见问题

### Q: 为什么使用 init() 函数而不是手动注册？

A: `init()` 函数提供了自动注册机制，用户只需导入插件包即可使用，无需额外配置代码。这是 Go 中常见的插件模式（如数据库驱动 `database/sql`）。

### Q: 可以在一个插件中注册多个数据库类型吗？

A: 可以。在 `init()` 函数中多次调用 `RegisterAdapter` 即可：

```go
func init() {
    liquibase.RegisterAdapter("postgres", newAdapter)
    liquibase.RegisterAdapter("postgresql", newAdapter)
    liquibase.RegisterAdapter("pg", newAdapter)
}
```

### Q: 如何处理数据库特定的错误？

A: 在适配器中捕获并转换数据库特定错误为通用错误：

```go
func (a *YourDBAdapter) ExecuteSQL(sql string) error {
    _, err := a.db.Exec(sql)
    if err != nil {
        // 转换为更友好的错误消息
        if isUniqueViolation(err) {
            return fmt.Errorf("唯一约束冲突: %w", err)
        }
        return err
    }
    return nil
}
```

### Q: 插件需要外部依赖怎么办？

A: 在插件的 `go.mod` 中声明依赖，或在主项目的 `go.mod` 中添加。使用者在导入插件时会自动下载依赖。

## 资源

- [Go database/sql 包文档](https://pkg.go.dev/database/sql)
- [sqlmock 测试库](https://github.com/DATA-DOG/go-sqlmock)
- [Go 插件模式最佳实践](https://golang.org/doc/effective_go#init)
