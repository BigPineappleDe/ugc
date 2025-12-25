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
 *  Date: 2025-09-14 15:37:37
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcSubscribeUserRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcSubscribeUserRepository) GetSubscribedCount(subscribed int64) (int, error) {
	var count int
	query := fmt.Sprintf("SELECT COUNT(*) FROM %s WHERE subscribed = ?", tables.UgcSubscribeUser)
	err := u.db.Get(&count, query, subscribed)
	return count, err
}

func (u ugcSubscribeUserRepository) GetListMap(subscriber int64, subscribedList []int64) (map[int64]bool, error) {
	queryStr := fmt.Sprintf("SELECT * FROM %s WHERE 1 AND subscriber = ? and subscribed in (?)", u.tableName)
	query, args, err := sqlx.In(queryStr, subscriber, subscribedList)
	if err != nil {
		return nil, err
	}
	var list []UgcSubscribeUser
	if err := u.db.Select(&list, u.db.Rebind(query), args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	m := make(map[int64]bool)
	for _, v := range list {
		m[v.Subscribed] = true
	}
	return m, nil
}

func (u ugcSubscribeUserRepository) Get(subscriber, subscribed int64) (*UgcSubscribeUser, error) {
	var result UgcSubscribeUser
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1 AND subscriber = ? and subscribed = ?", u.tableName)
	err := u.db.Get(&result, query, subscriber, subscribed)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (u ugcSubscribeUserRepository) Add(subscriber, subscribed int64) error {
	query := fmt.Sprintf("INSERT INTO %s (subscriber,subscribed,created_at) VALUES (?, ?,?)", u.tableName)
	_, err := u.db.Exec(query, subscriber, subscribed, time.Now().Unix())
	return err
}

func (u ugcSubscribeUserRepository) Del(id int64) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", u.tableName)
	_, err := u.db.Exec(query, id)
	return err
}

func NewUgcSubscribeUserRepository() UgcSubscribeUserRepository {
	return &ugcSubscribeUserRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcSubscribeUser,
	}
}
