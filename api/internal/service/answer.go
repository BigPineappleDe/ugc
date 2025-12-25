package service

import (
	"fmt"
	"slices"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:22:08
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type AnswerService struct {
	ugcAnswersRepo     repository.UgcAnswersRepository
	ugcUserRepo        repository.UgcUserRepository
	ugcAnswerVotesRepo repository.UgcAnswerVotesRepository
}

func NewAnswerService() *AnswerService {
	return &AnswerService{
		ugcAnswersRepo:     repository.NewUgcAnswersRepository(), // 初始化仓库
		ugcUserRepo:        repository.NewUgcUserRepository(),
		ugcAnswerVotesRepo: repository.NewUgcAnswerVotesRepository(),
	}
}

// GetList 获取回答列表
func (s *AnswerService) GetList(userId int64, params *dto.AnswerGetListRequest) (interface{}, error) {
	orderStr := "created_at asc"
	// 最新的
	if params.Type == "most_recent" {
		orderStr = "created_at desc"
	}
	list, err := s.ugcAnswersRepo.GetChildList(params.QuestionId, params.ParentAnswerId, 0, 1, orderStr)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get answer list: %s", err.Error()))
		return nil, fmt.Errorf("answer query failed")
	}
	var userIdList []int64
	var answerIdList []int64
	for _, v := range list {
		answerIdList = append(answerIdList, v.AnswerId)
		if slices.Contains(userIdList, v.AuthorId) {
			continue
		}
		userIdList = append(userIdList, v.AuthorId)
		if v.ReplyBy > 0 && v.ReplyBy != v.AuthorId && !slices.Contains(userIdList, v.ReplyBy) {
			userIdList = append(userIdList, v.ReplyBy)
		}
	}
	voteMap, err := s.ugcAnswerVotesRepo.AnswerIdByCount(answerIdList)
	userMap, err := s.ugcUserRepo.GetUserByIdListMap(userIdList)
	var data []interface{}
	for _, v := range list {
		item, _ := utils.StructToMap(v)
		item["author"] = userMap[v.AuthorId]
		if v.ReplyBy > 0 {
			item["reply"] = userMap[v.ReplyBy]
		}
		item["vote_count"] = voteMap[v.AnswerId]
		data = append(data, item)
	}
	return data, nil
}

// Add 添加回答
func (s *AnswerService) Add(userId int64, params *dto.AnswerAddRequest) error {
	if err := s.ugcAnswersRepo.Add(params.AnswerId, params.QuestionId, userId, params.ReplyBy, params.Content); err != nil {
		logger.Log.Error(fmt.Sprintf("add answer: %s", err.Error()))
		return fmt.Errorf("answer add failed")
	}
	// 增加一条通知
	if params.AnswerId > 0 {
		go func() {
			answer, err := s.ugcAnswersRepo.Get(params.AnswerId)
			if err != nil {
				logger.Log.Error(fmt.Sprintf("get answer: %s", err.Error()))
				return
			}
			noticeService := NewNoticesService()
			msgMap := make(map[string]interface{})
			msgMap["q"] = answer.Content //原来的问题
			msgMap["a"] = params.Content //现在的回答
			m := make(map[string]interface{})
			m["user_id"] = userId // 现在回答的人
			m["message"] = msgMap
			if err := noticeService.Add(params.ReplyBy, "comment", answer.QuestionId, "comment", utils.ToJson(m)); err != nil {
				logger.Log.Error(fmt.Sprintf("add notice: %s", err.Error()))
			}
		}()
	}
	return nil
}
