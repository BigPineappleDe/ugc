package repository

/**
 *
 *  User: System
 *  Date: 2025-08-17 22:04:49
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcFile struct {
	FileId    int64  `db:"file_id" json:"file_id"`     //文件ID
	FileName  string `db:"file_name" json:"file_name"` //文件名
	FileType  string `db:"file_type" json:"file_type"` //文件类型：local-本地
	FilePath  string `db:"file_path" json:"file_path"` //文件路径
	MimeType  string `db:"mime_type" json:"mime_type"` //文件的MIME类型，如image/jpeg
	FileSize  int64  `db:"file_size" json:"file_size"` //文件大小，单位：字节
	FileHash  string `db:"file_hash" json:"file_hash"` //文件hash，用于校验和去重
	CreatedBy int64  `db:"created_by" json:"-"`        //创建人
	CreatedAt int64  `db:"created_at" json:"-"`        //更新时间
}

// UgcFileRepository 数据交互接口
type UgcFileRepository interface {
	AddFile(params UgcFile) (int64, error)
	GetFile(fileId int64, fileHash string) (UgcFile, error)
}
