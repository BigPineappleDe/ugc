package dto

/**
 *
 *  User: System
 *  Date: 2025-09-14 15:37:30
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type SubscribeUserEventRequest struct {
	UserId int64 `json:"user_id" binding:"required"`
}

type SubscribeUserStatusRequest struct {
	UserId int64 `json:"user_id" binding:"required"`
}

type SubscribeUserSubscribedCountRequest struct {
	UserId int64 `json:"user_id" binding:"required"`
}
