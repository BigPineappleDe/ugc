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
 *  Date: 2025-09-22 17:42:44
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcRoomMembersRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func (u ugcRoomMembersRepository) GetReceiverRoom(userId int64) ([]*UgcRoomMembers, error) {
	var members []*UgcRoomMembers
	queryStr := fmt.Sprintf("select * from %s where room_id in (select room_id from %s where user_id = ?) and user_id != ?", u.tableName, u.tableName)
	if err := u.db.Select(&members, queryStr, userId, userId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return members, nil
}

func (u ugcRoomMembersRepository) GetReceiver(roomId, userId int64) (*UgcRoomMembers, error) {
	var member UgcRoomMembers
	if err := u.db.Get(&member, fmt.Sprintf("select * from %s where room_id=? and user_id != ?", u.tableName), roomId, userId); err != nil {
		return nil, err
	}
	return &member, nil
}

func (u ugcRoomMembersRepository) Add(roomId, sender, receiver int64) error {
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	queryStr := fmt.Sprintf("insert into %s (user_id,room_id,joined_at) values (?,?,?),(?,?,?)", tables.UgcRoomMembers)
	_, err := dbExecutor.Exec(queryStr, sender, roomId, time.Now().Unix(), receiver, roomId, time.Now().Unix())
	return err
}

func (u ugcRoomMembersRepository) GetRoom(sender, receiver int64) (*UgcRooms, error) {
	return nil, nil
}

func NewUgcRoomMembersRepository() UgcRoomMembersRepository {
	return &ugcRoomMembersRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcRoomMembers,
	}
}

func NewUgcRoomMembersRepositoryWithTx(tx *sqlx.Tx) UgcRoomMembersRepository {
	return &ugcRoomMembersRepository{
		tx:        tx,
		tableName: tables.UgcRoomMembers,
	}
}
