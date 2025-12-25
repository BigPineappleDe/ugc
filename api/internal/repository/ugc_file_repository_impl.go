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
 *  Date: 2025-08-17 22:04:49
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcFileRepository struct {
	db        *sqlx.DB
	tableName string
}

func NewUgcFileRepository() UgcFileRepository {
	return &ugcFileRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcFile,
	}
}

// 在这里实现数据交互...

// AddFile 添加文件
func (r *ugcFileRepository) AddFile(params UgcFile) (int64, error) {
	query := fmt.Sprintf(`INSERT INTO %s (
            file_id, file_name, file_type, file_path, mime_type, file_size, file_hash, created_by, created_at  
	) VALUES (
			:file_id, :file_name, :file_type, :file_path, :mime_type, :file_size, :file_hash, :created_by, :created_at
	)`, r.tableName)
	result, err := r.db.NamedExec(query, params)
	if err != nil {
		return 0, err
	}
	//获取新插入的行ID
	id, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *ugcFileRepository) GetFile(fileId int64, fileHash string) (UgcFile, error) {
	query := fmt.Sprintf("SELECT * FROM %s WHERE file_id = ? OR file_hash = ?", r.tableName)
	var file UgcFile
	// 找不到得报错
	if err := r.db.Get(&file, query, fileId, fileHash); err != nil {
		return file, err
	}
	return file, nil
}
