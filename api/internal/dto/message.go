package dto

/**
 *
 *  User: System
 *  Date: 2025-09-21 23:11:48
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type MessageGetRequest struct {
	RoomId   int64 `json:"room_id" binding:"required"`
	Page     int   `json:"page" binding:"required"`
	PageSize int   `json:"page_size" binding:"required"`
}

type MessageSendRequest struct {
	RoomId  int64  `json:"room_id" binding:"required"`
	Content string `json:"content" binding:"required"`
}

type MessageGetUnreadCountRequest struct {
	RoomId int64 `json:"room_id" binding:"required"`
}

type MessageGetLastContentRequest struct {
	RoomId int64 `json:"room_id" binding:"required"`
}
