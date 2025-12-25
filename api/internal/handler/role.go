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
 *  Date: 2025-10-16 21:49:37
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterRoleRoutes 注册路由
func RegisterRoleRoutes(r *gin.Engine) {
	h := NewRoleHandler()
	hr := r.Group("role")
	hr.Use(middleware.AdminHandler())
	{
		hr.POST("/get.json", h.Get)
		hr.POST("/add.json", h.Add)
		hr.POST("/edit.json", h.Edit)
	}
}

type RoleHandler struct {
	roleService *service.RoleService
}

func NewRoleHandler() *RoleHandler {
	return &RoleHandler{
		roleService: service.NewRoleService(),
	}
}

// Get 测试
func (h *RoleHandler) Get(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.RoleGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.roleService.Get(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// Add 测试
func (h *RoleHandler) Add(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.RoleAddRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.roleService.Add(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// Edit 测试
func (h *RoleHandler) Edit(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.RoleUpdateRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.roleService.Edit(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}
