package repository

/**
 *
 *  User: System
 *  Date: 2025-09-22 17:42:44
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcRoomMembers struct {
	Id       int64 `db:"id" json:"id"`               //
	RoomId   int64 `db:"room_id" json:"room_id"`     //房间ID
	UserId   int64 `db:"user_id" json:"user_id"`     //用户ID
	JoinedAt int   `db:"joined_at" json:"joined_at"` //加入时间
}

// UgcRoomMembersRepository 数据交互接口
type UgcRoomMembersRepository interface {
	GetRoom(sender, receiver int64) (*UgcRooms, error)
	Add(roomId, sender, receiver int64) error
	GetReceiver(roomId, userId int64) (*UgcRoomMembers, error)
	GetReceiverRoom(userId int64) ([]*UgcRoomMembers, error)
}
