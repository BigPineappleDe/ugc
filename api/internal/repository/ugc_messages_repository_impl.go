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
 *  Date: 2025-09-09 22:24:52
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcMessagesRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcMessagesRepository) UpdateStatus(roomId, receiver int64) error {
	queryStr := fmt.Sprintf("update %s set status = ? where room_id = ? and sender_id != ?", u.tableName)
	_, err := u.db.Exec(queryStr, 1, roomId, receiver)
	return err
}

func (u ugcMessagesRepository) GetLastContent(roomId int64) (string, error) {
	queryStr := fmt.Sprintf("select content from %s where room_id = ? order by created_at desc limit 1", u.tableName)
	var content string
	if err := u.db.Get(&content, queryStr, roomId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", nil
		}
		return "", err
	}
	return content, nil
}

func (u ugcMessagesRepository) GetUnreadCount(roomId, userId int64) (int64, error) {
	queryStr := fmt.Sprintf("select count(*) as count from %s where room_id = ? and status = ? and sender_id != ? limit 1", u.tableName)
	var count int64
	return count, u.db.Get(&count, queryStr, roomId, 0, userId)
}

func (u ugcMessagesRepository) Add(roomId, senderId int64, content string) error {
	queryStr := fmt.Sprintf("insert into %s (room_id,sender_id,content,status,created_at,updated_at) values (?,?,?,?,?,?)", u.tableName)
	_, err := u.db.Exec(queryStr, roomId, senderId, content, 0, time.Now().Unix(), time.Now().Unix())
	return err
}

func (u ugcMessagesRepository) GetList(roomId int64, page, pageSize int) ([]*UgcMessages, error) {
	var list []*UgcMessages
	queryStr := fmt.Sprintf("select * from %s where room_id = ? order by created_at desc limit ?,?", u.tableName)
	if err := u.db.Select(&list, queryStr, roomId, (page-1)*pageSize, pageSize); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	// 因为created_at出来是倒序，需要转顺序
	for i, j := 0, len(list)-1; i < j; i, j = i+1, j-1 {
		list[i], list[j] = list[j], list[i]
	}
	return list, nil
}

func NewUgcMessagesRepository() UgcMessagesRepository {
	return &ugcMessagesRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcMessages,
	}
}
