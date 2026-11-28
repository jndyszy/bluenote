package main

import (
	"my-backend/conf"
	"my-backend/router"
)

func main() {
	// 初始化 PostgreSQL（增量 Schema 迁移 + 触发器 + 视图 + 管理员引导）
	conf.InitDB()

	// 初始化 Redis
	conf.InitRedis()

	// 注册路由并启动 HTTP 服务
	r := router.SetupRouter()
	r.Run(":8080")
}
