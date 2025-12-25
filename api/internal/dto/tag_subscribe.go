package dto

/**
 *
 *  User: System
 *  Date: 2025-09-16 20:29:13
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type TagSubscribeRequest struct {
	TagId int64 `json:"tag_id" binding:"required"`
}
type TagSubscribeEventRequest struct {
	TagId int64 `json:"tag_id" binding:"required"`
}
