package repository

/**
 *
 *  User: System
 *  Date: 2025-10-14 11:05:17
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcAuditRecord struct {
	Id        int64  `db:"id" json:"id"`                 //
	AuditId   int64  `db:"audit_id" json:"audit_id"`     //
	AuditorId int64  `db:"auditor_id" json:"auditor_id"` //审核人ID
	Action    int    `db:"action" json:"action"`         //执行操作：1-通过；2-未通过
	Comment   string `db:"comment" json:"comment"`       //意见、批注
	ActionAt  int    `db:"action_at" json:"action_at"`   //审核时间
}

// UgcAuditRecordRepository 数据交互接口
type UgcAuditRecordRepository interface {
	Add(params *UgcAuditRecord) error
}
