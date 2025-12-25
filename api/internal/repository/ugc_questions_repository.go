package repository

import "ugc/api/internal/dto"

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:19:12
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcQuestions struct {
	QuestionId   int64   `db:"question_id" json:"question_id"`     //问题ID
	Title        string  `db:"title" json:"title"`                 //问题标题
	Banner       *string `db:"banner" json:"banner"`               //问题Banner
	ZipContent   *string `db:"zip_content" json:"zip_content"`     //问题内容(压缩，500字符内)
	Content      string  `db:"content" json:"content"`             //问题内容
	AuthorId     int64   `db:"author_id" json:"author_id"`         //提问者ID
	LikeCount    int     `db:"like_count" json:"like_count"`       //喜欢数量
	AnswerCount  int     `db:"answer_count" json:"answer_count"`   //回答数量
	ViewCount    int     `db:"view_count" json:"view_count"`       //浏览量
	Recommend    int     `db:"recommend" json:"recommend"`         //是否推荐：0-否；1-是
	RecommendCat int     `db:"recommend_cat" json:"recommend_cat"` //专题推荐：0-否；1-是
	Status       int     `db:"status" json:"status"`               //状态：0-审核中；1-正常
	Draft        int     `db:"draft" json:"draft"`                 //草稿：0-否；1-是
	Deleted      int     `db:"deleted" json:"deleted"`             //删除状态：0-未删除；1-已删除
	DeletedAt    *int64  `db:"deleted_at" json:"deleted_at"`       //删除时间
	CreatedAt    int64   `db:"created_at" json:"created_at"`       //
	UpdatedAt    int64   `db:"updated_at" json:"updated_at"`       //
	ReportCount  int     `db:"report_count" json:"report_count"`
	Hidden       int     `db:"hidden" json:"hidden"`
	AuditorId    int64   `db:"auditor_id" json:"auditor_id"`
}

// QuestionEvents 事件用的结构体
type QuestionEvents struct {
	CreatedAt  int64   `db:"created_at" json:"created_at"`
	QuestionId int64   `db:"question_id" json:"question_id"`
	Type       string  `db:"type" json:"type"`
	Title      string  `db:"title" json:"title"`
	Content    *string `db:"content" json:"content"`
	Banner     *string `db:"banner" json:"banner"`
}

// UgcQuestionsRepository 数据交互接口
type UgcQuestionsRepository interface {
	Add(params *UgcQuestions) error
	Edit(params *UgcQuestions) error
	Get(questionId int64, isGetContent bool) (*UgcQuestions, error)
	List(input *dto.QuestionGetListRequest, orderByStr string, page, pageSize int, userId int64) (*[]UgcQuestions, *int, error)
	Events(evenType string, userId int64, page, pageSize int) (*[]QuestionEvents, error)
	GetTopicArticleList(tagId int64, orderStr string, page, pageSize int) (*[]UgcQuestions, error)
	UpdateViewCount(questionId int64) error
	ReviewArticle(questionId int64, status int) error
	UpdateStatus(questionId int64, status int) error
	AdminGetList(search string, status, hidden, timeSort, reportCount, page, pageSize int) ([]*UgcQuestions, *int, error)
	EditAdminStatus(questionId int64, status string) error
	EditAdminAuditor(questionId int64, auditorId int64) error
}
