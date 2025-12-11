module example

go 1.21

require github.com/zhihuihu/liquibase-go v0.0.0

replace github.com/zhihuihu/liquibase-go => ../..

require (
	github.com/go-sql-driver/mysql v1.7.1 // indirect
	github.com/lib/pq v1.10.9 // indirect
)
