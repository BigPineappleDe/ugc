package repository

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:18:37
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcQuestionTags struct {
	Id         int64 `db:"id" json:"id"`                   //
	QuestionId int64 `db:"question_id" json:"question_id"` //问题ID
	TagId      int64 `db:"tag_id" json:"tag_id"`           //标签ID
}

// UgcQuestionTagsRepository 数据交互接口
type UgcQuestionTagsRepository interface {
	Add(questionId, tagId int64) error
	Get(questionId int64) ([]UgcQuestionTags, error)
	Del(questionId int64) error
}
