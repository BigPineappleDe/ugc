package service

import (
	"fmt"
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/repository"
)

/**
 *
 *  User: System
 *  Date: 2025-08-21 22:39:53
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type CategoryService struct {
	ugcCategoriesRepo repository.UgcCategoriesRepository
	ugcUserRepo       repository.UgcUserRepository
	operLoggerRepo    repository.UgcOperLoggerRepository
}

func NewCategoryService() *CategoryService {
	return &CategoryService{
		ugcCategoriesRepo: repository.NewUgcCategoriesRepository(), // 初始化仓库
		ugcUserRepo:       repository.NewUgcUserRepository(),
		operLoggerRepo:    repository.NewUgcOperLoggerRepository(),
	}
}

// Add 添加分类
func (s *CategoryService) Add(userID int64, result dto.CategoryAddRequest) error {
	id, err := s.ugcCategoriesRepo.Add(repository.UgcCategories{
		CategoryName: result.CategoryName,
		CategoryDesc: result.CategoryDesc,
		IsDisplay:    result.IsDisplay,
		Sort:         0,
		Deleted:      0,
		DeletedAt:    0,
		UpdatedAt:    time.Now().Unix(),
		CreatedAt:    time.Now().Unix(),
	})
	if err == nil {
		go func() {
			action := "add"
			desc := "add Category"
			s.operLoggerRepo.Add(userID, id, "ugc_categories", &action, &desc)
		}()
	}
	return err
}

// Get 获取分类
func (s *CategoryService) Get(userID int64, input *dto.CategoryGetRequest) (interface{}, error) {
	isAdmin := false
	if userID > 0 {
		user, err := s.ugcUserRepo.GetUserById(userID)
		if err != nil {
			return nil, err
		}

		if user.UserId > 0 && user.Role != 0 {
			isAdmin = true
		}
	}
	result, err := s.ugcCategoriesRepo.GetList(isAdmin, input.IsClient == 1, input.CategoryId, input.CategoryName)
	if err != nil {
		logger.Log.Error(fmt.Sprintf("GetCategoryList error: %v", err.Error()))
		return nil, fmt.Errorf("GetCategoryList error")
	}
	return result, nil
}

func (s *CategoryService) Edit(userID int64, input dto.CategoryEditRequest) error {
	err := s.ugcCategoriesRepo.Edit(repository.UgcCategories{
		CategoryId:   input.CategoryId,
		CategoryName: input.CategoryName,
		CategoryDesc: input.CategoryDesc,
		IsDisplay:    input.IsDisplay,
		Sort:         0,
		UpdatedAt:    time.Now().Unix(),
	})
	if err == nil {
		go func() {
			action := "edit"
			desc := "update Category"
			s.operLoggerRepo.Add(userID, input.CategoryId, "ugc_categories", &action, &desc)
		}()
	}
	return err
}

func (s *CategoryService) Del(userID int64, categoryId int64) error {
	isAdmin := false
	if userID > 0 {
		user, err := s.ugcUserRepo.GetUserById(userID)
		if err != nil {
			return err
		}
		if user.UserId > 0 && user.Role != 0 {
			isAdmin = true
		}
	}
	if !isAdmin {
		return fmt.Errorf("no permissions")
	}
	err := s.ugcCategoriesRepo.Del(categoryId)
	if err == nil {
		go func() {
			action := "del"
			desc := "del Category"
			s.operLoggerRepo.Add(userID, categoryId, "ugc_categories", &action, &desc)
		}()
	}
	return err
}
