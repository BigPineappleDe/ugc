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
 *  Date: 2025-10-14 16:31:10
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type HiddenService struct {
	ugcHiddenRepo repository.UgcHiddenRepository
}

func NewHiddenService() *HiddenService {
	return &HiddenService{
		ugcHiddenRepo: repository.NewUgcHiddenRepository(), // 初始化仓库
	}
}

// Add 添加隐藏信息
func (s *HiddenService) Add(userId int64, input *dto.HiddenAddRequest) error {
	// 先查一下有没有
	hidden, err := s.ugcHiddenRepo.Get(userId, input.BusinessType, input.BusinessId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get hidden error: %s", err))
		return fmt.Errorf("get hidden error")
	}
	if hidden != nil {
		return fmt.Errorf("hidden exists")
	}
	if err = s.ugcHiddenRepo.Add(userId, input.BusinessType, input.BusinessId); err != nil {
		logger.Log.Error(fmt.Sprintf("add hidden error: %s", err))
		return fmt.Errorf("add hidden error")
	}
	return nil
}
