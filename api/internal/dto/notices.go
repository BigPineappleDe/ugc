package dto

/**
 *
 *  User: System
 *  Date: 2025-09-17 22:05:35
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type NoticesGetListRequest struct {
	Page     int    `json:"page" binding:"required"`
	PageSize int    `json:"page_size" binding:"required"`
	Type     string `json:"type"` // 通知类型 空就是所有
}
