package mysql

import (
	"github.com/zhihuihu/liquibase-go/pkg/api"
)

func init() {
	// 注册 MySQL 适配器
	api.RegisterAdapter("mysql", newAdapter)
}

func newAdapter(dsn string, poolConfig *api.PoolConfig) (api.DatabaseAdapter, error) {
	return NewMySQLAdapterWithConfig(dsn, poolConfig)
}
