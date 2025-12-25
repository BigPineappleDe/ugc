package pathutils

import (
	"fmt"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/18 10:57
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

// EnsureDirExists 确保目录存在
func EnsureDirExists(path string) (string, error) {
	// 判断路径是否存在
	if _, err := os.Stat(path); os.IsNotExist(err) {
		// 路径不存在，创建目录
		// os.ModePerm 是 0777，表示所有用户都可以读、写、执行
		if err := os.MkdirAll(path, os.ModePerm); err != nil {
			return "", err
		}
	}
	return path, nil
}

// SaveFile 保存文件
func SaveFile(file *multipart.FileHeader, dstPath string) error {
	srcFile, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open uploaded file: %v", err)
	}
	defer srcFile.Close()

	// 确保路径存在
	dstDir := filepath.Dir(dstPath)
	if _, err := EnsureDirExists(dstDir); err != nil {
		return fmt.Errorf("failed to create directory: %v", err)
	}

	//创建目标文件
	dstFile, err := os.Create(dstPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %v", err)
	}
	defer dstFile.Close()

	//复制文件内容
	if _, err := io.Copy(dstFile, srcFile); err != nil {
		return fmt.Errorf("failed to copy file content: %v", err)
	}

	return nil
}

// GetFilesInDir 把指定文件夹下的所有文件都拿出来
func GetFilesInDir(dirPath string) ([]string, error) {
	var files []string
	//读取目录内容
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %v", err)
	}
	// 遍历目录
	for _, entry := range entries {
		// 只处理文件
		if !entry.IsDir() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

// MergeChunkFiles 按数字顺序合并分片文件
func MergeChunkFiles(chunkDir, outputFile string, totalChunks int) error {
	out, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %v", err)
	}
	defer out.Close()

	// 按顺序合并分片
	for i := 1; i <= totalChunks; i++ {
		chunkFile := filepath.Join(chunkDir, fmt.Sprintf("chunk_%d", i))
		// 检查分片文件是否存在
		if _, err := os.Stat(chunkFile); os.IsNotExist(err) {
			return fmt.Errorf("chunk file %s does not exist", chunkFile)
		}

		if err := CopyFileContent(chunkFile, out); err != nil {
			return fmt.Errorf("failed to copy chunk %d: %v", i, err)
		}
	}
	return nil
}

// CopyFileContent 复制文件内容
func CopyFileContent(inputFile string, output *os.File) error {
	// 打开输入文件
	in, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %v", err)
	}
	defer in.Close()
	// 复制文件内容
	if _, err := io.Copy(output, in); err != nil {
		return fmt.Errorf("failed to copy file content: %v", err)
	}
	return nil
}

// GetFileSize 获取文件的大小
func GetFileSize(filePath string) (int64, error) {
	fileInfo, err := os.Stat(filePath)
	if err != nil {
		return 0, err
	}
	return fileInfo.Size(), nil
}

// RemoveDIR 删除目录，包括所有文件
func RemoveDIR(dirPath string) error {
	// 检查目录是否存在
	info, err := os.Stat(dirPath)
	if err != nil {
		//目录不存在，直接返回
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("failed to stat directory %s: %v", dirPath, err)
	}
	//检查是否为目录
	if !info.IsDir() {
		return fmt.Errorf("%s is not a directory", dirPath)
	}
	//读取目录内容
	entries, err := os.ReadDir(dirPath)
	if err != nil {
		return fmt.Errorf("failed to read directory %s: %v", dirPath, err)
	}
	//递归删除所有内容
	for _, entry := range entries {
		entryPath := filepath.Join(dirPath, entry.Name())

		if entry.IsDir() {
			// 递归删除子目录
			if err := RemoveDIR(entryPath); err != nil {
				return err
			}
		} else {
			// 删除文件
			if err := os.Remove(entryPath); err != nil {
				return fmt.Errorf("failed to remove file %s: %v", entryPath, err)
			}
		}
	}
	// 删除空目录
	if err := os.Remove(dirPath); err != nil {
		return fmt.Errorf("failed to remove directory %s: %v", dirPath, err)
	}
	return nil
}
