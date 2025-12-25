package handler

import (
	"fmt"
	"strconv"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/response"
	"ugc/api/internal/pkg/validate"
	wsLib "ugc/api/internal/pkg/ws"
	"ugc/api/internal/service"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/9/1 22:49
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: websocket业务
 *
 */

// RegisterWebSocketRouters 注册websocket路由
func RegisterWebSocketRouters(r *gin.Engine) {
	h := NewWebSocketHandler()
	wsr := r.Group("socket")
	{
		wsr.GET("/:userId", h.Connect)
		wsr.POST("/push.json", h.PushMessage)
	}
}

// WebSocketHandler websocket业务处理
type WebSocketHandler struct {
	wsHub     *wsLib.Hub
	wsService *service.WebSocketService
}

// NewWebSocketHandler 创建websocket业务处理
func NewWebSocketHandler() *WebSocketHandler {
	hub := wsLib.GetHubInstance()
	wsService := service.NewWebSocketService()
	// 将新连接注册到Hub上
	hub.RegisterHandler("ping", wsService.Heartbeat)

	return &WebSocketHandler{
		wsHub:     hub,
		wsService: wsService,
	}
}

// Connect 创建websocket连接
func (ws *WebSocketHandler) Connect(c *gin.Context) {
	// 1.获取UserID
	userIDStr := c.Param("userId")
	userID, err := strconv.ParseInt(userIDStr, 10, 64)
	if err != nil {
		response.Error(c, "user not exist.")
		return
	}
	// 2.升级连接
	conn, err := wsLib.Upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("Failed to upgrade connection for user %s: %v", userID, err))
		return
	}
	// 创建连接
	clientConn := wsLib.NewConnection(conn, userID)

	go clientConn.ReadPump()
	go clientConn.WritePump()
}

// PushMessage 推送消息
func (ws *WebSocketHandler) PushMessage(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.WebSocketPushMessageRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	ws.wsService.PushMessage(ws.wsHub, input)
}
