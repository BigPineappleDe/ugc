package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-10-09 18:24:46
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcUserPlatRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func (u ugcUserPlatRepository) Add(params UgcUserPlat) error {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	queryStr := fmt.Sprintf("insert into %s (plat_user_id, plat_type,user_id, created_at) values (?, ?,?, ?)", u.tableName)
	_, err := dbExecutor.Exec(queryStr, params.PlatUserId, params.PlatType, params.UserId, params.CreatedAt)
	return err
}

func (u ugcUserPlatRepository) Get(PlatUserId string, PlatType string) (*UgcUserPlat, error) {
	var ugp UgcUserPlat
	if err := u.db.Get(&ugp, "select * from "+u.tableName+" where plat_user_id = ? and plat_type = ?", PlatUserId, PlatType); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &ugp, nil
}

func NewUgcUserPlatRepository() UgcUserPlatRepository {
	return &ugcUserPlatRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcUserPlat,
	}
}

func NewUgcUserPlatRepositoryTx(tx *sqlx.Tx) UgcUserPlatRepository {
	return &ugcUserPlatRepository{
		tx:        tx,
		tableName: tables.UgcUserPlat,
	}
}
