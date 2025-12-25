package dto

/**
 *
 *  User: System
 *  Date: 2025-09-12 22:57:44
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type QuestionCollectionRequest struct {
	QuestionId int64 `json:"question_id" binding:"required"`
}
