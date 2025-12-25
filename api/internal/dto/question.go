package dto

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:20:56
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type QuestionAddRequest struct {
	CategoryId int64    `json:"category_id" binding:"required"`
	Content    string   `json:"content" binding:"required"`
	IsDraft    int      `json:"is_draft"`
	Tags       []string `json:"tags"`
	Title      string   `json:"title" binding:"required"`
	QuestionId int64    `json:"question_id"`
}

type QuestionGetRequest struct {
	QuestionId    int64 `json:"question_id" binding:"required"`
	IsShowContent int   `json:"show"`
}

type QuestionGetListRequest struct {
	CategoryId   int64  `json:"category_id"`
	CategoryName string `json:"category_name"`
	Page         int    `json:"page"`
	PageSize     int    `json:"page_size"`
	Type         string `json:"type"`
	Recommend    int    `json:"recommend"`
	RecommendCat int    `json:"recommend_cat"`
	IsAdmin      int    `json:"is_admin"`
	IsDraft      int    `json:"is_draft"`
	Status       int    `json:"status"`

	Content     string `json:"content"`
	ContentType string `json:"content_type"`
	ReleaseDate string `json:"release_date"`
}

type QuestionGetUserEventListRequest struct {
	EventType string `json:"type"`
	UserId    int64  `json:"user_id" binding:"required"`
	Page      int    `json:"page" binding:"required"`
	PageSize  int    `json:"page_size" binding:"required"`
}

type QuestionGetTopicListRequest struct {
	TageId   int64  `json:"tag_id" binding:"required"`
	Page     int    `json:"page" binding:"required"`
	PageSize int    `json:"page_size" binding:"required"`
	Type     string `json:"type" binding:"required"`
}

type QuestionReviewRequest struct {
	QuestionId int64 `json:"question_id" binding:"required"`
	Status     int   `json:"status" binding:"required"`
}

type QuestionAdminGetListRequest struct {
	Search      string `json:"search"`
	Status      string `json:"status" binding:"required"`
	TimeSort    int    `json:"time_sort"`
	ReportCount int    `json:"report_count"`
	Page        int    `json:"page" binding:"required"`
	PageSize    int    `json:"page_size" binding:"required"`
}

type QuestionAdminEditStatusRequest struct {
	QuestionId int64  `json:"question_id" binding:"required"`
	Type       string `json:"type" binding:"required"`
}

type QuestionAdminEditAuditorRequest struct {
	QuestionId int64 `json:"question_id" binding:"required"`
	AuditorId  int64 `json:"auditor_id" binding:"required"`
}
