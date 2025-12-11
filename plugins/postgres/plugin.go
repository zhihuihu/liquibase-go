package postgres

import (
	"github.com/zhihuihu/liquibase-go/pkg/liquibase"
)

func init() {
	// 注册 PostgreSQL 适配器
	liquibase.RegisterAdapter("postgres", newAdapter)
	liquibase.RegisterAdapter("postgresql", newAdapter)
}

func newAdapter(dsn string, poolConfig *liquibase.PoolConfig) (liquibase.DatabaseAdapter, error) {
	return NewPostgresAdapterWithConfig(dsn, poolConfig)
}
