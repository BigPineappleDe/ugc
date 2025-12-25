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
 *  Date: 2025-08-21 22:39:19
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcQuestionCategoriesRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func NewUgcQuestionCategoriesRepository() UgcQuestionCategoriesRepository {
	return &ugcQuestionCategoriesRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcQuestionCategories,
	}
}

func NewUgcQuestionCategoriesRepositoryWithTx(tx *sqlx.Tx) UgcQuestionCategoriesRepository {
	return &ugcQuestionCategoriesRepository{
		tx:        tx,
		tableName: tables.UgcQuestionCategories,
	}
}

func (u ugcQuestionCategoriesRepository) Add(questionId, categoryId int64) error {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	// 构建插入语句
	query := fmt.Sprintf("INSERT INTO %s (question_id,category_id) VALUES (?, ?)", u.tableName)
	_, err := dbExecutor.Exec(query, questionId, categoryId)
	return err
}

func (u ugcQuestionCategoriesRepository) Del(questionId int64) error {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	// 构建插入语句
	query := fmt.Sprintf("DELETE FROM %s WHERE question_id = ?", u.tableName)
	_, err := dbExecutor.Exec(query, questionId)
	return err
}

func (u ugcQuestionCategoriesRepository) Get(categoryId int64) ([]int64, error) {
	var list []*UgcQuestionCategories
	query := fmt.Sprintf("SELECT * FROM %s WHERE category_id = ?", u.tableName)
	err := u.db.Select(&list, query, categoryId)
	if err != nil {
		return nil, err
	}
	var result []int64
	for _, item := range list {
		result = append(result, item.QuestionId)
	}
	return result, nil
}

func (u ugcQuestionCategoriesRepository) GetByIdMap(questionIdList []int64) (map[int64]int64, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE question_id IN (?)", u.tableName)
	query, args, err := sqlx.In(query, questionIdList)
	if err != nil {
		return nil, err
	}
	var list []UgcQuestionCategories
	if err := u.db.Select(&list, query, args...); err != nil {
		return nil, err
	}
	result := make(map[int64]int64)
	for _, item := range list {
		result[item.QuestionId] = item.CategoryId
	}
	return result, nil
}
