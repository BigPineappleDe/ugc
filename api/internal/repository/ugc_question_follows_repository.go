package repository

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:18:45
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcQuestionFollows struct {
    	Id int64 `db:"id" json:"id"` //
    	UserId int64 `db:"user_id" json:"user_id"` //关注者用户ID
    	QuestionId int64 `db:"question_id" json:"question_id"` //被关注的问题ID
    	CreatedAt int `db:"created_at" json:"created_at"` //
}

// UgcQuestionFollowsRepository 数据交互接口
type UgcQuestionFollowsRepository interface {

}
