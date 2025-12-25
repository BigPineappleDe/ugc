package repository

import "ugc/api/internal/dto"

/**
 *
 *  User: System
 *  Date: 2025-10-14 11:05:09
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcAudit struct {
	AuditId      int64   `db:"audit_id" json:"audit_id"`           //
	OrderNumber  string  `db:"order_number" json:"order_number"`   //订单号
	ExtraData    *string `db:"extra_data" json:"extra_data"`       //额外内容
	BusinessType string  `db:"business_type" json:"business_type"` //业务类型
	BusinessId   int64   `db:"business_id" json:"business_id"`     //业务表的记录ID
	SubmitterId  int64   `db:"submitter_id" json:"submitter_id"`   //提交人
	Status       int     `db:"status" json:"status"`               //审核状态：0-进行中；1-通过；2-驳回
	SubmitAt     int64   `db:"submit_at" json:"submit_at"`         //提交时间
	FinishAt     *int64  `db:"finish_at" json:"finish_at"`         //审核时间
}

// UgcAuditRepository 数据交互接口
type UgcAuditRepository interface {
	Add(audit *UgcAudit) error
	Get(params *dto.AuditGetListRequest) (*[]UgcAudit, int, error)
	Update(auditId int64, status int, finish_at int64) error
	GetById(auditId int64) (*UgcAudit, error)
	GetBusiness(businessId int64, businessType string) ([]*UgcAudit, error)
}
