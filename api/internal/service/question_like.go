package service

import (
	"fmt"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-09-11 14:05:28
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type QuestionLikeService struct {
	ugcQuestionLikeRepo repository.UgcQuestionLikeRepository
}

func NewQuestionLikeService() *QuestionLikeService {
	return &QuestionLikeService{
		ugcQuestionLikeRepo: repository.NewUgcQuestionLikeRepository(), // 初始化仓库
	}
}

func (s *QuestionLikeService) Like(userId, questionId int64) error {
	result, err := s.ugcQuestionLikeRepo.Get(userId, questionId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get question like: %s", err.Error()))
		return fmt.Errorf("1.question like query failed")
	}
	var err2 error
	if result == nil {
		err2 = s.ugcQuestionLikeRepo.Add(userId, questionId)
	} else {
		err2 = s.ugcQuestionLikeRepo.Del(result.Id)
	}
	if err2 != nil {
		logger.Log.Error(fmt.Sprintf("add question like: %s", err2.Error()))
		return fmt.Errorf("2.question like failed")
	}
	return nil
}
