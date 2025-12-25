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
 *  Date: 2025-08-21 22:39:53
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterCategoryRoutes 注册路由
func RegisterCategoryRoutes(r *gin.Engine) {
	h := NewCategoryHandler()
	hr := r.Group("category")
	{
		hr.POST("/get.json", h.Get)
	}
	adminHr := r.Group("category")
	adminHr.Use(middleware.AdminHandler())
	{
		adminHr.POST("/add.json", h.Add)
		adminHr.POST("/edit.json", h.Edit)
		adminHr.POST("/del.json", h.Del)
	}
}

type CategoryHandler struct {
	categoryService *service.CategoryService
}

func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{
		categoryService: service.NewCategoryService(),
	}
}

// Add 添加分类
func (h *CategoryHandler) Add(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.CategoryAddRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userID := c.GetInt64("user_id")
	if err := h.categoryService.Add(userID, *input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// Get 获取分类
func (h *CategoryHandler) Get(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.CategoryGetRequest](c)
	userID := c.GetInt64("user_id")
	result, err := h.categoryService.Get(userID, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// Edit 编辑分类
func (h *CategoryHandler) Edit(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.CategoryEditRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userID := c.GetInt64("user_id")

	if err := h.categoryService.Edit(userID, *input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// Del 删除分类
func (h *CategoryHandler) Del(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.CategoryDelRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userID := c.GetInt64("user_id")
	if err := h.categoryService.Del(userID, input.CategoryId); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}
