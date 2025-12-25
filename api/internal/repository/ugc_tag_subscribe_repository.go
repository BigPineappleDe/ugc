package repository

/**
 *
 *  User: System
 *  Date: 2025-09-16 20:29:20
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcTagSubscribe struct {
	Id        int64 `db:"id" json:"id"`                 //
	UserId    int64 `db:"user_id" json:"user_id"`       //订阅用户
	TagId     int64 `db:"tag_id" json:"tag_id"`         //话题ID
	CreatedAt int   `db:"created_at" json:"created_at"` //订阅时间
}

// UgcTagSubscribeRepository 数据交互接口
type UgcTagSubscribeRepository interface {
	Get(userId, tagId int64) (*UgcTagSubscribe, error)
	List(userId int64) (*[]UgcTags, error)
	Add(userId, tagId int64) error
	Del(id int64) error
}
