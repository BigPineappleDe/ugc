package repository

/**
 *
 *  User: System
 *  Date: 2025-09-09 22:24:52
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcMessages struct {
	Id        int64  `db:"id" json:"id"`                 //
	RoomId    int64  `db:"room_id" json:"room_id"`       //房间ID
	SenderId  int64  `db:"sender_id" json:"sender_id"`   //发送者
	Content   string `db:"content" json:"content"`       //聊天内容
	Status    int    `db:"status" json:"status"`         //已读状态：0-未读；1-已读
	CreatedAt int64  `db:"created_at" json:"created_at"` //发送时间
	UpdatedAt int64  `db:"updated_at" json:"updated_at"` //更新时间
}

// UgcMessagesRepository 数据交互接口
type UgcMessagesRepository interface {
	GetList(roomId int64, page, pageSize int) ([]*UgcMessages, error)
	Add(roomId, senderId int64, content string) error
	GetUnreadCount(roomId, userId int64) (int64, error)
	GetLastContent(roomId int64) (string, error)
	UpdateStatus(roomId, receiver int64) error
}
