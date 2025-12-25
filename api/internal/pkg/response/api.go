package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 21:33
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

type Api struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data"`
}

// JSON 响应：code + msg + data
func JSON(c *gin.Context, code int, msg string, data interface{}) {
	c.JSON(http.StatusOK, Api{
		Code: code,
		Msg:  msg,
		Data: data,
	})
}

// Success 快捷成功响应，data 可选
func Success(c *gin.Context, data interface{}) {
	JSON(c, http.StatusOK, "success", data)
}

// Error 快捷失败响应
func Error(c *gin.Context, msg string) {
	JSON(c, http.StatusBadRequest, msg, nil)
}
