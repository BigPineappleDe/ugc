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
 *  Date: 2025-09-12 22:57:54
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcQuestionCollectionRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcQuestionCollectionRepository) Get(userId, questionId int64) (*UgcQuestionCollection, error) {
	var result UgcQuestionCollection
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1 and user_id = ? AND question_id = ?", u.tableName)
	err := u.db.Get(&result, query, userId, questionId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
	}
	return &result, err
}

func (u ugcQuestionCollectionRepository) Add(userId, questionId int64) error {
	query := fmt.Sprintf("INSERT INTO %s (question_id,user_id,created_at) VALUES (?, ?, ?)", u.tableName)
	_, err := u.db.Exec(query, questionId, userId, time.Now().Unix())
	return err
}

func (u ugcQuestionCollectionRepository) Del(id int64) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", u.tableName)
	_, err := u.db.Exec(query, id)
	return err
}

func (u ugcQuestionCollectionRepository) UserGetCollectionMap(userId int64, questionIdList []int64) (map[int64]*UgcQuestionCollection, error) {
	query, args, err := sqlx.In(
		fmt.Sprintf("select * from `%s` where user_id = ? and question_id in (?)", u.tableName),
		userId, questionIdList,
	)
	if err != nil {
		return nil, err
	}
	query = u.db.Rebind(query)
	var list []UgcQuestionCollection
	if err := u.db.Select(&list, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	m := make(map[int64]*UgcQuestionCollection)
	for _, item := range list {
		m[item.QuestionId] = &item
	}
	return m, nil

}

func NewUgcQuestionCollectionRepository() UgcQuestionCollectionRepository {
	return &ugcQuestionCollectionRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcQuestionCollection,
	}
}
