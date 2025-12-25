package dto

/**
 *
 *  User: System
 *  Date: 2025-10-17 00:23:51
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type OperLoggerGetRequest struct {
	BusinessType string `json:"business_type" binding:"required"`
	BusinessId   int64  `json:"business_id" binding:"required"`
}

type OperLoggerListRequest struct {
	Page     int `json:"page" binding:"required"`
	PageSize int `json:"page_size" binding:"required"`
}
