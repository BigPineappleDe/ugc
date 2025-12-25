package middleware

import (
	"net/http"
	"ugc/api/internal/pkg/constant"
	"ugc/api/internal/pkg/response"
	"ugc/api/internal/repository"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/24 21:32
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 管理业务鉴权中间件
 *
 */

func AdminHandler() gin.HandlerFunc {
	userRepo := repository.NewUgcUserRepository()
	return func(c *gin.Context) {
		/*isWhite := false
		// 判断是否在白名单内，是的话就直接跳过不走下面的逻辑
		for _, v := range WhiteList {
			if c.Request.URL.Path == v {
				isWhite = true
				break
			}
		}
		if isWhite {
			c.Next()
			return
		}*/
		userId := c.GetInt64("user_id")
		if userId == 0 {
			response.JSON(c, http.StatusUnauthorized, "[1]Please log in to your administrator account.", nil)
			c.Abort()
			return
		}
		// 设置回去
		c.Set(constant.AuthUserID, userId)
		// 获取用户信息
		user, err := userRepo.GetUserById(userId)
		if err != nil {
			response.Error(c, err.Error())
			c.Abort()
			return
		}
		if user.Role == 0 {
			response.JSON(c, http.StatusUnauthorized, "[2]Please log in to your administrator account.", nil)
			c.Abort()
			return
		}
		// 继续处理请求
		c.Next()
	}
}
