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
 *  Date: 2025-10-14 14:10:41
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterAuditRoutes 注册路由
func RegisterAuditRoutes(r *gin.Engine) {
	h := NewAuditHandler()
	hr := r.Group("audit")
	{
		hr.POST("/getList.json", h.GetList)
		hr.POST("/submit.json", h.Submit)
		hr.POST("/add.json", h.Add)
		hr.POST("/getBusiness.json", h.GetBusiness)
	}
}

type AuditHandler struct {
	auditService *service.AuditService
}

func NewAuditHandler() *AuditHandler {
	return &AuditHandler{
		auditService: service.NewAuditService(),
	}
}

// GetList 测试
func (h *AuditHandler) GetList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.AuditGetListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.auditService.GetList(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// Submit 提交审核
func (h *AuditHandler) Submit(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.AuditSubmitRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err = h.auditService.Submit(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

func (h *AuditHandler) Add(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.AuditAddRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err = h.auditService.Add(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *AuditHandler) GetBusiness(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.AuditGetBusinessRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.auditService.GetBusiness(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}
