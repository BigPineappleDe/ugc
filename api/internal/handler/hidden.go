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
 *  Date: 2025-10-14 16:31:10
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterHiddenRoutes 注册路由
func RegisterHiddenRoutes(r *gin.Engine) {
	h := NewHiddenHandler()
	hr := r.Group("hidden")
	{
		hr.POST("/add.json", h.Add)
	}
}

type HiddenHandler struct {
	hiddenService *service.HiddenService
}

func NewHiddenHandler() *HiddenHandler {
	return &HiddenHandler{
		hiddenService: service.NewHiddenService(),
	}
}

// Add 测试
func (h *HiddenHandler) Add(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.HiddenAddRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result := h.hiddenService.Add(userId, input)
	response.Success(c, result)
	return
}
