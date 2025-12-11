package liquibase

import (
	"fmt"
	"sync"
)

var (
	adaptersMu sync.RWMutex
	adapters   = make(map[string]AdapterFactory)
)

// AdapterFactory 创建数据库适配器的工厂函数
type AdapterFactory func(dsn string, poolConfig *PoolConfig) (DatabaseAdapter, error)

// RegisterAdapter 注册数据库适配器
// 这个函数通常在插件的 init() 函数中调用
func RegisterAdapter(name string, factory AdapterFactory) {
	adaptersMu.Lock()
	defer adaptersMu.Unlock()
	adapters[name] = factory
}

// GetAdapter 获取已注册的数据库适配器
func GetAdapter(name string, dsn string, poolConfig *PoolConfig) (DatabaseAdapter, error) {
	adaptersMu.RLock()
	factory, ok := adapters[name]
	adaptersMu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("unsupported database type: %s (available: %v)", name, ListAdapters())
	}
	return factory(dsn, poolConfig)
}

// ListAdapters 列出所有已注册的适配器名称
func ListAdapters() []string {
	adaptersMu.RLock()
	defer adaptersMu.RUnlock()

	names := make([]string, 0, len(adapters))
	for name := range adapters {
		names = append(names, name)
	}
	return names
}
