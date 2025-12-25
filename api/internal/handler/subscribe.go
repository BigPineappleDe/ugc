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
 *  Date: 2025-09-14 15:37:30
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterSubscribeRoutes 注册路由
func RegisterSubscribeRoutes(r *gin.Engine) {
	h := NewSubscribeUserHandler()
	hr := r.Group("subscribe")
	{
		ur := hr.Group("/user")
		{
			ur.POST("/event.json", h.UserEvent)
			ur.POST("/status.json", h.UserStatus)
			ur.POST("/count.json", h.UserSubscribedCount)
		}
		tr := hr.Group("/tag")
		{
			tr.POST("/get.json", h.GetUserTagSubscribe)
			tr.POST("/list.json", h.GetUserTagSubscribeList)
			tr.POST("/event.json", h.EventUserTagSubscribe)
		}
	}
}

type SubscribeHandler struct {
	UserSubscribeService *service.UserSubscribeService
	tagSubscribeService  *service.TagSubscribeService
}

func NewSubscribeUserHandler() *SubscribeHandler {
	return &SubscribeHandler{
		UserSubscribeService: service.NewUserSubscribeService(),
		tagSubscribeService:  service.NewTagSubscribeService(),
	}
}

// UserEvent 关注用户事件
func (h *SubscribeHandler) UserEvent(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.SubscribeUserEventRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.UserSubscribeService.UserEvent(userId, input.UserId); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// UserStatus 获取用户的关注状态
func (h *SubscribeHandler) UserStatus(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.SubscribeUserStatusRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.UserSubscribeService.UserStatus(userId, input.UserId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// UserSubscribedCount 获取用户被订阅数
func (h *SubscribeHandler) UserSubscribedCount(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.SubscribeUserSubscribedCountRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.UserSubscribeService.GetUserSubscribedCount(input.UserId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetUserTagSubscribe 获取订阅的话题
func (h *SubscribeHandler) GetUserTagSubscribe(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.TagSubscribeRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.tagSubscribeService.GetUserTagSubscribe(userId, input.TagId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// EventUserTagSubscribe 用户订阅事件
func (h *SubscribeHandler) EventUserTagSubscribe(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.TagSubscribeEventRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.tagSubscribeService.EventUserTagSubscribe(userId, input.TagId); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// GetUserTagSubscribeList 获取用户订阅话题列表
func (h *SubscribeHandler) GetUserTagSubscribeList(c *gin.Context) {
	userId := c.GetInt64("user_id")
	result, err := h.tagSubscribeService.GetUserTagSubscribeList(userId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}
