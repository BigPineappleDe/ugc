package repository

/**
 *
 *  User: System
 *  Date: 2025-09-22 17:42:35
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcRooms struct {
	RoomId     int64  `db:"room_id" json:"room_id"`       //房间ID
	Name       string `db:"name" json:"name"`             //房间名
	OwnerId    int64  `db:"owner_id" json:"owner_id"`     //
	CreatedAt  int64  `db:"created_at" json:"created_at"` //
	LastChatAt int64  `db:"last_chat_at" json:"last_chat_at"`
}

// UgcRoomsRepository 数据交互接口
type UgcRoomsRepository interface {
	GetRoom(sender, receiver int64) (*UgcRooms, error)
	Add(sender, receiver int64) (int64, error)
	ReloadLastChatAt(roomId int64) error
	GetRoomList(userId int64) ([]*UgcRooms, error)
}
