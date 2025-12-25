package repository

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:19:57
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcAnswerVotes struct {
	Id        int64 `db:"id" json:"id"`                 //
	AnswerId  int64 `db:"answer_id" json:"answer_id"`   //回答ID
	UserId    int64 `db:"user_id" json:"user_id"`       //用户ID
	VoteType  int   `db:"vote_type" json:"vote_type"`   //投票类型：1-赞同, -1-反对
	CreatedAt int   `db:"created_at" json:"created_at"` //
}

// UgcAnswerVotesRepository 数据交互接口
type UgcAnswerVotesRepository interface {
	Get(userId, answerId int64, VoteType int) (*UgcAnswerVotes, error)
	Add(userId, answerId int64, VoteType int) error
	Del(id int64) error
	AnswerIdByCount(answerIdList []int64) (map[int64]int, error)
}
