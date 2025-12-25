package dto

/**
 *
 *  User: xuqing
 *  Date: 2025/9/2 10:09
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: websocket业务
 *
 */

type WebSocketPushMessageRequest struct {
	UserID int64       `json:"user_id" binding:"required"`
	Type   string      `json:"type" binding:"required"`
	Data   interface{} `json:"data" binding:"required"`
}
