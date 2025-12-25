package service

import (
	"fmt"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-09-14 15:37:30
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UserSubscribeService struct {
	ugcSubscribeUserRepo repository.UgcSubscribeUserRepository
}

func NewUserSubscribeService() *UserSubscribeService {
	return &UserSubscribeService{
		ugcSubscribeUserRepo: repository.NewUgcSubscribeUserRepository(), // 初始化仓库
	}
}

// UserEvent 关注用户事件
func (s *UserSubscribeService) UserEvent(subscriber, subscribed int64) error {
	subscribe, err := s.ugcSubscribeUserRepo.Get(subscriber, subscribed)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("Get SubscribeUser Error: %v", err))
		return fmt.Errorf("get SubscribeUser error")
	}
	var err2 error
	if subscribe == nil {
		err2 = s.ugcSubscribeUserRepo.Add(subscriber, subscribed)
	} else {
		err2 = s.ugcSubscribeUserRepo.Del(subscribe.Id)
	}
	if err2 != nil {
		logger.Log.Error(fmt.Sprintf("add SubscribeUser Error: %v", err2))
		return fmt.Errorf("SubscribeUser event error")
	}
	return nil
}

// UserStatus 用户的关注状态
func (s *UserSubscribeService) UserStatus(userId, subscribed int64) (int, error) {
	info, err := s.ugcSubscribeUserRepo.Get(userId, subscribed)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get SubscribeUser Error: %v", err))
		return 0, fmt.Errorf("get SubscribeUser error")
	}
	if info != nil {
		return 1, nil
	}
	return 0, nil
}

// GetUserSubscribedCount 查询用户被订阅的数量
func (s *UserSubscribeService) GetUserSubscribedCount(userId int64) (interface{}, error) {
	count, err := s.ugcSubscribeUserRepo.GetSubscribedCount(userId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get SubscribeUser Count Error: %v", err))
		return 0, fmt.Errorf("get SubscribeUser Count error")
	}
	return count, nil
}
