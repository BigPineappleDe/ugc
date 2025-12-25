package db

import (
	"fmt"
	"sync"
	"time"
	"ugc/api/internal/pkg/config"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 22:19
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

var (
	dbMap = make(map[string]*sqlx.DB)
	mu    sync.RWMutex
	once  sync.Once
)

// InitMySQL 单例初始化，只执行一次
func InitMySQL(cfgs []config.MySQLConfig) error {
	var err error
	once.Do(func() {
		err = initMySQL(cfgs)
	})
	return err
}

// 真正初始化逻辑，内部调用
func initMySQL(cfgs []config.MySQLConfig) error {
	mu.Lock()
	defer mu.Unlock()
	for _, cfg := range cfgs {
		// 如果已经存在，关闭旧连接，避免泄漏
		if oldDB, exists := dbMap[cfg.DBName]; exists {
			_ = oldDB.Close()
		}

		dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?parseTime=true&loc=Local&charset=utf8mb4",
			cfg.User, cfg.Password, cfg.Host, cfg.Port, cfg.DBName)

		db, err := sqlx.Open("mysql", dsn)
		if err != nil {
			return fmt.Errorf("open db [%s] failed: %w", cfg.DBName, err)
		}

		db.SetMaxOpenConns(cfg.MaxOpenConns)
		db.SetMaxIdleConns(cfg.MaxIdleConns)
		db.SetConnMaxLifetime(time.Duration(cfg.ConnMaxLifetime) * time.Second)

		if err := db.Ping(); err != nil {
			db.Close()
			return fmt.Errorf("ping db [%s] failed: %w", cfg.DBName, err)
		}
		dbMap[cfg.KeyName] = db
	}
	return nil
}

// GetDB 并发安全读取数据库实例，找不到返回 nil
func GetDB(name string) *sqlx.DB {
	mu.RLock()
	defer mu.RUnlock()
	return dbMap[name]
}

// CloseAll 关闭所有连接，用于程序退出
func CloseAll() {
	mu.Lock()
	defer mu.Unlock()
	for name, db := range dbMap {
		_ = db.Close()
		delete(dbMap, name)
	}
}
