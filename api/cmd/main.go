package main

import (
	"log"
	"ugc/api/internal/pkg/cache"
	"ugc/api/internal/pkg/config"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/server"
	"ugc/api/internal/router"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 20:50
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 程序核心入口
 *
 */

func main() {
	defer func() {
		if r := recover(); r != nil {
			logger.Log.Error("panic in main goroutine", zap.Any("panic", r), zap.Stack("stacktrace"))
		}
	}()
	config.GetConfig()
	if err := logger.InitLogger(); err != nil {
		log.Fatalf("failed to init logger: %v", err)
	}
	defer logger.Sync()

	if err := db.InitMySQL(config.GetConfig().MySQL); err != nil {
		log.Fatalf("failed to init mysql: %v", err)
	}
	defer db.CloseAll()

	if err := cache.InitRedis(config.GetConfig().Redis); err != nil {
		log.Fatalf("failed to init redis: %v", err)
	}
	defer cache.CloseAll()
	//设置模式
	switch config.GetConfig().Server.Mode {
	case gin.TestMode:
		gin.SetMode(gin.TestMode)
		break
	case gin.ReleaseMode:
		gin.SetMode(gin.ReleaseMode)
		break
	default:
		gin.SetMode(gin.DebugMode)
		break
	}
	//启动服务
	r := router.InitRouter()
	addr := config.GetConfig().Server.Addr
	srv := server.New(addr, r)
	if err := srv.Run(); err != nil {
		panic(err)
	}
}
