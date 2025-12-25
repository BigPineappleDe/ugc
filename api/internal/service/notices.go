package service

import (
	"fmt"
	"slices"
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-09-17 22:05:35
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type NoticesService struct {
	ugcNoticesRepo repository.UgcNoticesRepository
	ugcUserRepo    repository.UgcUserRepository
}

func NewNoticesService() *NoticesService {
	return &NoticesService{
		ugcNoticesRepo: repository.NewUgcNoticesRepository(), // 初始化仓库
		ugcUserRepo:    repository.NewUgcUserRepository(),
	}
}

// GetList 获取列表
func (s *NoticesService) GetList(userId int64, params *dto.NoticesGetListRequest) (interface{}, error) {
	orderStr := "is_read asc,created_at desc"
	whereMap := make(map[string]interface{})
	whereMap["recipient_id = ?"] = userId
	if params.Type != "all" && params.Type != "" {
		whereMap["type = ?"] = params.Type
	}
	list, err := s.ugcNoticesRepo.GetList(whereMap, orderStr, params.Page, params.PageSize)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get notice list: %s", err.Error()))
		return nil, fmt.Errorf("notice query failed")
	}
	if list == nil {
		return nil, nil
	}
	var userIdList []int64
	for _, v := range list {
		if slices.Contains(userIdList, v.RecipientId) {
			continue
		}
		userIdList = append(userIdList, v.RecipientId)
		content, _ := utils.JSONToStruct[map[string]interface{}](*v.Content)
		if content["user_id"] != nil {
			uid := utils.ToInt64(content["user_id"])
			if slices.Contains(userIdList, uid) {
				continue
			}
			userIdList = append(userIdList, uid)
		}
	}
	userMap, err := s.ugcUserRepo.GetUserByIdListMap(userIdList)
	var data []interface{}
	for _, v := range list {
		item, _ := utils.StructToMap(v)
		content, _ := utils.JSONToStruct[map[string]interface{}](*v.Content)
		if content["user_id"] != nil {
			uid := utils.ToInt64(content["user_id"])
			if userMap[uid] != nil {
				content["username"] = userMap[uid].Username
				content["avatar_url"] = userMap[uid].AvatarUrl
			}
		}
		item["content"] = content
		data = append(data, item)
	}
	count, err := s.ugcNoticesRepo.GetCount(whereMap)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get notice list: %s", err.Error()))
		return nil, fmt.Errorf("notice query failed")
	}
	m := make(map[string]interface{})
	m["data"] = data
	m["total"] = count
	return m, nil
}

// Add 添加公告
func (s *NoticesService) Add(userId int64, sourceType string, sourceId int64, noticeType string, content string) error {
	notice := repository.UgcNotices{
		RecipientId: userId,
		Type:        noticeType,
		SourceType:  &sourceType,
		SourceId:    &sourceId,
		Content:     &content,
		IsRead:      0,
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}
	if err := s.ugcNoticesRepo.Add(&notice); err != nil {
		logger.Log.Error(fmt.Sprintf("add notice: %s", err.Error()))
		return fmt.Errorf("add notice failed")
	}
	return nil
}

func (s *NoticesService) Remove(userId int64) error {
	if err := s.ugcNoticesRepo.Del(userId); err != nil {
		logger.Log.Error(fmt.Sprintf("remove notice: %s", err.Error()))
		return fmt.Errorf("remove notice failed")
	}
	return nil
}
func (s *NoticesService) AllRead(userId int64) error {
	if err := s.ugcNoticesRepo.AllRead(userId); err != nil {
		logger.Log.Error(fmt.Sprintf("read notice: %s", err.Error()))
		return fmt.Errorf("read notice failed")
	}
	return nil
}
