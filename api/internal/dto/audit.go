package dto

/**
 *
 *  User: System
 *  Date: 2025-10-14 14:10:41
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type AuditOrderByRequest struct {
	SubmitAt int `json:"submit_at"`
}

type AuditGetListRequest struct {
	Page         int                 `json:"page" binding:"required"`
	PageSize     int                 `json:"page_size" binding:"required"`
	Status       int                 `json:"status"`
	BusinessType string              `json:"business_type"`
	OrderBy      AuditOrderByRequest `json:"order_by"`
}

type AuditSubmitRequest struct {
	AuditId int64  `json:"audit_id" binding:"required"`
	Action  int    `json:"action" binding:"required"`
	Comment string `json:"comment" binding:"required"`
}

type AuditAddRequest struct {
	BusinessId   int64  `json:"business_id" binding:"required"`
	BusinessType string `json:"business_type" binding:"required"`
	Comment      string `json:"comment" binding:"required"`
}

type AuditGetBusinessRequest struct {
	BusinessId   int64  `json:"business_id" binding:"required"`
	BusinessType string `json:"business_type" binding:"required"`
}
