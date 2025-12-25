package repository

import (
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:18:45
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcQuestionFollowsRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func NewUgcQuestionFollowsRepository() UgcQuestionFollowsRepository {
	return &ugcQuestionFollowsRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcQuestionFollows,
	}
}

func NewUgcQuestionFollowsRepositoryWithTx(tx *sqlx.Tx) UgcQuestionFollowsRepository {
	return &ugcQuestionFollowsRepository{
		tx:        tx,
		tableName: tables.UgcQuestionFollows,
	}
}

// 在这里实现数据交互...
