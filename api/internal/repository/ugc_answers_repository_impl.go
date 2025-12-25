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
 *  Date: 2025-08-21 22:19:47
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcAnswersRepository struct {
	db        *sqlx.DB
	tableName string
}

func NewUgcAnswersRepository() UgcAnswersRepository {
	return &ugcAnswersRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcAnswers,
	}
}

func (u ugcAnswersRepository) GetChildList(questionId, parentAnswerId, authorId int64, status int, orderStr string) ([]UgcAnswers, error) {
	whereStr := " where 1 and question_id = ? and parent_answer_id = ? "
	vars := []interface{}{questionId, parentAnswerId}
	if authorId > 0 {
		whereStr += " and author_id = ? "
		vars = append(vars, authorId)
	}
	if status <= 1 {
		whereStr += " and status != ? "
		vars = append(vars, 2)
	} else {
		whereStr += " and status = ? "
		vars = append(vars, status)
	}
	whereStr += " and deleted = 0 "
	if orderStr != "" {
		whereStr += " order by " + orderStr
	}
	query := fmt.Sprintf("select * from %s %s", u.tableName, whereStr)
	var list []UgcAnswers
	err := u.db.Select(&list, query, vars...)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (u ugcAnswersRepository) Add(AnswerId, questionId, authorId, replyBy int64, content string) error {
	txManager := db.NewTransactionManager("ugc")
	return txManager.WithinTransaction(func(tx *sqlx.Tx) error {
		query := fmt.Sprintf("INSERT INTO %s (parent_answer_id,question_id,author_id,reply_by,content,created_at,updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)", u.tableName)
		_, err := u.db.Exec(query, AnswerId, questionId, authorId, replyBy, content, time.Now().Unix(), time.Now().Unix())
		if err != nil {
			return err
		}
		if AnswerId > 0 {
			query = fmt.Sprintf("update %s set child_count = child_count + 1 where answer_id = ?", u.tableName)
			_, err = u.db.Exec(query, AnswerId)
		}
		if err != nil {
			return err
		}
		return nil
	})
}

func (u ugcAnswersRepository) GetCount(questionIdList []int64) (map[int64]int, error) {
	query, args, err := sqlx.In(
		fmt.Sprintf("select question_id,count(1) as like_count from `%s` where question_id in (?) and status != ? and deleted = ? group by question_id", u.tableName),
		questionIdList,
		2, 0,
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

func (u ugcAnswersRepository) Get(answerId int64) (*UgcAnswers, error) {
	query := fmt.Sprintf("select * from %s where answer_id = ?", u.tableName)
	var item UgcAnswers
	if err := u.db.Get(&item, query, answerId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}
