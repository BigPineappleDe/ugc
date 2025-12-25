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
 *  Date: 2025-08-21 22:39:28
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcCategoriesRepository struct {
	db        *sqlx.DB
	tableName string
}

func NewUgcCategoriesRepository() UgcCategoriesRepository {
	return &ugcCategoriesRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcCategories,
	}
}

// 在这里实现数据交互...

func (u ugcCategoriesRepository) GetList(isAdmin, isClient bool, categoryId int64, categoryName string) ([]UgcCategories, error) {
	query := fmt.Sprintf("select * from %s where 1", u.tableName)
	var args []interface{}
	if categoryId > 0 {
		query += " and category_id = ? "
		args = append(args, categoryId)
	}
	if categoryName != "" {
		query += " and category_name like ? "
		args = append(args, "%"+categoryName+"%")
	}
	if !isAdmin {
		query += " and is_display=1 "
	} else if isClient {
		query += " and is_display=1 "
	}
	query += " and  deleted = 0 order by sort asc "
	var list []UgcCategories
	err := u.db.Select(&list, query, args...)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return list, nil
}

func (u ugcCategoriesRepository) Add(params UgcCategories) (int64, error) {
	query := fmt.Sprintf("INSERT INTO %s (category_name, category_desc, is_display, sort,deleted,deleted_at,created_at,updated_at) VALUES (:category_name,:category_desc,:is_display,:sort,:deleted,:deleted_at,:created_at,:updated_at)", u.tableName)
	q, err := u.db.NamedExec(query, params)
	if err != nil {
		return 0, err
	}
	id, err := q.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (u ugcCategoriesRepository) Edit(params UgcCategories) error {
	query := fmt.Sprintf("UPDATE %s SET category_name=:category_name,category_desc=:category_desc,is_display=:is_display,sort=:sort,updated_at=:updated_at WHERE category_id=:category_id", u.tableName)
	_, err := u.db.NamedExec(query, params)
	return err
}

func (u ugcCategoriesRepository) GetMap() (map[int64]*UgcCategories, error) {
	query := fmt.Sprintf("SELECT * FROM %s", u.tableName)
	var list []UgcCategories
	err := u.db.Select(&list, query)
	if err != nil {
		return nil, err
	}
	m := map[int64]*UgcCategories{}
	for _, item := range list {
		m[item.CategoryId] = &item
	}
	return m, nil
}

func (u ugcCategoriesRepository) Del(categoryId int64) error {
	query := fmt.Sprintf("UPDATE %s SET deleted=1,deleted_at=? WHERE category_id=?", u.tableName)
	_, err := u.db.Exec(query, time.Now().Unix(), categoryId)
	return err
}
