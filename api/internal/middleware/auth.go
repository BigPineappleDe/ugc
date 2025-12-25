package middleware

import (
	"fmt"
	"net/http"
	"strings"
	"time"
	"ugc/api/internal/pkg/constant"
	"ugc/api/internal/pkg/jwt"
	"ugc/api/internal/pkg/response"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/18 10:23
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 验证授权
 *
 */

func AuthHandler() gin.HandlerFunc {
	// 白名单
	return func(c *gin.Context) {
		isWhite := false
		// 判断是否在白名单内，是的话就直接跳过不走下面的逻辑
		for _, v := range WhiteList {
			if c.Request.URL.Path == v {
				isWhite = true
				break
			}
		}

		var tokenString string
		// 前面走一遭了，判断下是不是webSocket
		if isWebSocketRequest(c) {
			tokenString = c.Query("token")
			if tokenString == "" && !isWhite {
				response.Error(c, "token is required")
				c.Abort()
				return
			}
		} else {
			// 获取Authorization header
			authHeader := c.GetHeader("Authorization")
			if !isWhite {
				if authHeader == "" {
					response.JSON(c, http.StatusUnauthorized, "Authorization header is required", nil)
					c.Abort()
					return
				}

				// 检查Bearer前缀
				if !strings.HasPrefix(authHeader, "Bearer ") {
					response.JSON(c, http.StatusUnauthorized, "Invalid authorization format", nil)
					c.Abort()
					return
				}
			}
			// 提取token
			if authHeader != "" {
				tokenString = strings.TrimPrefix(authHeader, "Bearer ")
			}
		}
		// 只有在需要验证token时才解析
		var token *jwt.Claims
		var err error
		if tokenString != "" {
			token, err = jwt.ParseToken(tokenString)
			if !isWhite && err != nil {
				response.JSON(c, http.StatusUnauthorized, err.Error(), nil)
				c.Abort()
				return
			}
		}
		// 判断当前路由是否需要验证用户状态
		isCheckUserStatus := false
		for _, v := range UserStatusRouterList {
			if c.Request.URL.Path == v {
				isCheckUserStatus = true
				break
			}
		}
		// 需要验证
		if isCheckUserStatus {
			userRepo := repository.NewUgcUserRepository()
			user, err := userRepo.GetUserById(token.UserID)
			if err != nil {
				response.JSON(c, http.StatusUnauthorized, fmt.Sprintf("The user does not exist."), nil)
				c.Abort()
				return
			}
			// 当前时间
			nowTimeUnix := time.Now().Unix()
			// 判断封禁截止时间是否到了
			if user.Status == 0 {
				if user.ForbiddenAt < nowTimeUnix {
					// 解封
					if err := userRepo.UnsealedUser(user.UserId); err != nil {
						// 解封失败，请联系管理
						response.JSON(c, http.StatusBadRequest,
							fmt.Sprintf("The user is forbidden, please contact the administrator."), nil)
						c.Abort()
						return
					}
				} else {
					// 封禁报错 , 您的账号已禁言，将在 XX 天后解禁
					// 获取剩余天数
					response.JSON(c, http.StatusBadRequest,
						fmt.Sprintf("Your account has been banned, and will be unbanned after %d days", utils.GetRemainingDays(user.ForbiddenAt)),
						nil)
					c.Abort()
					return
				}
			}
		}
		// 把userid 存到上下文中
		if token != nil && token.UserID != 0 {
			c.Set(constant.AuthUserID, token.UserID)
		}
		if tokenString != "" {
			c.Set(constant.AuthTokenStr, tokenString)
		}
		// 继续处理请求
		c.Next()
	}
}

// isWebSocketRequest 判断是否为 WebSocket 请求
func isWebSocketRequest(c *gin.Context) bool {
	connectionHeader := c.GetHeader("Connection")
	upgradeHeader := c.GetHeader("Upgrade")

	// 检查 Connection 头是否包含 "upgrade"
	hasConnectionUpgrade := strings.Contains(strings.ToLower(connectionHeader), "upgrade")

	// 检查 Upgrade 头是否为 "websocket"
	isWebSocketUpgrade := strings.ToLower(upgradeHeader) == "websocket"

	return hasConnectionUpgrade && isWebSocketUpgrade
}
