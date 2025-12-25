package dto

/**
 *
 *  User: System
 *  Date: 2025-09-22 17:42:59
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type RoomGetRequest struct {
	MemberId int64 `json:"member_id" binding:"required"`
}
