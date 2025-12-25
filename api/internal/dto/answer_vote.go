package dto

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:22:39
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type AnswerVoteLikeRequest struct {
	AnswerId int64 `json:"answer_id" binding:"required"`
}
