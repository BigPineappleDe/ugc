package service

import (
	"fmt"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:22:39
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type AnswerVoteService struct {
	ugcAnswerVotesRepo repository.UgcAnswerVotesRepository
}

func NewAnswerVoteService() *AnswerVoteService {
	return &AnswerVoteService{
		ugcAnswerVotesRepo: repository.NewUgcAnswerVotesRepository(), // 初始化仓库
	}
}

// Like 点赞
func (s *AnswerVoteService) Like(userId int64, params *dto.AnswerVoteLikeRequest) error {
	info, err := s.ugcAnswerVotesRepo.Get(userId, params.AnswerId, 1)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("[AnswerVoteService] Like error: %v", err))
		return fmt.Errorf("get answer vote failed")
	}
	var err2 error
	if info == nil {
		//增加点赞
		err2 = s.ugcAnswerVotesRepo.Add(userId, params.AnswerId, 1)
	} else {
		//取消点赞
		err2 = s.ugcAnswerVotesRepo.Del(info.Id)
	}
	if err2 != nil {
		logger.Log.Error(fmt.Sprintf("[AnswerVoteService] Like error: %v", err2))
		return fmt.Errorf("add answer vote failed")
	}
	return nil
}
