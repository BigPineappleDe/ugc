package enum

/**
 *
 *  User: xuqing
 *  Date: 2025/8/18 21:25
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 收藏业务枚举类
 *
 */

// FavoriteType 收藏类别枚举
type FavoriteType string

const (
	// FavoriteTypeQuestion 问题
	FavoriteTypeQuestion FavoriteType = "question"
)

// IsValid 检查是否有效
func (ft FavoriteType) IsValid() bool {
	switch ft {
	case FavoriteTypeQuestion:
		return true
	}
	return false
}
