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
 *  Date: 2025-09-22 17:42:35
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcRoomsRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func (u ugcRoomsRepository) GetRoomList(userId int64) ([]*UgcRooms, error) {
	query := fmt.Sprintf(`select t1.* from %s as t1 left join %s as t2 on t1.room_id=t2.room_id where t2.room_id is not null and t2.user_id = ? order by t1.last_chat_at desc`, u.tableName, tables.UgcRoomMembers)
	var rooms []*UgcRooms
	err := u.db.Select(&rooms, query, userId)
	if err != nil {
		return nil, err
	}
	return rooms, nil
}

func (u ugcRoomsRepository) ReloadLastChatAt(roomId int64) error {
	queryStr := fmt.Sprintf("update %s set last_chat_at = ? where room_id = ?", tables.UgcRooms)
	_, err := u.db.Exec(queryStr, time.Now().Unix(), roomId)
	return err
}

func (u ugcRoomsRepository) Add(sender, receiver int64) (int64, error) {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	queryStr := fmt.Sprintf("INSERT INTO %s (name, owner_id, created_at, last_chat_at) VALUES (?, ?, ?, ?)", u.tableName)
	result, err := dbExecutor.Exec(queryStr, fmt.Sprintf("%d_%d", sender, receiver), sender, time.Now().Unix(), time.Now().Unix())
	if err != nil {
		return 0, err
	}
	lasterId, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return lasterId, nil
}

func (u ugcRoomsRepository) GetRoom(sender, receiver int64) (*UgcRooms, error) {
	queryStr := fmt.Sprintf(
		`select t.* from %s as t left join (select t1.room_id from %s as t1 left join %s as t2 on t1.room_id = t2.room_id where t1.user_id =? and t2.user_id=?) as t2 on t.room_id = t2.room_id where t2.room_id is not null`,
		u.tableName, tables.UgcRoomMembers, tables.UgcRoomMembers)
	var room UgcRooms
	if err := u.db.Get(&room, queryStr, sender, receiver); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &room, nil
}

func NewUgcRoomsRepository() UgcRoomsRepository {
	return &ugcRoomsRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcRooms,
	}
}

func NewUgcRoomsRepositoryWithTx(tx *sqlx.Tx) UgcRoomsRepository {
	return &ugcRoomsRepository{
		tx:        tx,
		tableName: tables.UgcRooms,
	}
}
