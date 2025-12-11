package mysql

import (
	"github.com/zhihuihu/liquibase-go/pkg/liquibase"
)

func init() {
	// 注册 MySQL 适配器
	liquibase.RegisterAdapter("mysql", newAdapter)
}

func newAdapter(dsn string, poolConfig *liquibase.PoolConfig) (liquibase.DatabaseAdapter, error) {
	return NewMySQLAdapterWithConfig(dsn, poolConfig)
}
