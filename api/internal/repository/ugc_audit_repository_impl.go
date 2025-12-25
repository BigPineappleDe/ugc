package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-10-14 11:05:09
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcAuditRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func (u ugcAuditRepository) GetBusiness(businessId int64, businessType string) ([]*UgcAudit, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE business_id = ? AND business_type = ? order by submit_at desc", u.tableName)
	var audit []*UgcAudit
	err := u.db.Select(&audit, query, businessId, businessType)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return audit, nil
}

func (u ugcAuditRepository) GetById(auditId int64) (*UgcAudit, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE audit_id = ?", u.tableName)
	var audit UgcAudit
	return &audit, db.GetDB("ugc").Get(&audit, query, auditId)
}

func (u ugcAuditRepository) Update(auditId int64, status int, finish_at int64) error {
	query := fmt.Sprintf("UPDATE %s SET status = ?, finish_at = ? WHERE audit_id = ?", u.tableName)
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	_, err := dbExecutor.Exec(query, status, finish_at, auditId)
	return err
}

func (u ugcAuditRepository) Get(params *dto.AuditGetListRequest) (*[]UgcAudit, int, error) {
	initQueryStr := fmt.Sprintf("SELECT * FROM %s WHERE 1 ", u.tableName)
	var args []interface{}
	if params.Status != 0 {
		initQueryStr += " AND status != ? "
		args = append(args, 0)
	} else {
		initQueryStr += " AND status = ? "
		args = append(args, params.Status)
	}
	if params.BusinessType != "" {
		initQueryStr += " AND business_type like ? "
		args = append(args, fmt.Sprintf("%%%s%%", params.BusinessType))
	}

	orderByStr := "submit_at ASC"
	if params.OrderBy.SubmitAt == 1 {
		orderByStr = "submit_at DESC"
	}

	var count int
	if err := u.db.Get(&count, fmt.Sprintf("select count(*) as total from (%s) as t", initQueryStr), args...); err != nil {
		return nil, 0, err
	}

	query := fmt.Sprintf("%s ORDER BY %s LIMIT ?,?", initQueryStr, orderByStr)
	args = append(args, (params.Page-1)*params.PageSize, params.PageSize)
	var list []UgcAudit
	err := u.db.Select(&list, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	return &list, count, nil
}

func (u ugcAuditRepository) Add(audit *UgcAudit) error {
	query := fmt.Sprintf("INSERT INTO %s (order_number,extra_data,business_type,business_id,submitter_id,status,submit_at,finish_at) VALUES (?,?,?,?,?,?,?,?)", u.tableName)
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	_, err := dbExecutor.Exec(query,
		audit.OrderNumber, audit.ExtraData, audit.BusinessType,
		audit.BusinessId, audit.SubmitterId, audit.Status,
		audit.SubmitAt, audit.FinishAt)
	return err
}

func NewUgcAuditRepository() UgcAuditRepository {
	return &ugcAuditRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcAudit,
	}
}

func NewUgcAuditRepositoryTx(tx *sqlx.Tx) UgcAuditRepository {
	return &ugcAuditRepository{
		tx:        tx,
		tableName: tables.UgcAudit,
	}
}
