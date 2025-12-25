package dto

/**
 *
 *  User: System
 *  Date: 2025-09-11 14:05:28
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type QuestionLikeRequest struct {
	QuestionId int64 `json:"question_id" binding:"required"`
}
