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
 *  Date: 2025-08-21 22:22:08
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterAnswerRoutes 注册路由
func RegisterAnswerRoutes(r *gin.Engine) {
	h := NewAnswerHandler()
	hr := r.Group("answer")
	{
		hr.POST("/get.json", h.GetList)
		hr.POST("/add.json", h.Add)

		hrc := hr.Group("/vote")
		{
			hrc.POST("/like.json", h.VoteLike)
		}
	}
}

type AnswerHandler struct {
	answerService     *service.AnswerService
	answerVoteService *service.AnswerVoteService
}

func NewAnswerHandler() *AnswerHandler {
	return &AnswerHandler{
		answerService:     service.NewAnswerService(),
		answerVoteService: service.NewAnswerVoteService(),
	}
}

// GetList 获取回答列表
func (h *AnswerHandler) GetList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.AnswerGetListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.answerService.GetList(userId, input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// Add 添加回答
func (h *AnswerHandler) Add(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.AnswerAddRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.answerService.Add(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

// VoteLike 点赞
func (h *AnswerHandler) VoteLike(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.AnswerVoteLikeRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.answerVoteService.Like(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}
