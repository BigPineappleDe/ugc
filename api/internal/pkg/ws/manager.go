package ws

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
	"ugc/api/internal/pkg/config"
	"ugc/api/internal/pkg/logger"

	"github.com/gorilla/websocket"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/9/2 00:37
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: websocket管理器
 *
 */
// 定义连接的读写等待时间
const (
	writeWait      = 10 * time.Second
	pongWait       = 60 * time.Second
	pingPeriod     = (pongWait * 9) / 10
	maxMessageSize = 512
)

var Upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return config.GetConfig().Server.CrossDomain
	},
}

// WsMessage 统一消息格式
type WsMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

// Hub 是 WebSocket 的核心管理器，采用单例模式
type Hub struct {
	clients         map[*Connection]bool
	clientsByUserID map[int64]*Connection
	register        chan *Connection
	unregister      chan *Connection
	message         chan *Message
	messageHandlers map[string]MessageHandler
}

// Message 是 Hub 内部消息传递的结构体
type Message struct {
	Connection *Connection
	Data       []byte
}

// MessageHandler 定义了消息处理函数的签名
type MessageHandler func(conn *Connection, msg *WsMessage)

var (
	hubInstance *Hub
	once        sync.Once
)

// GetHubInstance 获取 Hub 的单例实例
func GetHubInstance() *Hub {
	once.Do(func() {
		hubInstance = &Hub{
			clients:         make(map[*Connection]bool),
			clientsByUserID: make(map[int64]*Connection),
			register:        make(chan *Connection),
			unregister:      make(chan *Connection),
			message:         make(chan *Message),
			messageHandlers: make(map[string]MessageHandler),
		}
		go hubInstance.run()
	})
	return hubInstance
}

// GetConnectionByUserID 根据用户ID获取连接
func (h *Hub) GetConnectionByUserID(userID int64) (*Connection, bool) {
	conn, ok := h.clientsByUserID[userID]
	return conn, ok
}

// RegisterHandler 注册一个消息处理器，按类型分发
func (h *Hub) RegisterHandler(messageType string, handler MessageHandler) {
	h.messageHandlers[messageType] = handler
}

// run 方法在后台运行 Hub
func (h *Hub) run() {
	for {
		select {
		case conn := <-h.register:
			h.clients[conn] = true
			if conn.UserID != 0 {
				h.clientsByUserID[conn.UserID] = conn
			}
			//logger.Log.Info(fmt.Sprintf("Client registered. Total clients: %d", len(h.clients)))
		case conn := <-h.unregister:
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				if conn.UserID != 0 {
					delete(h.clientsByUserID, conn.UserID)
				}
				close(conn.send)
				//logger.Log.Info(fmt.Sprintf("Client unregistered. Total clients: %d", len(h.clients)))
			}
		case msg := <-h.message:
			var wsMsg WsMessage
			if err := json.Unmarshal(msg.Data, &wsMsg); err == nil {
				if handler, ok := h.messageHandlers[wsMsg.Type]; ok {
					handler(msg.Connection, &wsMsg)
				} else {
					logger.Log.Error(fmt.Sprintf("No handler registered for message type: %s", wsMsg.Type))
				}
			} else {
				logger.Log.Error(fmt.Sprintf("Received malformed JSON message: %v", err))
			}
		}
	}
}

// Connection 封装了一个 WebSocket 连接
type Connection struct {
	Hub    *Hub
	ws     *websocket.Conn
	send   chan []byte
	UserID int64
}

// NewConnection 创建并返回一个新的 Connection 实例
func NewConnection(ws *websocket.Conn, userId int64) *Connection {
	hub := GetHubInstance()
	conn := &Connection{
		Hub:    hub,
		ws:     ws,
		send:   make(chan []byte, 256),
		UserID: userId,
	}
	hub.register <- conn
	return conn
}

// ReadPump 负责从 WebSocket 连接中接收消息
func (c *Connection) ReadPump() {
	defer c.ws.Close()
	defer func() {
		c.Hub.unregister <- c
	}()

	c.ws.SetReadLimit(maxMessageSize)
	c.ws.SetReadDeadline(time.Now().Add(pongWait))
	c.ws.SetPongHandler(func(string) error {
		c.ws.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	for {
		_, message, err := c.ws.ReadMessage()
		if err != nil {
			logger.Log.Error(fmt.Sprintf("ReadPump read error: %v", err))
			break
		}
		GetHubInstance().message <- &Message{Connection: c, Data: message}
	}
}

// WritePump 负责将消息写入 WebSocket 连接
func (c *Connection) WritePump() {
	ticker := time.NewTicker(pingPeriod)
	defer c.ws.Close()
	defer ticker.Stop()

	for {
		select {
		case message, ok := <-c.send:
			if !ok {
				c.ws.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}
			c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.WriteMessage(websocket.TextMessage, message); err != nil {
				logger.Log.Error(fmt.Sprintf("WritePump write error: %v", err))
				return
			}
		case <-ticker.C:
			c.ws.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.ws.WriteMessage(websocket.PingMessage, nil); err != nil {
				logger.Log.Error(fmt.Sprintf("WritePump ping error: %v", err))
				return
			}
		}
	}
}

// SendJSONMessage 是暴露给外部的发送接口，用于发送 JSON 消息
func (c *Connection) SendJSONMessage(messageType string, data interface{}) error {
	msg := WsMessage{
		Type: messageType,
	}
	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			logger.Log.Error(fmt.Sprintf("Failed to marshal JSON data: %v", err))
			return err
		}
		msg.Data = jsonData
	}

	finalMsg, err := json.Marshal(msg)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("Failed to marshal final JSON message: %v", err))
		return err
	}

	c.send <- finalMsg
	return nil
}

// SendToUser 发送消息给指定用户
func (h *Hub) SendToUser(userID int64, messageType string, data interface{}) error {
	conn, ok := h.GetConnectionByUserID(userID)
	if !ok {
		logger.Log.Error(fmt.Sprintf("User not found or not connected: %s", userID))
		return fmt.Errorf("user %d not found or not connected", userID) // 或者返回一个自定义错误
	}
	return conn.SendJSONMessage(messageType, data)
}
