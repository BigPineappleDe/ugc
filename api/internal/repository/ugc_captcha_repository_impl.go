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
 *  Date: 2025-10-09 21:51:54
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcCaptchaRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcCaptchaRepository) Add(email, code string) error {
	queryStr := fmt.Sprintf("insert into %s (email, code, created_at) values (?, ?, ?)", u.tableName)
	_, err := u.db.Exec(queryStr, email, code, time.Now().Unix())
	return err
}

func (u ugcCaptchaRepository) Get(email, code string) (*UgcCaptcha, error) {
	var data UgcCaptcha
	queryStr := fmt.Sprintf("select * from %s where email = ? and code = ? limit 1", u.tableName)
	if err := u.db.Get(&data, queryStr, email, code); err != nil {
		return nil, err
	}
	return &data, nil
}

func NewUgcCaptchaRepository() UgcCaptchaRepository {
	return &ugcCaptchaRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcCaptcha,
	}
}
