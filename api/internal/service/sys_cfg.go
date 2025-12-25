package service

import (
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-08-17 01:29:28
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type SysCfgService struct {
	ugcSysCfgRepo repository.UgcSysCfgRepository
}

func NewSysCfgService() *SysCfgService {
	return &SysCfgService{
		ugcSysCfgRepo: repository.NewUgcSysCfgRepository(), // 初始化仓库
	}
}

// Test
func (s *SysCfgService) Test(result interface{}) interface{} {
	return result
}

// GetDashboard 获取仪表盘数据
func (s *SysCfgService) GetDashboard() (interface{}, error) {
	return s.ugcSysCfgRepo.GetDashboard()
}

// GetUserRemind 获取用户提醒
func (s *SysCfgService) GetUserRemind(userId int64) (interface{}, error) {
	return s.ugcSysCfgRepo.GetUserRemind(userId)
}
