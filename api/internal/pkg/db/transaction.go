package db

import "github.com/jmoiron/sqlx"

/**
 *
 *  User: xuqing
 *  Date: 2025/9/4 23:52
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 事物管理器
 *
 */

type TransactionManager struct {
	db *sqlx.DB
}

// NewTransactionManager 创建一个事务管理器
func NewTransactionManager(name string) *TransactionManager {
	return &TransactionManager{
		db: GetDB(name),
	}
}

// WithinTransaction 在事务中执行
func (tm *TransactionManager) WithinTransaction(fn func(tx *sqlx.Tx) error) error {
	tx, err := tm.db.Beginx()
	if err != nil {
		return err
	}
	defer func() {
		if p := recover(); p != nil {
			tx.Rollback()
			panic(p)
		} else if err != nil {
			tx.Rollback()
		} else {
			err = tx.Commit()
		}
	}()
	err = fn(tx)
	return err
}
