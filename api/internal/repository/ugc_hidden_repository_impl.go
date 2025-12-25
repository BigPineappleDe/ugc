package repository

import (
	"database/sql"
	"errors"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-10-14 16:30:59
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcHiddenRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcHiddenRepository) Get(userId int64, businessType string, BusinessId int64) (*UgcHidden, error) {
	var result UgcHidden
	if err := u.db.Get(&result, "SELECT * FROM "+u.tableName+" WHERE user_id = ? AND business_type = ? AND business_id = ?", userId, businessType, BusinessId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil

}

func (u ugcHiddenRepository) Add(userId int64, businessType string, BusinessId int64) error {
	_, err := u.db.Exec("INSERT INTO "+u.tableName+" (user_id, business_type, business_id) VALUES (?, ?, ?)", userId, businessType, BusinessId)
	return err
}

func NewUgcHiddenRepository() UgcHiddenRepository {
	return &ugcHiddenRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcHidden,
	}
}
