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
 *  Date: 2025-08-21 22:19:57
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcAnswerVotesRepository struct {
	db        *sqlx.DB
	tableName string
}

func (u ugcAnswerVotesRepository) AnswerIdByCount(answerIdList []int64) (map[int64]int, error) {
	query, args, err := sqlx.In(
		fmt.Sprintf("select answer_id,count(0) as total from `%s` where answer_id in (?) group by answer_id", u.tableName),
		answerIdList,
	)
	if err != nil {
		return nil, err
	}
	query = u.db.Rebind(query)
	var list []struct {
		AnswerId int64 `db:"answer_id" json:"answer_id"`
		Total    int   `db:"total" json:"total"`
	}
	if err := u.db.Select(&list, query, args...); err != nil {
		return nil, err
	}
	m := make(map[int64]int)
	for _, v := range list {
		m[v.AnswerId] = v.Total
	}
	return m, nil
}

func (u ugcAnswerVotesRepository) Del(id int64) error {
	query := fmt.Sprintf("DELETE FROM %s WHERE id = ?", u.tableName)
	_, err := u.db.Exec(query, id)
	return err
}

func (u ugcAnswerVotesRepository) Add(userId, answerId int64, VoteType int) error {

	query := fmt.Sprintf("INSERT INTO %s (answer_id,user_id,vote_type,created_at) VALUES (?, ?, ?, ?)", u.tableName)
	_, err := u.db.Exec(query, answerId, userId, VoteType, time.Now().Unix())
	return err
}

func (u ugcAnswerVotesRepository) Get(userId, answerId int64, VoteType int) (*UgcAnswerVotes, error) {
	var result UgcAnswerVotes
	err := u.db.Get(&result, "SELECT * FROM "+u.tableName+" WHERE 1 AND answer_id = ? and user_id = ? AND vote_type = ?", answerId, userId, VoteType)
	//空不报错
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	return &result, err
}

func NewUgcAnswerVotesRepository() UgcAnswerVotesRepository {
	return &ugcAnswerVotesRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcAnswerVotes,
	}
}
