package repository

/**
 *
 *  User: System
 *  Date: 2025-09-11 14:04:09
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcQuestionLike struct {
	Id         int64 `db:"id" json:"id"`                   //
	QuestionId int64 `db:"question_id" json:"question_id"` //话题ID
	UserId     int64 `db:"user_id" json:"user_id"`         //点赞人
	CreatedAt  int64 `db:"created_at" json:"created_at"`   //点赞时间
}

// UgcQuestionLikeRepository 数据交互接口
type UgcQuestionLikeRepository interface {
	Add(userId, questionId int64) error
	Del(id int64) error
	Get(userId, questionId int64) (*UgcQuestionLike, error)
	UserGetLikeMap(userId int64, questionIdList []int64) (map[int64]*UgcQuestionLike, error)
	GetLikeCount(questionIdList []int64) (map[int64]int, error)
}
