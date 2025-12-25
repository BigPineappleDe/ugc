package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-09-17 22:05:18
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcNoticesRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcNoticesRepository) AllRead(userId int64) error {
	queryStr := fmt.Sprintf(" UPDATE %s SET is_read = 1,updated_at=? WHERE recipient_id = ? ", u.tableName)
	_, err := u.db.Exec(queryStr, time.Now().Unix(), userId)
	return err
}

func (u ugcNoticesRepository) Del(userId int64) error {
	queryStr := fmt.Sprintf(" DELETE FROM %s WHERE recipient_id = ? ", u.tableName)
	_, err := u.db.Exec(queryStr, userId)
	return err
}

func (u ugcNoticesRepository) Add(params *UgcNotices) error {
	queryStr := fmt.Sprintf(" INSERT INTO %s (recipient_id, source_id, source_type, `type`, is_read, content, created_at, updated_at) VALUES (:recipient_id, :source_id, :source_type, :type, :is_read, :content, :created_at, :updated_at)", u.tableName)
	_, err := u.db.NamedExec(queryStr, params)
	return err
}

func (u ugcNoticesRepository) GetList(wheres map[string]interface{}, orderByStr string, page, pageSize int) ([]UgcNotices, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1 ", u.tableName)
	var vars []interface{}
	for k, v := range wheres {
		query += fmt.Sprintf(" AND %s ", k)
		vars = append(vars, v)
	}
	if orderByStr != "" {
		query += fmt.Sprintf(" ORDER BY %s ", orderByStr)
	}
	query += fmt.Sprintf(" LIMIT %d, %d ", (page-1)*pageSize, pageSize)

	var list []UgcNotices
	if err := u.db.Select(&list, query, vars...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return list, nil
}

func (u ugcNoticesRepository) GetCount(wheres map[string]interface{}) (int, error) {
	query := fmt.Sprintf("SELECT count(0) as num FROM %s WHERE 1 ", u.tableName)
	var vars []interface{}
	for k, v := range wheres {
		query += fmt.Sprintf(" AND %s ", k)
		vars = append(vars, v)
	}
	var count int
	if err := u.db.Get(&count, query, vars...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	return count, nil
}

func NewUgcNoticesRepository() UgcNoticesRepository {
	return &ugcNoticesRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcNotices,
	}
}
