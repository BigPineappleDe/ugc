package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
	"ugc/api/internal/pkg/db"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-10-17 00:23:58
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcOperLoggerRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcOperLoggerRepository) List(page, pageSize int) ([]*UgcOperLogger, int, error) {
	query := fmt.Sprintf("SELECT * FROM %s order by action_time asc", u.tableName)
	var count int
	err := u.db.Get(&count, fmt.Sprintf("SELECT count(*) FROM (%s) as t", query))
	if err != nil {
		return nil, 0, err
	}
	var audit []*UgcOperLogger
	query += " limit ?,?"
	err = u.db.Select(&audit, query, (page-1)*pageSize, pageSize)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	return audit, count, err
}

func (u ugcOperLoggerRepository) Get(businessType string, businessId int64) ([]*UgcOperLogger, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE business_type = ? AND business_id = ? order by action_time asc", u.tableName)
	var audit []*UgcOperLogger
	err := u.db.Select(&audit, query, businessType, businessId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return audit, err
}

func (u ugcOperLoggerRepository) Add(operId, busId int64, busType string, action, desc *string) error {
	queryStr := fmt.Sprintf("insert into %s(operator_id,business_id,business_type,action_content,description,action_time) values(?,?,?,?,?,?)", u.tableName)
	_, err := u.db.Exec(queryStr, operId, busId, busType, action, desc, time.Now().Unix())
	return err
}

func NewUgcOperLoggerRepository() UgcOperLoggerRepository {
	return &ugcOperLoggerRepository{
		db:        db.GetDB("ugc"),
		tableName: "ugc_oper_logger",
	}
}
