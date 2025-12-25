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
 *  Date: 2025-08-21 22:20:56
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterQuestionRoutes 注册路由
func RegisterQuestionRoutes(r *gin.Engine) {
	h := NewQuestionHandler()
	hr := r.Group("question")
	{
		hr.POST("/add.json", h.Add)
		hr.POST("/get.json", h.Get)
		hr.POST("/list.json", h.GetList)
		hr.POST("/like.json", h.Like)
		hr.POST("/collection.json", h.Collection)
		hr.POST("/events.json", h.GetUserEventList)
		hr.POST("/topic.json", h.GetTopicList)
		hr.POST("/review.json", h.ReviewArticle)

		ahr := hr.Group("admin")
		ahr.Use(middleware.AdminHandler())
		{
			ahr.POST("/get.json", h.GetAdminList)
			ahr.POST("/editStatus.json", h.EditAdminStatus)
			ahr.POST("/editAuditor.json", h.EditAdminAuditor)
		}

	}
}

type QuestionHandler struct {
	questionService           *service.QuestionService
	questionLikeService       *service.QuestionLikeService
	questionCollectionService *service.QuestionCollectionService
}

func NewQuestionHandler() *QuestionHandler {
	return &QuestionHandler{
		questionService:           service.NewQuestionService(),
		questionLikeService:       service.NewQuestionLikeService(),
		questionCollectionService: service.NewQuestionCollectionService(),
	}
}

// Add 添加文章内容
func (h *QuestionHandler) Add(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionAddRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userID := c.GetInt64("user_id")
	lastId, err := h.questionService.Add(input, userID)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, lastId)
	return
}

// Get 获取文章内容
func (h *QuestionHandler) Get(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.questionService.Get(userId, input.QuestionId, input.IsShowContent)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetList 获取文章列表
func (h *QuestionHandler) GetList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionGetListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.questionService.GetList(userId, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// Like 点赞
func (h *QuestionHandler) Like(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionLikeRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.questionLikeService.Like(userId, input.QuestionId); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// Collection 关注
func (h *QuestionHandler) Collection(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionCollectionRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.questionCollectionService.Collection(userId, input.QuestionId); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// GetUserEventList 获取用户事件列表
func (h *QuestionHandler) GetUserEventList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionGetUserEventListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.questionService.GetUserEventList(input.EventType, input.UserId, input.Page, input.PageSize)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetTopicList 获取话题文章列表
func (h *QuestionHandler) GetTopicList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionGetTopicListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.questionService.GetTopicList(userId, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// ReviewArticle 审核文章
func (h *QuestionHandler) ReviewArticle(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionReviewRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	if err := h.questionService.ReviewArticle(input.QuestionId, input.Status); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// GetAdminList 获取管理列表
func (h *QuestionHandler) GetAdminList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionAdminGetListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.questionService.GetAdminList(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}

// EditAdminStatus 修改管理状态
func (h *QuestionHandler) EditAdminStatus(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionAdminEditStatusRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.questionService.EditAdminStatus(userId, input.QuestionId, input.Type); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

// EditAdminAuditor 修改管理审核人
func (h *QuestionHandler) EditAdminAuditor(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.QuestionAdminEditAuditorRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.questionService.EditAdminAuditor(userId, input.QuestionId, input.AuditorId); err != nil {
		response.Error(c, err.Error())
	}
	response.Success(c, nil)
}
