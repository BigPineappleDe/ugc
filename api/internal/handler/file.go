package handler

import (
	"fmt"
	"io"
	"os"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/constant"
	"ugc/api/internal/pkg/response"
	"ugc/api/internal/pkg/validate"
	"ugc/api/internal/service"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: System
 *  Date: 2025-08-17 22:05:02
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterFileRoutes 注册路由
func RegisterFileRoutes(r *gin.Engine) {
	h := NewFileHandler()
	hr := r.Group("file")
	{
		hr.POST("/upload.json", h.Upload)
		hr.GET("/get.json", h.GetFile)
	}
}

type FileHandler struct {
	fileService *service.FileService
}

func NewFileHandler() *FileHandler {
	return &FileHandler{
		fileService: service.NewFileService(),
	}
}

// Upload 文件上传
func (h *FileHandler) Upload(c *gin.Context) {
	// 这些是JSON必传项
	input, err := validate.ParseAndValidate[dto.FileUploadRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userID := c.GetInt64(constant.AuthUserID)
	result, err := h.fileService.UploadFile(userID, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetFile 获取文件二进制流
func (h *FileHandler) GetFile(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.FileGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.fileService.GetFile(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	if result.FileId == 0 {
		response.Error(c, "file does not exist.")
		return
	}
	//打开文件
	f, err := os.Open(result.FilePath)
	if err != nil {
		response.Error(c, "failed to open file: "+err.Error())
		return
	}
	defer f.Close()
	// 设置响应头
	c.Header("Content-Type", result.MimeType)
	//c.Header("Content-Length", fmt.Sprintf("%d", result.FileSize))
	c.Header("Content-Disposition", "inline; filename="+result.FileName)
	// 流式传输文件内容
	_, err = io.Copy(c.Writer, f)
	if err != nil {
		// 这里不要返回错误，因为可能客户端已经断开连接
		fmt.Printf("failed to stream file: %v\n", err)
	}
}
