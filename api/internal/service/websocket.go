package service

import (
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/ws"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/9/2 00:50
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: websocket业务
 *
 */

type WebSocketService struct {
}

func NewWebSocketService() *WebSocketService {
	return &WebSocketService{}
}

type data struct {
	To  int64  `json:"to"`
	Msg string `json:"msg"`
}

// Heartbeat 心跳
func (s *WebSocketService) Heartbeat(conn *ws.Connection, msg *ws.WsMessage) {

	conn.Hub.SendToUser(conn.UserID, "pong", time.Now().Unix())
}

// PushMessage 推送消息
func (s *WebSocketService) PushMessage(conn *ws.Hub, params *dto.WebSocketPushMessageRequest) error {

	return nil
}
