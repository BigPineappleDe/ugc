package repository

import (
	"fmt"
	"time"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-10-14 11:05:17
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcAuditRecordRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func (u ugcAuditRecordRepository) Add(params *UgcAuditRecord) error {
	query := fmt.Sprintf("INSERT INTO %s (audit_id,auditor_id,action,comment,action_at) VALUES (?,?,?,?,?)", u.tableName)
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	_, err := dbExecutor.Exec(query, params.AuditId, params.AuditorId, params.Action, params.Comment, time.Now().Unix())
	return err
}

func NewUgcAuditRecordRepository() UgcAuditRecordRepository {
	return &ugcAuditRecordRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcAuditRecord,
	}
}

func NewUgcAuditRecordRepositoryTx(tx *sqlx.Tx) UgcAuditRecordRepository {
	return &ugcAuditRecordRepository{
		tx:        tx,
		tableName: tables.UgcAuditRecord,
	}
}
