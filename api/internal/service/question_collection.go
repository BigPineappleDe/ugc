package service

import (
	"fmt"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-09-12 22:57:44
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type QuestionCollectionService struct {
	ugcQuestionCollectionRepo repository.UgcQuestionCollectionRepository
}

func NewQuestionCollectionService() *QuestionCollectionService {
	return &QuestionCollectionService{
		ugcQuestionCollectionRepo: repository.NewUgcQuestionCollectionRepository(), // 初始化仓库
	}
}

// Collection 关注业务操作
func (s *QuestionCollectionService) Collection(userId, questionId int64) error {
	result, err := s.ugcQuestionCollectionRepo.Get(userId, questionId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get question like: %s", err.Error()))
		return fmt.Errorf("1.question like query failed")
	}
	var err2 error
	if result == nil {
		err2 = s.ugcQuestionCollectionRepo.Add(userId, questionId)
	} else {
		err2 = s.ugcQuestionCollectionRepo.Del(result.Id)
	}
	if err2 != nil {
		logger.Log.Error(fmt.Sprintf("add question like: %s", err2.Error()))
		return fmt.Errorf("2.question like failed")
	}
	return nil
}
