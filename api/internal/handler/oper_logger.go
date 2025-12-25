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
 *  Date: 2025-10-17 00:23:51
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterOperLoggerRoutes 注册路由
func RegisterOperLoggerRoutes(r *gin.Engine) {
	h := NewOperLoggerHandler()
	hr := r.Group("operLogger")
	hr.Use(middleware.AdminHandler())
	{
		hr.POST("/test.json", h.Test)
		hr.POST("/get.json", h.Get)
		hr.POST("/list.json", h.List)
	}
}

type OperLoggerHandler struct {
	operLoggerService *service.OperLoggerService
}

func NewOperLoggerHandler() *OperLoggerHandler {
	return &OperLoggerHandler{
		operLoggerService: service.NewOperLoggerService(),
	}
}

// Test 测试
func (h *OperLoggerHandler) Test(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.OperLoggerGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result := h.operLoggerService.Test(input)
	response.Success(c, result)
	return
}

func (h *OperLoggerHandler) Get(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.OperLoggerGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.operLoggerService.Get(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *OperLoggerHandler) List(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.OperLoggerListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.operLoggerService.List(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}
