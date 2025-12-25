package repository

/**
 *
 *  User: System
 *  Date: 2025-09-14 12:25:01
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcFeedback struct {
	Id        int64  `db:"id" json:"id"`                 //
	UserId    int64  `db:"user_id" json:"user_id"`       //反馈人
	Content   string `db:"content" json:"content"`       //反馈内容
	Status    int    `db:"status" json:"status"`         //处理状态：0-未处理；1-已处理
	CreatedAt int    `db:"created_at" json:"created_at"` //提交时间
	UpdatedAt int    `db:"updated_at" json:"updated_at"` //更新时间
}

type Feedback struct {
	Id        int64   `db:"id" json:"id"`                 //
	UserId    int64   `db:"user_id" json:"user_id"`       //反馈人
	UserName  *string `db:"username" json:"username"`     // 反馈人名
	Content   string  `db:"content" json:"content"`       //反馈内容
	Status    int     `db:"status" json:"status"`         //处理状态：0-未处理；1-已处理
	CreatedAt int64   `db:"created_at" json:"created_at"` //提交时间
	UpdatedAt int64   `db:"updated_at" json:"updated_at"` //更新时间
}

// UgcFeedbackRepository 数据交互接口
type UgcFeedbackRepository interface {
	Add(userId int64, content string) (int64, error)
	GetList(page, pageSize int, status int) ([]Feedback, int, error)
	Update(Id int64, status int) error
}
