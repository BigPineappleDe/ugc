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
 *  Date: 2025-09-17 22:05:35
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterNoticesRoutes 注册路由
func RegisterNoticesRoutes(r *gin.Engine) {
	h := NewNoticesHandler()
	hr := r.Group("notice")
	{
		hr.POST("/list.json", h.GetList)
		hr.POST("/remove.json", h.Remove)
		hr.POST("/allRead.json", h.AllRead)
	}
}

type NoticesHandler struct {
	noticesService *service.NoticesService
}

func NewNoticesHandler() *NoticesHandler {
	return &NoticesHandler{
		noticesService: service.NewNoticesService(),
	}
}

// GetList 获取通知列表
func (h *NoticesHandler) GetList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.NoticesGetListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.noticesService.GetList(userId, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// Remove 删除通知
func (h *NoticesHandler) Remove(c *gin.Context) {
	userId := c.GetInt64("user_id")
	err := h.noticesService.Remove(userId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, "删除成功")
}

// AllRead 全部已读
func (h *NoticesHandler) AllRead(c *gin.Context) {
	userId := c.GetInt64("user_id")
	err := h.noticesService.AllRead(userId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}
