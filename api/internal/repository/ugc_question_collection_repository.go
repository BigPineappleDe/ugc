package repository

/**
 *
 *  User: System
 *  Date: 2025-09-12 22:57:54
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcQuestionCollection struct {
	Id         int64 `db:"id" json:"id"`                   //
	QuestionId int64 `db:"question_id" json:"question_id"` //话题ID
	UserId     int64 `db:"user_id" json:"user_id"`         //收藏人
	CreatedAt  int64 `db:"created_at" json:"created_at"`   //收藏时间
}

// UgcQuestionCollectionRepository 数据交互接口
type UgcQuestionCollectionRepository interface {
	UserGetCollectionMap(userId int64, questionIdList []int64) (map[int64]*UgcQuestionCollection, error)
	Add(userId, questionId int64) error
	Del(id int64) error
	Get(userId, questionId int64) (*UgcQuestionCollection, error)
}
