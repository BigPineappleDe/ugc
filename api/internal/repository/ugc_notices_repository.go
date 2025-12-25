package repository

/**
 *
 *  User: System
 *  Date: 2025-09-17 22:05:18
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcNotices struct {
	Id          int64   `db:"id" json:"id"`                     //
	RecipientId int64   `db:"recipient_id" json:"recipient_id"` //接收通知的用户ID
	Type        string  `db:"type" json:"type"`                 //通知类型：system-系统, chat-聊天, comment-评论
	SourceType  *string `db:"source_type" json:"source_type"`   //通知来源数据表
	SourceId    *int64  `db:"source_id" json:"source_id"`       //通知来源的ID
	Content     *string `db:"content" json:"content"`           //额外的通知内容，json格式
	IsRead      int     `db:"is_read" json:"is_read"`           //已读状态：0-未读；1-已读
	CreatedAt   int64   `db:"created_at" json:"created_at"`     //
	UpdatedAt   int64   `db:"updated_at" json:"updated_at"`     //
}

// UgcNoticesRepository 数据交互接口
type UgcNoticesRepository interface {
	GetList(wheres map[string]interface{}, orderByStr string, page, pageSize int) ([]UgcNotices, error)
	GetCount(wheres map[string]interface{}) (int, error)
	Add(params *UgcNotices) error
	Del(userId int64) error
	AllRead(userId int64) error
}
