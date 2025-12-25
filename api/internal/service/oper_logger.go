package service

import (
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-10-17 00:23:51
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type OperLoggerService struct {
	ugcOperLoggerRepo repository.UgcOperLoggerRepository
	ugcUserRepo       repository.UgcUserRepository
}

func NewOperLoggerService() *OperLoggerService {
	return &OperLoggerService{
		ugcOperLoggerRepo: repository.NewUgcOperLoggerRepository(), // 初始化仓库
		ugcUserRepo:       repository.NewUgcUserRepository(),
	}
}

// Test
func (s *OperLoggerService) Test(result interface{}) interface{} {
	return result
}

func (s *OperLoggerService) Get(input *dto.OperLoggerGetRequest) (interface{}, error) {
	result, err := s.ugcOperLoggerRepo.Get(input.BusinessType, input.BusinessId)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil
	}
	var userIdList []int64
	for _, v := range result {
		userIdList = append(userIdList, v.OperatorId)
	}
	userMap, _ := s.ugcUserRepo.GetUserByIdListMap(userIdList)
	var data []interface{}
	for _, v := range result {
		item, _ := utils.StructToMap(v)
		item["action_time"] = time.Unix(v.ActionTime, 0).Format("2006-01-02 15:04")
		item["operator"] = userMap[v.OperatorId]
		data = append(data, item)
	}
	return data, nil
}

func (s *OperLoggerService) List(input *dto.OperLoggerListRequest) (interface{}, error) {
	result, total, err := s.ugcOperLoggerRepo.List(input.Page, input.PageSize)
	if err != nil {
		return nil, err
	}
	if len(result) == 0 {
		return nil, nil
	}
	var userIdList []int64
	for _, v := range result {
		userIdList = append(userIdList, v.OperatorId)
	}
	userMap, _ := s.ugcUserRepo.GetUserByIdListMap(userIdList)
	var data []interface{}
	for _, v := range result {
		item, _ := utils.StructToMap(v)
		item["action_time"] = time.Unix(v.ActionTime, 0).Format("2006-01-02 15:04")
		item["operator"] = userMap[v.OperatorId]
		switch v.BusinessType {
		case "ugc_categories":
			item["business"] = "Category"
		case "ugc_user":
			item["business"] = "User"
		case "ugc_questions":
			item["business"] = "Content"
		case "ugc_feedback":
			item["business"] = "Feedback"
		case "ugc_admin_role":
			item["business"] = "Role"
		default:
			item["business"] = "Other"
		}
		data = append(data, item)
	}
	m := make(map[string]interface{})
	m["list"] = data
	m["total"] = total
	return m, nil
}
