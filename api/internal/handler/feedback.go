package handler

import (
	"ugc/api/internal/dto"
	"ugc/api/internal/middleware"
	"ugc/api/internal/pkg/response"
	"ugc/api/internal/pkg/validate"
	"ugc/api/internal/service"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: System
 *  Date: 2025-09-14 12:25:18
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterFeedbackRoutes 注册路由
func RegisterFeedbackRoutes(r *gin.Engine) {
	h := NewFeedbackHandler()
	hr := r.Group("feedback")
	{
		hr.POST("/add.json", h.Add)

	}
	adminHr := r.Group("feedback")
	adminHr.Use(middleware.AdminHandler())
	{
		// 管理业务
		adminHr.POST("/list.json", h.List)
		adminHr.POST("/editStatus.json", h.EditStatus)
	}
}

type FeedbackHandler struct {
	feedbackService *service.FeedbackService
}

func NewFeedbackHandler() *FeedbackHandler {
	return &FeedbackHandler{
		feedbackService: service.NewFeedbackService(),
	}
}

// Add 提交反馈
func (h *FeedbackHandler) Add(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.FeedbackAddRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.feedbackService.Add(userId, input.Content); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// List 获取反馈列表
func (h *FeedbackHandler) List(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.FeedbackListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.feedbackService.List(userId, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// EditStatus 修改反馈状态
func (h *FeedbackHandler) EditStatus(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.FeedbackUpdateRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.feedbackService.EditStatus(userId, input.Id, input.Status); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}
