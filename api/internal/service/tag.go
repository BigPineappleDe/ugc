package service

import (
	"fmt"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-09-16 00:38:19
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type TagService struct {
	ugcTagsRepo          repository.UgcTagsRepository
	ugcSubscribeUserRepo repository.UgcSubscribeUserRepository
}

func NewTagService() *TagService {
	return &TagService{
		ugcTagsRepo:          repository.NewUgcTagsRepository(), // 初始化仓库
		ugcSubscribeUserRepo: repository.NewUgcSubscribeUserRepository(),
	}
}

// GetTopUserList 获取主要贡献者
func (s *TagService) GetTopUserList(userId int64, tagId int64) (interface{}, error) {
	result, err := s.ugcTagsRepo.GetMainContributors(tagId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get top user list: %s", err.Error()))
		return nil, fmt.Errorf("get top user list failed")
	}
	if result == nil || len(result) == 0 {
		return nil, nil
	}
	if userId == 0 {
		return result, nil
	}
	var userIdList []int64
	for _, v := range result {
		userIdList = append(userIdList, v.UserId)
	}
	realUserIdMap, err := s.ugcSubscribeUserRepo.GetListMap(userId, userIdList)

	if err != nil {
		logger.Log.Error(fmt.Sprintf("get top user list: %s", err.Error()))
		return nil, fmt.Errorf("get top user list failed")
	}
	var data []interface{}
	for _, v := range result {
		item, _ := utils.StructToMap(v)
		item["subscribe"] = 0
		if realUserIdMap != nil && realUserIdMap[v.UserId] == true {
			item["subscribe"] = 1
		}
		data = append(data, item)
	}
	return data, nil
}

func (s *TagService) GetSameList(tagId int64) (interface{}, error) {
	list, err := s.ugcTagsRepo.GetSameList(tagId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get same list: :%s", err.Error()))
		return nil, fmt.Errorf("get same list failed")
	}
	return list, nil
}

func (s *TagService) Get(input *dto.TagGetRequest) (interface{}, error) {
	tag, err := s.ugcTagsRepo.SearchTagInfo(input.TagId, input.TagName)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get tag: :%s", err.Error()))
		return nil, fmt.Errorf("get tag failed")
	}
	return tag, nil
}

func (s *TagService) GetTagCount(tagId int64) (interface{}, error) {
	viewCount, err := s.ugcTagsRepo.GetQuestionCount(tagId)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get tag count: :%s", err.Error()))
		return nil, fmt.Errorf("get tag count failed")
	}
	return viewCount, nil
}

func (s *TagService) GetList(input *dto.TagGetListRequest) (interface{}, error) {
	list, err := s.ugcTagsRepo.GetList(input.Page, input.PageSize)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("get tag list: :%s", err.Error()))
		return nil, fmt.Errorf("get tag list failed")
	}
	return list, nil
}
