package repository

/**
 *
 *  User: System
 *  Date: 2025-10-09 18:24:46
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcUserPlat struct {
	PlatId     int64  `db:"plat_id" json:"plat_id"`           //
	UserId     int64  `db:"user_id" json:"user_id"`           //
	PlatType   string `db:"plat_type" json:"plat_type"`       //平台类型：google、apple
	PlatUserId string `db:"plat_user_id" json:"plat_user_id"` //平台的唯一标记ID
	CreatedAt  int    `db:"created_at" json:"created_at"`     //绑定时间
}

// UgcUserPlatRepository 数据交互接口
type UgcUserPlatRepository interface {
	Get(PlatUserId string, PlatType string) (*UgcUserPlat, error)
	Add(params UgcUserPlat) error
}
