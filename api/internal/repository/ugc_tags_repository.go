package repository

/**
 *
 *  User: System
 *  Date: 2025-09-04 23:19:15
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcTags struct {
	TagId      int64   `db:"tag_id" json:"tag_id"`     //
	TagName    string  `db:"tag_name" json:"tag_name"` //标签名
	TagTitle   *string `db:"tag_title" json:"tag_title"`
	TagContent *string `db:"tag_content" json:"tag_content"`
	TagBanner  *string `db:"tag_banner" json:"tag_banner"`
	CreatedBy  int64   `db:"created_by" json:"created_by"` //添加用户
	CreatedAt  int     `db:"created_at" json:"created_at"` //增加时间
}

type TagUserTotal struct {
	UserId    int64   `db:"user_id" json:"user_id"`
	UserName  string  `db:"username" json:"username"`
	AvatarUrl *string `db:"avatar_url" json:"avatar_url"`
	Total     int     `db:"total" json:"total"`
}

type TagQuestionCount struct {
	TagId        int64  `db:"tag_id" json:"tag_id"`
	TagName      string `db:"tag_name" json:"tag_name"`
	ViewCount    int    `db:"view_count" json:"view_count"`
	CommentCount int    `db:"comment_count" json:"comment_count"`
}

// UgcTagsRepository 数据交互接口
type UgcTagsRepository interface {
	Add(tagName string, createdBy int64) (int64, error)
	GetByIdList(tagIdList []int64) ([]UgcTags, error)
	GetMainContributors(tagId int64) ([]TagUserTotal, error)
	GetSameList(tagId int64) ([]UgcTags, error)
	Get(tagId int64) (*UgcTags, error)
	GetQuestionCount(tagId int64) (*TagQuestionCount, error)
	GetList(page, pageSize int) ([]UgcTags, error)
	SearchTagInfo(tagId int64, tagName string) (*UgcTags, error)
}
