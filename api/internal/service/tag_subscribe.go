package service

import (
	"fmt"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-09-16 20:29:13
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type TagSubscribeService struct {
	ugcTagSubscribeRepo repository.UgcTagSubscribeRepository
}

func NewTagSubscribeService() *TagSubscribeService {
	return &TagSubscribeService{
		ugcTagSubscribeRepo: repository.NewUgcTagSubscribeRepository(), // 初始化仓库
	}
}

// GetUserTagSubscribe 获取用户订阅的标签
func (s *TagSubscribeService) GetUserTagSubscribe(userId, tagId int64) (interface{}, error) {
	result, err := s.ugcTagSubscribeRepo.Get(userId, tagId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get user tag subscribe: %s", err.Error()))
		return nil, fmt.Errorf("get user tag subscribe failed")
	}
	return result, nil
}

// EventUserTagSubscribe 用户订阅事件
func (s *TagSubscribeService) EventUserTagSubscribe(userId, tagId int64) error {
	result, err := s.ugcTagSubscribeRepo.Get(userId, tagId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get user tag subscribe: %s", err.Error()))
		return fmt.Errorf("get user tag subscribe failed")
	}
	var err2 error
	if result == nil {
		err2 = s.ugcTagSubscribeRepo.Add(userId, tagId)
	} else {
		err2 = s.ugcTagSubscribeRepo.Del(result.Id)
	}
	return err2
}

// GetUserTagSubscribeList 获取用户订阅的标签列表
func (c *TagSubscribeService) GetUserTagSubscribeList(userId int64) (interface{}, error) {
	result, err := c.ugcTagSubscribeRepo.List(userId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get user tag subscribe list: %s", err.Error()))
		return nil, fmt.Errorf("get user tag subscribe list failed")
	}
	return result, nil
}
