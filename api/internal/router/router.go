package router

import (
	"ugc/api/internal/handler"
	"ugc/api/internal/middleware"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 21:13
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

func InitRouter() *gin.Engine {
	r := gin.New()
	r.Use(middleware.RecoveryHandler())
	r.Use(middleware.ErrorHandler())
	r.Use(middleware.AuthHandler())
	//注册用户路由
	registerRoutes(r)
	return r
}

func registerRoutes(r *gin.Engine) {
	handler.RegisterUserRoutes(r)
	handler.RegisterSysCfgRoutes(r)
	handler.RegisterFileRoutes(r)
	handler.RegisterAnswerRoutes(r)
	handler.RegisterQuestionRoutes(r)
	handler.RegisterCategoryRoutes(r)
	handler.RegisterWebSocketRouters(r)
	handler.RegisterFeedbackRoutes(r)
	handler.RegisterSubscribeRoutes(r)
	handler.RegisterTagRoutes(r)
	handler.RegisterNoticesRoutes(r)
	handler.RegisterMessageRoutes(r)
	handler.RegisterRoomRoutes(r)
	handler.RegisterAuditRoutes(r)
	handler.RegisterHiddenRoutes(r)
	handler.RegisterRoleRoutes(r)
	handler.RegisterOperLoggerRoutes(r)
}
