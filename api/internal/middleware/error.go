package middleware

import (
	"fmt"
	"net/http"
	"runtime/debug"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 21:31
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

func RecoveryHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				// 捕获 panic，写日志
				stack := debug.Stack()
				logger.Log.Error(fmt.Sprintf("panic recovered: %v\n%s", r, stack))
				// 返回 500 错误给客户端
				// 返回统一 JSON，状态码固定200
				response.JSON(c, http.StatusInternalServerError, fmt.Sprintf("internal error: %v", r), nil)
			}
		}()
		c.Next()
	}
}

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		status := c.Writer.Status()
		if status != http.StatusOK {
			var msg string
			switch status {
			case http.StatusNotFound:
				msg = "resource not found"
			case http.StatusMethodNotAllowed:
				msg = "method not allowed"
			default:
				msg = fmt.Sprintf("error %d", status)
			}
			logger.Log.Error(msg, zap.String("error", c.Errors.String()))

			response.JSON(c, status, msg, nil)
			c.Abort()
		}
	}
}
