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
 *  Date: 2025-08-17 01:29:28
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterSysCfgRoutes 注册路由
func RegisterSysCfgRoutes(r *gin.Engine) {
	h := NewSysCfgHandler()
	hr := r.Group("sysCfg")
	{
		hr.POST("/remind.json", h.GetUserRemind)
		//hr.POST("/test.json", h.Test)
		hr.POST("/dashboard.json", h.GetDashboard)
	}
}

type SysCfgHandler struct {
	sysCfgService *service.SysCfgService
}

func NewSysCfgHandler() *SysCfgHandler {
	return &SysCfgHandler{
		sysCfgService: service.NewSysCfgService(),
	}
}

// Test 测试
func (h *SysCfgHandler) Test(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.SysCfgTestRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result := h.sysCfgService.Test(input)
	response.Success(c, result)
	return
}

func (h *SysCfgHandler) GetDashboard(c *gin.Context) {
	result, err := h.sysCfgService.GetDashboard()
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *SysCfgHandler) GetUserRemind(c *gin.Context) {
	userId := c.GetInt64("user_id")
	result, err := h.sysCfgService.GetUserRemind(userId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}
