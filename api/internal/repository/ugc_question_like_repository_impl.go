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
 *  Date: 2025-09-11 14:04:09
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcQuestionLikeRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcQuestionLikeRepository) GetLikeCount(questionIdList []int64) (map[int64]int, error) {
	query, args, err := sqlx.In(
		fmt.Sprintf("select question_id,count(1) as like_count from `%s` where question_id in (?) group by question_id", u.tableName),
		questionIdList,
	)
	if err != nil {
		return nil, err
	}
	query = u.db.Rebind(query)
	var list []struct {
		QuestionId int64 `db:"question_id"`
		LikeCount  int   `db:"like_count"`
	}
	if err := u.db.Select(&list, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	m := make(map[int64]int)
	for _, item := range list {
		m[item.QuestionId] = item.LikeCount
	}
	return m, nil
}

func (u ugcQuestionLikeRepository) UserGetLikeMap(userId int64, questionIdList []int64) (map[int64]*UgcQuestionLike, error) {
	query, args, err := sqlx.In(
		fmt.Sprintf("select * from `%s` where user_id = ? and question_id in (?)", u.tableName),
		userId, questionIdList,
	)
	if err != nil {
		return nil, err
	}
	query = u.db.Rebind(query)
	var list []UgcQuestionLike
	if err := u.db.Select(&list, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	m := make(map[int64]*UgcQuestionLike)
	for _, item := range list {
		m[item.QuestionId] = &item
	}
	return m, nil
}

func (u ugcQuestionLikeRepository) Get(userId, questionId int64) (*UgcQuestionLike, error) {
	var result UgcQuestionLike
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1 and user_id = ? AND question_id = ?", u.tableName)
	err := u.db.Get(&result, query, userId, questionId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
	}
	return &result, err
}

func (u ugcQuestionLikeRepository) Add(userId, questionId int64) error {
	query := fmt.Sprintf("INSERT INTO %s (question_id,user_id,created_at) VALUES (?, ?, ?)", u.tableName)
	_, err := u.db.Exec(query, questionId, userId, time.Now().Unix())
	return err
}

func (u ugcQuestionLikeRepository) Del(id int64) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", u.tableName)
	_, err := u.db.Exec(query, id)
	return err
}

func NewUgcQuestionLikeRepository() UgcQuestionLikeRepository {
	return &ugcQuestionLikeRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcQuestionLike,
	}
}
