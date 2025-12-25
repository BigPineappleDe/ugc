package handler

import (
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/response"
	"ugc/api/internal/pkg/validate"
	"ugc/api/internal/service"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: System
 *  Date: 2025-09-21 23:11:48
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterMessageRoutes 注册路由
func RegisterMessageRoutes(r *gin.Engine) {
	h := NewMessageHandler()
	hr := r.Group("message")
	{
		hr.POST("/get.json", h.Get)
		hr.POST("/send.json", h.Send)
		hr.POST("/getUnreadCount.json", h.GetUnreadCount)
		hr.POST("/getLastContent.json", h.GetLastContent)
	}
}

type MessageHandler struct {
	messageService *service.MessageService
}

func NewMessageHandler() *MessageHandler {
	return &MessageHandler{
		messageService: service.NewMessageService(),
	}
}

// Get 获取通讯录消息
func (h *MessageHandler) Get(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.MessageGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.messageService.Get(userId, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// Send 发送消息
func (h *MessageHandler) Send(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.MessageSendRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.messageService.Send(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// GetUnreadCount 获取未读统计数
func (h *MessageHandler) GetUnreadCount(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.MessageGetUnreadCountRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	count, err := h.messageService.GetUnreadCount(userId, input.RoomId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, count)
}

// GetLastContent 获取最后一条消息
func (h *MessageHandler) GetLastContent(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.MessageGetLastContentRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.messageService.GetLastContent(input.RoomId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}
