package repository

/**
 *
 *  User: System
 *  Date: 2025-10-09 21:51:54
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcCaptcha struct {
	Id        int64  `db:"id" json:"id"`                 //
	Email     string `db:"email" json:"email"`           //目标邮箱
	Code      string `db:"code" json:"code"`             //验证码
	CreatedAt int64  `db:"created_at" json:"created_at"` //创建时间
}

// UgcCaptchaRepository 数据交互接口
type UgcCaptchaRepository interface {
	Get(email, code string) (*UgcCaptcha, error)
	Add(email, code string) error
}
