package dto

/**
 *
 *  User: System
 *  Date: 2025-10-14 16:31:10
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type HiddenAddRequest struct {
	BusinessType string `json:"business_type" binding:"required"`
	BusinessId   int64  `json:"business_id" binding:"required"`
}
