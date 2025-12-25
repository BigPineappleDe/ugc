package service

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/constant"
	"ugc/api/internal/pkg/encrypt"
	"ugc/api/internal/pkg/pathutils"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-08-17 22:05:02
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type FileService struct {
	ugcFileRepo repository.UgcFileRepository
}

func NewFileService() *FileService {
	return &FileService{
		ugcFileRepo: repository.NewUgcFileRepository(), // 初始化仓库
	}
}

// UploadFile 上传文件
func (s *FileService) UploadFile(userId int64, params *dto.FileUploadRequest) (interface{}, error) {
	// 先把文件和文件名、文件大小拿出来
	fileMD5 := params.FileMD5
	fileName := params.FileName
	totalSize := params.TotalSize
	isChunk := *params.IsChunk == 1
	chunkNumber := params.ChunkNumber
	file := params.File
	// 设置一个唯一的文件名，md5(文件名+时间戳(毫秒级))
	fileHashName := encrypt.MD5(fmt.Sprintf("%s_%s_%d", time.Now().Format("20060102"), fileName, time.Now().UnixMilli()))
	// 获取文件的后缀
	fileExt := file.Filename[strings.LastIndex(file.Filename, ".")+1:]
	fileRealHashName := fileHashName
	chunkNumberFileName := fmt.Sprintf("chunk_%d", chunkNumber)
	if fileExt != "" {
		fileRealHashName += fmt.Sprintf(".%s", fileExt)
	}
	// 临时路径
	tmpFullPath := fmt.Sprintf("%s/%s/%s", constant.TmpDIR, time.Now().Format("20060102"), fileMD5)
	// 获取文件的MimeType
	mimeType := file.Header.Get("Content-Type")
	// 存放路径，用一个方法确保路径一定存在
	fullPath, err := pathutils.EnsureDirExists(fmt.Sprintf("%s/%s", constant.UploadDIR, time.Now().Format("20060102")))
	if err != nil {
		return nil, err
	}
	// 文件实际存放路径
	realFilePath := fmt.Sprintf("%s/%s", fullPath, fileRealHashName)
	// 判断是否是切片
	if isChunk {
		// 是切片
		if chunkNumber == 0 || totalSize == 0 {
			return nil, fmt.Errorf("splitting a file must require a **ChunkNumber** and the **TotalSize**")
		}
		//这是切片的逻辑
		// 先存到临时路径里面去
		if err := pathutils.SaveFile(file, fmt.Sprintf("%s/%s", tmpFullPath, chunkNumberFileName)); err != nil {
			return nil, err
		}
		// 存进去了，再判断下切片是不是都有了
		tmpAllFiles, err := pathutils.GetFilesInDir(tmpFullPath)
		if err != nil {
			return nil, err
		}
		if len(tmpAllFiles) < totalSize {
			return nil, nil
		}
		// 遍历所有临时文件
		// 完成所有缓存的状态
		isTmpAll := true
		for page := 1; page <= totalSize; page++ {
			tmpFileName := fmt.Sprintf("chunk_%d", page)
			// 判断数组是否存在这个文件
			if !slices.Contains(tmpAllFiles, tmpFileName) {
				isTmpAll = false
				break
			}
		}
		//缓存没有完成，那就不往下走了
		if !isTmpAll {
			return nil, nil
		}
		//先创建一个输出文件
		out, err := os.Create(realFilePath)
		if err != nil {
			return nil, fmt.Errorf("failed to create output file: %v", err)
		}
		defer out.Close()
		//合并分片文件
		if err := pathutils.MergeChunkFiles(tmpFullPath, realFilePath, totalSize); err != nil {
			return nil, err
		}
	} else {
		//直接把文件存到实际位置
		if err := pathutils.SaveFile(file, realFilePath); err != nil {
			return nil, err
		}
	}

	fileSize, err := pathutils.GetFileSize(realFilePath)
	if err != nil {
		return nil, err
	}
	f := repository.UgcFile{
		FileName:  fileName,
		FileType:  "local",
		FilePath:  realFilePath,
		MimeType:  mimeType,
		FileSize:  fileSize,
		FileHash:  fileHashName,
		CreatedBy: userId,
		CreatedAt: time.Now().Unix(),
	}
	//存入数据库
	fileId, err := s.ugcFileRepo.AddFile(f)
	if err != nil {
		//把已经存的文件销毁掉
		_ = pathutils.RemoveDIR(realFilePath)
		return nil, err
	}
	f.FileId = fileId
	//最后把临时存放的路径里的文件都删除掉
	_ = pathutils.RemoveDIR(tmpFullPath)
	//输出去
	return f, nil
}

// GetFile 获取文件流
func (s *FileService) GetFile(params *dto.FileGetRequest) (repository.UgcFile, error) {
	var file repository.UgcFile
	var err error
	if params.FileId == 0 && params.FileHash == "" {
		return file, fmt.Errorf("fileId or fileHash is required")
	}
	// 找到文件
	file, err = s.ugcFileRepo.GetFile(params.FileId, params.FileHash)
	if err != nil {
		// 如果是空就不报错
		if errors.Is(err, sql.ErrNoRows) {
			return file, nil
		}
		return file, err
	}
	return file, nil
}
