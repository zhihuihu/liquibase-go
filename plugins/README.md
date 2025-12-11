# 数据库适配器插件

本目录包含 Liquibase-Go 的数据库适配器插件。

## 可用插件

### PostgreSQL

**包名**: `github.com/zhihuihu/liquibase-go/plugins/postgres`

**支持版本**: PostgreSQL 9.6+

**使用方式**:

```go
import (
    "github.com/zhihuihu/liquibase-go/pkg/liquibase"
    _ "github.com/zhihuihu/liquibase-go/plugins/postgres"
)

config := &liquibase.Config{
    DSN:          "postgres://user:password@localhost:5432/dbname?sslmode=disable",
    DatabaseType: "postgres",  // 或 "postgresql"
}
```

**DSN 格式**:
```
postgres://username:password@host:port/database?options
postgresql://username:password@host:port/database?options
```

**特性**:
- ✅ 行级锁机制
- ✅ 完整的事务支持
- ✅ SERIAL 自增主键
- ✅ 原生布尔类型

---

### MySQL

**包名**: `github.com/zhihuihu/liquibase-go/plugins/mysql`

**支持版本**: MySQL 5.7+, MariaDB 10.2+

**使用方式**:

```go
import (
    "github.com/zhihuihu/liquibase-go/pkg/liquibase"
    _ "github.com/zhihuihu/liquibase-go/plugins/mysql"
)

config := &liquibase.Config{
    DSN:          "user:password@tcp(localhost:3306)/dbname?parseTime=true",
    DatabaseType: "mysql",
}
```

**DSN 格式**:
```
username:password@tcp(host:port)/database?options
```

**重要参数**:
- `parseTime=true`: 必需，用于正确解析时间类型

**特性**:
- ✅ SELECT FOR UPDATE 锁机制
- ✅ 事务支持
- ✅ AUTO_INCREMENT 自增主键
- ✅ INSERT IGNORE 语法

---

## 开发新插件

想要为其他数据库开发适配器？请参考：

📖 [插件开发指南](../docs/plugin-development.md)

### 快速开始

1. **创建插件目录**:
   ```bash
   mkdir -p plugins/yourdb
   ```

2. **实现 DatabaseAdapter 接口**:
   ```go
   // plugins/yourdb/yourdb.go
   package yourdb
   
   type YourDBAdapter struct {
       db *sql.DB
   }
   
   // 实现所有接口方法...
   ```

3. **创建插件注册文件**:
   ```go
   // plugins/yourdb/plugin.go
   package yourdb
   
   import "github.com/zhihuihu/liquibase-go/pkg/liquibase"
   
   func init() {
       liquibase.RegisterAdapter("yourdb", newAdapter)
   }
   ```

4. **编写测试**:
   ```go
   // plugins/yourdb/yourdb_test.go
   package yourdb
   
   import "testing"
   // 使用 sqlmock 进行单元测试
   ```

## 插件架构

### 自动注册机制

插件使用 Go 的 `init()` 函数实现自动注册：

```
用户代码导入插件
    ↓
Go 运行时执行 init() 函数
    ↓
调用 liquibase.RegisterAdapter()
    ↓
适配器注册到全局注册表
    ↓
用户可以通过名称使用适配器
```

### 接口定义

所有插件必须实现 `DatabaseAdapter` 接口：

```go
type DatabaseAdapter interface {
    InitializeChangeLog() error
    InitializeLock() error
    AcquireLock(lockID string, timeout time.Duration, logger Logger) error
    ReleaseLock(lockID string, logger Logger) error
    ChangesetExists(id, author, filename string) (bool, error)
    ChangesetExistsWithMD5(id, author, filename string) (bool, string, error)
    RecordChangeset(changeset *parser.Changeset, filename string, execType string, md5sum string) error
    ExecuteSQL(sql string) error
    CheckPrecondition(precond *parser.Precondition) error
    GetStatus(filename string) ([]map[string]interface{}, error)
    Close() error
}
```

## 测试插件

### 单元测试

```bash
# 测试 PostgreSQL 插件
go test ./plugins/postgres -v

# 测试 MySQL 插件
go test ./plugins/mysql -v

# 测试所有插件
go test ./plugins/... -v
```

### 集成测试

```bash
# 需要真实数据库连接
go test ./plugins/postgres -tags=integration -v
```

## 贡献插件

如果你开发了新的数据库适配器插件，欢迎贡献！

1. Fork 本仓库
2. 在 `plugins/` 目录下创建你的插件
3. 编写完整的测试
4. 更新本 README 添加你的插件
5. 提交 Pull Request

## 常见问题

### Q: 为什么使用 blank import (`_`)?

A: Blank import 只执行包的 `init()` 函数而不直接使用包中的其他内容。这是 Go 中注册插件的标准方式（如 `database/sql` 驱动）。

### Q: 可以同时使用多个数据库插件吗？

A: 可以！你可以导入多个插件，然后在配置中指定使用哪个：

```go
import (
    _ "github.com/zhihuihu/liquibase-go/plugins/postgres"
    _ "github.com/zhihuihu/liquibase-go/plugins/mysql"
)

// 使用 PostgreSQL
config1 := &liquibase.Config{DatabaseType: "postgres", ...}

// 使用 MySQL
config2 := &liquibase.Config{DatabaseType: "mysql", ...}
```

### Q: 如何调试插件？

A: 设置日志级别为 DEBUG：

```go
config := &liquibase.Config{
    LogLevel: liquibase.DEBUG,
    // ...
}
```

## 资源

- [架构设计文档](../docs/architecture.md)
- [插件开发指南](../docs/plugin-development.md)
- [主 README](../README.md)
