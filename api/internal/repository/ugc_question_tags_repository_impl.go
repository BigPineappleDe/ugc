package repository

import (
	"fmt"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:18:37
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcQuestionTagsRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func NewUgcQuestionTagsRepository() UgcQuestionTagsRepository {
	return &ugcQuestionTagsRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcQuestionTags,
	}
}

func NewUgcQuestionTagsRepositoryWithTx(tx *sqlx.Tx) UgcQuestionTagsRepository {
	return &ugcQuestionTagsRepository{
		tx:        tx,
		tableName: tables.UgcQuestionTags,
	}
}

func (u ugcQuestionTagsRepository) Add(questionId, tagId int64) error {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	// 构建插入语句
	query := fmt.Sprintf("INSERT INTO %s (question_id,tag_id) VALUES (?, ?)", u.tableName)
	_, err := dbExecutor.Exec(query, questionId, tagId)
	return err
}

func (u ugcQuestionTagsRepository) Get(questionId int64) ([]UgcQuestionTags, error) {
	query := fmt.Sprintf("select * from %s where question_id = ?  order by id asc", u.tableName)
	var list []UgcQuestionTags
	err := u.db.Select(&list, query, questionId)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (u ugcQuestionTagsRepository) Del(questionId int64) error {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	query := fmt.Sprintf("DELETE FROM %s WHERE question_id = ?", u.tableName)
	_, err := dbExecutor.Exec(query, questionId)
	return err
}
