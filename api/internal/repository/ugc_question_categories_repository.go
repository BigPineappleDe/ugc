package repository

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:39:19
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcQuestionCategories struct {
	Id         int64 `db:"id" json:"id"`                   //
	QuestionId int64 `db:"question_id" json:"question_id"` //问题ID
	CategoryId int64 `db:"category_id" json:"category_id"` //类别ID
}

// UgcQuestionCategoriesRepository 数据交互接口
type UgcQuestionCategoriesRepository interface {
	Add(questionId, categoryId int64) error
	Del(questionId int64) error
	Get(categoryId int64) ([]int64, error)
	GetByIdMap(questionIdList []int64) (map[int64]int64, error)
}
