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
 *  Date: 2025-09-16 00:38:19
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterTagRoutes 注册路由
func RegisterTagRoutes(r *gin.Engine) {
	h := NewTagHandler()
	hr := r.Group("tag")
	{
		hr.POST("/count.json", h.GetTagCount)
		hr.POST("/get.json", h.GetTag)
		hr.POST("/same.json", h.GetSameList)
		hr.POST("/list.json", h.GetList)

		ur := hr.Group("user")
		{
			ur.POST("/top.json", h.GetTopUserList)
		}
	}
}

type TagHandler struct {
	tagService *service.TagService
}

func NewTagHandler() *TagHandler {
	return &TagHandler{
		tagService: service.NewTagService(),
	}
}

// GetTopUserList 获取主要贡献者
func (h *TagHandler) GetTopUserList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.TagGetTopUserListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.tagService.GetTopUserList(userId, input.TagId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetSameList 获取相同话题
func (h *TagHandler) GetSameList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.TagGetSameListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.tagService.GetSameList(input.TagId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetTag 获取话题信息
func (h *TagHandler) GetTag(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.TagGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	if input.TagId == 0 && input.TagName == "" {
		response.Error(c, "The request parameter is empty.")
		return
	}
	result, err := h.tagService.Get(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetTagCount 获取标记的统计数据
func (h *TagHandler) GetTagCount(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.TagGetCountRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.tagService.GetTagCount(input.TagId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetList 获取标签列表
func (h *TagHandler) GetList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.TagGetListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.tagService.GetList(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}
