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
 *  Date: 2025-09-14 12:25:01
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcFeedbackRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func (u ugcFeedbackRepository) Update(Id int64, status int) error {
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	query := fmt.Sprintf("UPDATE %s SET status = ? ,updated_at = ?  WHERE id = ?", u.tableName)
	_, err := dbExecutor.Exec(query, status, int(time.Now().Unix()), Id)
	return err
}

func (u ugcFeedbackRepository) GetList(page, pageSize int, status int) ([]Feedback, int, error) {
	query := fmt.Sprintf("select t1.*,t2.username from %s as t1 left join %s as t2 on t1.user_id =t2.user_id where t1.status = ?", u.tableName, tables.UgcUser)
	var args []interface{}
	args = append(args, status)
	var count int
	if err := u.db.Get(&count, fmt.Sprintf("SELECT count(*) FROM (%s) as t", query), args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	queryStr := fmt.Sprintf("%s order by created_at desc limit ?,?", query)
	args = append(args, (page-1)*pageSize, pageSize)
	var feedbacks []Feedback
	if err := u.db.Select(&feedbacks, queryStr, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	return feedbacks, count, nil
}

func (u ugcFeedbackRepository) Add(userId int64, content string) (int64, error) {
	data := UgcFeedback{
		Content:   content,
		UserId:    userId,
		CreatedAt: int(time.Now().Unix()),
		UpdatedAt: int(time.Now().Unix()),
		Status:    0,
	}
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	q, err := dbExecutor.Exec(
		fmt.Sprintf("INSERT INTO %s(content,user_id,created_at,updated_at,status) VALUES(?,?,?,?,?)", u.tableName),
		data.Content, data.UserId, data.CreatedAt, data.UpdatedAt, data.Status)
	if err != nil {
		return 0, err
	}
	id, err := q.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func NewUgcFeedbackRepository() UgcFeedbackRepository {
	return &ugcFeedbackRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcFeedback,
	}
}

func NewUgcFeedbackRepositoryTx(tx *sqlx.Tx) UgcFeedbackRepository {
	return &ugcFeedbackRepository{
		tx:        tx,
		tableName: tables.UgcFeedback,
	}
}
