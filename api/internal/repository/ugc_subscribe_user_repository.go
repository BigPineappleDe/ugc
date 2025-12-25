package repository

/**
 *
 *  User: System
 *  Date: 2025-09-14 15:37:37
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcSubscribeUser struct {
	Id         int64 `db:"id" json:"id"`                 //
	Subscriber int64 `db:"subscriber" json:"subscriber"` //订阅人
	Subscribed int64 `db:"subscribed" json:"subscribed"` //被订阅人
	CreatedAt  int64 `db:"created_at" json:"created_at"` //订阅时间
}

// UgcSubscribeUserRepository 数据交互接口
type UgcSubscribeUserRepository interface {
	Get(subscriber, subscribed int64) (*UgcSubscribeUser, error)
	Add(subscriber, subscribed int64) error
	Del(id int64) error
	GetListMap(subscriber int64, subscribeds []int64) (map[int64]bool, error)
	GetSubscribedCount(subscribed int64) (int, error)
}
