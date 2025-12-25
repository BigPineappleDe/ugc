package dto

/**
 *
 *  User: System
 *  Date: 2025-09-16 00:38:19
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type TagGetTopUserListRequest struct {
	TagId int64 `json:"tag_id" binding:"required"`
}

type TagGetSameListRequest struct {
	TagId int64 `json:"tag_id" binding:"required"`
}

type TagGetRequest struct {
	TagId   int64  `json:"tag_id"`
	TagName string `json:"tag_name"`
}

type TagGetCountRequest struct {
	TagId int64 `json:"tag_id" binding:"required"`
}
type TagGetListRequest struct {
	Page     int `json:"page" binding:"required"`
	PageSize int `json:"page_size" binding:"required"`
}
