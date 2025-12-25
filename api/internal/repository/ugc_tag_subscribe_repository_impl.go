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
 *  Date: 2025-09-16 20:29:20
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcTagSubscribeRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcTagSubscribeRepository) List(userId int64) (*[]UgcTags, error) {
	queryStr := fmt.Sprintf("select t1.* from %s as t1 left join %s as t2 on t1.tag_id = t2.tag_id where t2.tag_id is not null and t2.user_id = ?", tables.UgcTags, u.tableName)
	var list []UgcTags
	if err := u.db.Select(&list, queryStr, userId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &list, nil
}

func (u ugcTagSubscribeRepository) Add(userId, tagId int64) error {
	query := fmt.Sprintf("INSERT INTO %s (user_id,tag_id,created_at) VALUES (?, ?, ?)", u.tableName)
	_, err := u.db.Exec(query, userId, tagId, time.Now().Unix())
	return err
}

func (u ugcTagSubscribeRepository) Del(id int64) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", u.tableName)
	_, err := u.db.Exec(query, id)
	return err
}

func (u ugcTagSubscribeRepository) Get(userId, tagId int64) (*UgcTagSubscribe, error) {
	var result UgcTagSubscribe
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1 and user_id = ? AND tag_id = ?", u.tableName)
	if err := u.db.Get(&result, query, userId, tagId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func NewUgcTagSubscribeRepository() UgcTagSubscribeRepository {
	return &ugcTagSubscribeRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcTagSubscribe,
	}
}
