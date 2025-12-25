package repository

/**
 *
 *  User: System
 *  Date: 2025-10-14 16:30:59
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcHidden struct {
	Id           int64  `db:"id" json:"id"`                       //
	UserId       int64  `db:"user_id" json:"user_id"`             //用户ID
	BusinessType string `db:"business_type" json:"business_type"` //业务表
	BusinessId   int64  `db:"business_id" json:"business_id"`     //业务表ID
}

// UgcHiddenRepository 数据交互接口
type UgcHiddenRepository interface {
	Get(userId int64, businessType string, BusinessId int64) (*UgcHidden, error)
	Add(userId int64, businessType string, BusinessId int64) error
}
