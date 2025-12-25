package dto

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:39:53
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type CategoryGetRequest struct {
	IsClient     int    `json:"is_client"`
	CategoryId   int64  `json:"category_id"`
	CategoryName string `json:"category_name"`
}
type CategoryAddRequest struct {
	CategoryName string `json:"category_name" binding:"required"`
	CategoryDesc string `json:"category_desc" binding:"required"`
	IsDisplay    int    `json:"is_display"`
}
type CategoryEditRequest struct {
	CategoryId   int64  `json:"category_id" binding:"required"`
	CategoryName string `json:"category_name" binding:"required"`
	CategoryDesc string `json:"category_desc" binding:"required"`
	IsDisplay    int    `json:"is_display"`
}

type CategoryDelRequest struct {
	CategoryId int64 `json:"category_id" binding:"required"`
}
