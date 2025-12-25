package repository

import "database/sql"

/**
 *
 *  User: System
 *  Date: 2025-08-17 00:23:25
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcSysCfg struct {
	CfgId      int           `db:"cfg_id" json:"cfg_id"`           //配置ID
	CfgKey     string        `db:"cfg_key" json:"cfg_key"`         //配置标记
	CfgValue   string        `db:"cfg_value" json:"cfg_value"`     //配置值
	CfgComment string        `db:"cfg_comment" json:"cfg_comment"` //配置说明
	CreatedAt  sql.NullTime  `db:"created_at" json:"created_at"`   //创建时间
	UpdatedAt  sql.NullTime  `db:"updated_at" json:"updated_at"`   //更新时间
	CreatedBy  sql.NullInt32 `db:"created_by" json:"created_by"`   //创建人
	UpdatedBy  sql.NullInt32 `db:"updated_by" json:"updated_by"`   //更新人
}

// UgcSysCfgRepository 数据交互接口
type UgcSysCfgRepository interface {
	GetDashboard() (interface{}, error)
	GetUserRemind(userId int64) (interface{}, error)
}
