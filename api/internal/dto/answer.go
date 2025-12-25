package dto

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:22:08
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type AnswerGetListRequest struct {
	ParentAnswerId int64  `json:"parent_id"`
	QuestionId     int64  `json:"question_id" binding:"required"`
	Type           string `json:"type"`
}

type AnswerAddRequest struct {
	QuestionId int64  `json:"question_id" binding:"required"`
	AnswerId   int64  `json:"answer_id"`
	Content    string `json:"content" binding:"required"`
	ReplyBy    int64  `json:"reply_by"`
}
