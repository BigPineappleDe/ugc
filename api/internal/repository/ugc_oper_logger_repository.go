package repository

/**
 *
 *  User: System
 *  Date: 2025-10-17 00:23:58
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcOperLogger struct {
	Id            int64   `db:"id" json:"id"`                         //
	OperatorId    int64   `db:"operator_id" json:"operator_id"`       //操作人
	BusinessType  string  `db:"business_type" json:"business_type"`   //业务类型
	BusinessId    int64   `db:"business_id" json:"business_id"`       //业务ID
	ActionTime    int64   `db:"action_time" json:"action_time"`       //操作时间
	ActionContent *string `db:"action_content" json:"action_content"` //操作内容(可JSON的数据)
	Description   *string `db:"description" json:"description"`       //操作描述
}

// UgcOperLoggerRepository 数据交互接口
type UgcOperLoggerRepository interface {
	Add(operId, busId int64, busType string, action, desc *string) error
	Get(businessType string, businessId int64) ([]*UgcOperLogger, error)
	List(page, pageSize int) ([]*UgcOperLogger, int, error)
}
