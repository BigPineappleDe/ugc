package dto

/**
 *
 *  User: System
 *  Date: 2025-10-16 21:49:37
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type RoleGetRequest struct{}

type RoleAddRequest struct {
	RoleName string  `json:"role_name" binding:"required"`
	RoleDesc string  `json:"role_desc" binding:"required"`
	AuthMenu string  `json:"auth_menu" binding:"required"`
	UserIds  []int64 `json:"user_ids"`
}

type RoleUpdateRequest struct {
	RoleId   int64   `json:"role_id" binding:"required"`
	RoleName string  `json:"role_name" binding:"required"`
	RoleDesc string  `json:"role_desc" binding:"required"`
	AuthMenu string  `json:"auth_menu" binding:"required"`
	UserIds  []int64 `json:"user_ids"`
}
