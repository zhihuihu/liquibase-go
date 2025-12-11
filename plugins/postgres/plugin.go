package postgres

import (
	"github.com/zhihuihu/liquibase-go/pkg/api"
)

func init() {
	// 注册 PostgreSQL 适配器
	api.RegisterAdapter("postgres", newAdapter)
	api.RegisterAdapter("postgresql", newAdapter)
}

func newAdapter(dsn string, poolConfig *api.PoolConfig) (api.DatabaseAdapter, error) {
	return NewPostgresAdapterWithConfig(dsn, poolConfig)
}
