package utils

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"ugc/api/internal/pkg/config"

	"github.com/oklog/ulid"
	"golang.org/x/net/html"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/9/8 14:31
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

// StructToMap 结构体转Map
func StructToMap(item interface{}) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	jsonBytes, err := json.Marshal(item)
	if err != nil {
		return nil, err
	}
	err = json.Unmarshal(jsonBytes, &result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// ExtractImgSrc 提取HTML中的图片src
func ExtractImgSrc(htmlContent string) (string, error) {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return "", err
	}
	var imgSrc string
	var f func(*html.Node)
	f = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			for _, attr := range n.Attr {
				if attr.Key == "src" {
					imgSrc = attr.Val
					return
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			f(c)
		}
	}
	f(doc)

	return imgSrc, nil
}

// StripHTMLTags 移除HTML标签
func StripHTMLTags(htmlContent string) string {
	doc, err := html.Parse(strings.NewReader(htmlContent))
	if err != nil {
		return htmlContent // 如果解析失败，返回原始内容
	}

	var text strings.Builder
	var extractText func(*html.Node)
	extractText = func(n *html.Node) {
		if n.Type == html.TextNode {
			text.WriteString(n.Data)
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			extractText(c)
		}
	}
	extractText(doc)

	return text.String()
}

// JSONToStruct json转结构体
func JSONToStruct[T any](data string) (T, error) {
	var result T
	err := json.Unmarshal([]byte(data), &result)
	if err != nil {
		var zero T
		return zero, fmt.Errorf("JSONToStruct: %w", err)
	}
	return result, err
}

// ToInt64 辅助函数：安全地将 interface{} 转换为 int64
func ToInt64(value interface{}) int64 {
	switch v := value.(type) {
	case int64:
		return v
	case int:
		return int64(v)
	case int32:
		return int64(v)
	case float64:
		// 确保是整数
		if v == float64(int64(v)) {
			return int64(v)
		}
		return 0
	case float32:
		if v == float32(int64(v)) {
			return int64(v)
		}
		return 0
	case string:
		if i, err := strconv.ParseInt(v, 10, 64); err == nil {
			return i
		}
		return 0
	default:
		return 0
	}
}

// ToJson 辅助函数：将 interface{} 转换为 JSON 字符串
func ToJson(m interface{}) string {
	jsonBytes, err := json.Marshal(m)
	if err != nil {
		return ""
	}
	return string(jsonBytes)
}

// GetRemoteBlob 获取远程文件
func GetRemoteBlob(remoteURL string) ([]byte, int64, error) {
	// 输入验证
	if remoteURL == "" {
		return nil, 0, fmt.Errorf("remote URL cannot be empty")
	}

	// 创建HTTP客户端，支持代理配置
	client := &http.Client{}
	proxyAddr := config.GetProxy()
	if proxyAddr != "" {
		proxyURL, err := url.Parse(proxyAddr)
		if err != nil {
			return nil, 0, fmt.Errorf("proxy url parse error: %v", err)
		}
		client.Transport = &http.Transport{
			Proxy: http.ProxyURL(proxyURL),
		}
	}

	// 1. 下载远程图片
	resp, err := client.Get(remoteURL)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to download image: %v", err)
	}
	defer func() {
		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
	}()

	if resp.StatusCode != http.StatusOK {
		return nil, 0, fmt.Errorf("download error, code: %d", resp.StatusCode)
	}

	// 2. 创建临时目录
	tmpDir := filepath.Join(os.TempDir(), "ugcavatar")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return nil, 0, fmt.Errorf("failed to create temp directory: %v", err)
	}

	// 3. 创建临时文件
	tmpFile, err := os.CreateTemp(tmpDir, "avatar_*.jpg")
	if err != nil {
		return nil, 0, fmt.Errorf("failed to create temp file: %v", err)
	}

	// 4. 确保资源正确清理
	defer func() {
		if tmpFile != nil {
			tmpFile.Close()
			// 清理临时文件
			os.Remove(tmpFile.Name())
		}
	}()
	//获取文件信息
	fileinfo, err := tmpFile.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("failed to get file info: %v", err)
	}

	// 5. 将响应内容写入临时文件
	_, err = io.Copy(tmpFile, resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to write image data: %v", err)
	}
	fileContent, err := os.ReadFile(tmpFile.Name())
	if err != nil {
		return nil, 0, fmt.Errorf("failed to read image file: %v", err)
	}
	return fileContent, fileinfo.Size(), nil
}

// Int64ToString 将 int64 切片转换为字符串
func Int64ToString(slice []int64, sep string) string {
	strSlice := make([]string, len(slice))
	for i, v := range slice {
		strSlice[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(strSlice, sep)
}

// GetOrderNumber 获取订单号
func GetOrderNumber() string {
	t := time.Now()
	entropy := rand.New(rand.NewSource(t.UnixNano()))
	id := ulid.MustNew(ulid.Timestamp(t), entropy)
	return id.String()
}

// Ternary 模拟三元运算符的功能
func Ternary(condition bool, trueValue, falseValue interface{}) interface{} {
	if condition {
		return trueValue
	}
	return falseValue
}

// GetRemainingDays 获取剩余天数,小于一天等于1天
func GetRemainingDays(timestamp int64) int {
	// 将整型时间戳转换为Time
	targetTime := time.Unix(timestamp, 0)
	currentTime := time.Now()

	// 计算时间差
	duration := targetTime.Sub(currentTime)

	// 计算天数
	days := int(duration.Hours() / 24)

	// 如果小于1天（包括负数和小于24小时的正数）都按1天算
	if days < 1 {
		return 1
	}
	return days
}

// SplitStringByLength 根据长度切割字符串
func SplitStringByLength(s string, chunkSize int) []string {
	if s == "" || chunkSize <= 0 {
		return nil
	}
	// 1. 将字符串转换为 []rune，确保正确处理多字节字符（如中文）
	runes := []rune(s)
	// 如果字符串长度小于等于 chunkSize，直接返回整个字符串
	if len(runes) <= chunkSize {
		return []string{s}
	}
	var chunks []string
	// 2. 循环切割
	for i := 0; i < len(runes); i += chunkSize {
		end := i + chunkSize
		// 确保不会越界
		if end > len(runes) {
			end = len(runes)
		}
		// 3. 取出子 []rune 并转换回 string
		chunk := runes[i:end]
		chunks = append(chunks, string(chunk))
	}
	return chunks
}

// SliceString 缩减字符串
func SliceString(content string, sliceLength int) string {
	if len(content) <= sliceLength {
		return content
	}
	return content[:sliceLength] + "..."
}
