package dto

import "mime/multipart"

/**
 *
 *  User: System
 *  Date: 2025-08-17 22:05:02
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

// FileUploadRequest 文件上传
type FileUploadRequest struct {
	IsChunk     *int                  `form:"is_chunk" binding:"required"`  // 是否分片
	FileName    string                `form:"file_name" binding:"required"` // 文件名
	ChunkNumber int                   `form:"chunk_number"`                 // 分片编号
	TotalSize   int                   `form:"total_size"`                   // 总切片
	FileMD5     string                `form:"file_md5" binding:"required"`  // 文件MD5
	File        *multipart.FileHeader `form:"file" binding:"required"`      // 文件
}

// FileGetRequest 获取文件二进制流
type FileGetRequest struct {
	FileId   int64  `form:"file_id"`
	FileHash string `form:"file_hash"`
}
