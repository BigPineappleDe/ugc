package dto

/**
 *
 *  User: System
 *  Date: 2025-09-14 12:25:18
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type FeedbackAddRequest struct {
	Content string `json:"content" binding:"required"`
}

type FeedbackListRequest struct {
	Page     int `json:"page" binding:"required"`
	PageSize int `json:"page_size" binding:"required"`
	Status   int `json:"status"`
}

type FeedbackUpdateRequest struct {
	Id     int64 `json:"id" binding:"required"`
	Status int   `json:"status" binding:"required"`
}
