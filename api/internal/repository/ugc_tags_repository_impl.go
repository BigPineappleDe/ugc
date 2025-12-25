package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-09-04 23:19:15
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcTagsRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func NewUgcTagsRepository() UgcTagsRepository {
	return &ugcTagsRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcTags,
	}
}

func NewUgcTagsRepositoryWithTx(tx *sqlx.Tx) UgcTagsRepository {
	return &ugcTagsRepository{
		tx:        tx,
		tableName: tables.UgcTags,
	}
}

func (u ugcTagsRepository) Add(tagName string, createdBy int64) (int64, error) {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	// 先找到标签名，有就不用增加了
	row := dbExecutor.QueryRowx(fmt.Sprintf("SELECT * FROM %s WHERE tag_name = ?", u.tableName), tagName)
	var tag UgcTags
	err := row.StructScan(&tag)
	if err == nil && tag.TagId > 0 {
		return tag.TagId, nil
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	// 构建插入语句
	query := fmt.Sprintf("INSERT INTO %s (tag_name, created_by, created_at) VALUES (?, ?, ?)", u.tableName)
	result, err := dbExecutor.Exec(query, tagName, createdBy, time.Now().Unix())
	if err != nil {
		return 0, err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (u ugcTagsRepository) GetByIdList(tagIdList []int64) ([]UgcTags, error) {
	placeholders := make([]string, len(tagIdList))
	args := make([]interface{}, len(tagIdList))
	for i, id := range tagIdList {
		placeholders[i] = "?"
		args[i] = id
	}
	// 构建查询语句
	query := fmt.Sprintf("SELECT tag_id, tag_name, created_by, created_at FROM %s WHERE tag_id IN (%s)",
		u.tableName,
		strings.Join(placeholders, ","))
	// 执行查询
	var tags []UgcTags
	err := u.db.Select(&tags, query, args...)
	if err != nil {
		return nil, err
	}
	return tags, nil
}

func (u ugcTagsRepository) GetMainContributors(tagId int64) ([]TagUserTotal, error) {
	queryStr := fmt.Sprintf("select t1.author_id,count(t1.question_id) as total from %s as t1 left join %s as t2 on t1.question_id = t2.question_id where t2.question_id is not null and t2.tag_id = %d and t1.status = 1 and t1.deleted=0 group by t1.author_id", tables.UgcQuestions, tables.UgcQuestionTags, tagId)
	queryStr = fmt.Sprintf("select t1.user_id,t1.username,t1.avatar_url,t2.total from %s as t1 left join (%s) as t2 on t1.user_id = t2.author_id where t2.author_id is not null and t1.status = 1 order by t2.total desc limit 10", tables.UgcUser, queryStr)
	var list []TagUserTotal
	if err := u.db.Select(&list, queryStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return list, nil
}

func (u ugcTagsRepository) GetSameList(tagId int64) ([]UgcTags, error) {
	queryStr := fmt.Sprintf("select t1.tag_id from %s as t1 left join %s as t2 on t1.question_id = t2.question_id where t2.question_id is not null and t2.tag_id = %d group by tag_id", tables.UgcQuestionTags, tables.UgcQuestionTags, tagId)
	queryStr = fmt.Sprintf("select t1.* from %s as t1 left join (%s) as t2 on t1.tag_id = t2.tag_id where t2.tag_id is not null and t2.tag_id != %d limit 5", u.tableName, queryStr, tagId)
	var list []UgcTags
	if err := u.db.Select(&list, queryStr); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return list, nil
}

func (u ugcTagsRepository) Get(tagId int64) (*UgcTags, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1 and tag_id = ?", u.tableName)
	var result UgcTags
	if err := u.db.Get(&result, query, tagId); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}

func (u ugcTagsRepository) GetQuestionCount(tagId int64) (*TagQuestionCount, error) {
	str := "select sum(t1.view_count) as view_count from %s as t1 left join %s as t2 on t1.question_id = t2.question_id where t2.question_id is not null and t2.tag_id = ? "
	query := fmt.Sprintf(str, tables.UgcQuestions, tables.UgcQuestionTags)
	var viewCount int
	if err := u.db.Get(&viewCount, query, tagId); err != nil {
		return nil, err
	}
	query = fmt.Sprintf("select count(t1.answer_id) as comment_count from %s as t1 left join %s as t2 on t1.question_id = t2.question_id where t2.question_id is not null and t2.tag_id = ?", tables.UgcAnswers, tables.UgcQuestionTags)
	var commentCount int
	if err := u.db.Get(&commentCount, query, tagId); err != nil {
		return nil, err
	}
	tag, err := u.Get(tagId)
	if err != nil {
		return nil, err
	}
	return &TagQuestionCount{
		TagId:        tagId,
		TagName:      tag.TagName,
		ViewCount:    viewCount,
		CommentCount: commentCount,
	}, nil
}

func (u ugcTagsRepository) GetList(page, pageSize int) ([]UgcTags, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1 limit ?,?", u.tableName)
	var list []UgcTags
	if err := u.db.Select(&list, query, (page-1)*pageSize, pageSize); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return list, nil
}

func (u ugcTagsRepository) SearchTagInfo(tagId int64, tagName string) (*UgcTags, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE 1", u.tableName)
	var args []interface{}
	if tagId > 0 {
		query += " and tag_id = ?"
		args = append(args, tagId)
	}
	if tagName != "" {
		query += " and tag_name = ?"
		args = append(args, tagName)
	}
	var result UgcTags
	if err := u.db.Get(&result, query, args...); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &result, nil
}
