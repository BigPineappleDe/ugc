package repository

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:19:47
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcAnswers struct {
	AnswerId       int64  `db:"answer_id" json:"answer_id"`               //回答ID
	QuestionId     int64  `db:"question_id" json:"question_id"`           //关联的问题ID
	ParentAnswerId int64  `db:"parent_answer_id" json:"parent_answer_id"` //父节点ID
	ChildCount     int    `db:"child_count" json:"child_count"`           //子回复节点数量
	Content        string `db:"content" json:"content"`                   //回答内容
	AuthorId       int64  `db:"author_id" json:"author_id"`               //回答者ID
	ReplyBy        int64  `db:"reply_by" json:"reply_by"`                 //回复者ID
	CreatedAt      int    `db:"created_at" json:"created_at"`             //创建时间
	UpdatedAt      int    `db:"updated_at" json:"updated_at"`             //最后更新时间
	UpvoteCount    int    `db:"upvote_count" json:"upvote_count"`         //赞同数
	DownvoteCount  int    `db:"downvote_count" json:"downvote_count"`     //反对数
	Status         int    `db:"status" json:"status"`                     //回答状态：0-审核中；1-正常
	Deleted        int    `db:"deleted" json:"deleted"`                   //删除：0-未删除；1-已删除
	DeletedAt      int    `db:"deleted_at" json:"deleted_at"`             //删除时间
}

// UgcAnswersRepository 数据交互接口
type UgcAnswersRepository interface {
	GetChildList(questionId, parentAnswerId, authorId int64, status int, orderStr string) ([]UgcAnswers, error)
	Add(AnswerId, questionId, authorId, replyBy int64, content string) error
	GetCount(questionIdList []int64) (map[int64]int, error)
	Get(answerId int64) (*UgcAnswers, error)
}
