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
 *  Date: 2025-09-22 17:42:59
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// RegisterRoomRoutes 注册路由
func RegisterRoomRoutes(r *gin.Engine) {
	h := NewRoomHandler()
	hr := r.Group("room")
	{
		hr.POST("/get.json", h.GetRoom)
		hr.POST("/list.json", h.GetRoomList)
	}
}

type RoomHandler struct {
	roomService *service.RoomService
}

func NewRoomHandler() *RoomHandler {
	return &RoomHandler{
		roomService: service.NewRoomService(),
	}
}

// GetRoom 获取私信的房间
func (h *RoomHandler) GetRoom(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.RoomGetRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	result, err := h.roomService.GetRoom(userId, input.MemberId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// GetRoomList 获取私信房间列表
func (h *RoomHandler) GetRoomList(c *gin.Context) {
	userId := c.GetInt64("user_id")
	result, err := h.roomService.GetRoomList(userId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}
