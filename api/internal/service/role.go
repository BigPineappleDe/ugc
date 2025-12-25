package service

import (
	"fmt"
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-10-16 21:49:37
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type RoleService struct {
	ugcAdminRoleRepo repository.UgcAdminRoleRepository
	ugcUserRepo      repository.UgcUserRepository
	operLoggerRepo   repository.UgcOperLoggerRepository
}

func NewRoleService() *RoleService {
	return &RoleService{
		ugcAdminRoleRepo: repository.NewUgcAdminRoleRepository(), // 初始化仓库
		ugcUserRepo:      repository.NewUgcUserRepository(),
		operLoggerRepo:   repository.NewUgcOperLoggerRepository(),
	}
}

// Get 获取角色信息
func (s *RoleService) Get(params *dto.RoleGetRequest) (interface{}, error) {
	role, err := s.ugcAdminRoleRepo.Get()
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("get role info error")
	}
	var roleIds []int64
	for i := range role {
		roleIds = append(roleIds, role[i].RoleId)
	}
	listMap, err := s.ugcUserRepo.GetRoleByUserListMap(roleIds)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("get role user list error")
	}
	var data []interface{}
	for _, v := range role {
		item, _ := utils.StructToMap(v)
		if listMap[v.RoleId] != nil {
			item["users"] = listMap[v.RoleId]
		}
		data = append(data, item)
	}
	return data, nil
}

// Add 获取角色信息
func (s *RoleService) Add(userId int64, params *dto.RoleAddRequest) error {
	txManager := db.NewTransactionManager("ugc")
	return txManager.WithinTransaction(func(tx *sqlx.Tx) error {
		adminRoleRepoTx := repository.NewUgcAdminRoleRepositoryTx(tx)
		userRepoTx := repository.NewUgcUserRepositoryTx(tx)
		id, err := adminRoleRepoTx.Add(&repository.UgcAdminRole{
			RoleName:  params.RoleName,
			RoleDesc:  &params.RoleDesc,
			AuthMenu:  params.AuthMenu,
			CreatedBy: userId,
			CreatedAt: time.Now().Unix(),
			UpdatedAt: time.Now().Unix(),
		})
		if err != nil {
			logger.Log.Error(err.Error())
			return fmt.Errorf("add role info error")
		}
		if err := userRepoTx.EditUserRole(id, params.UserIds); err != nil {
			logger.Log.Error(err.Error())
			return fmt.Errorf("edit user role error")
		}
		if err == nil {
			go func() {
				action := "add"
				desc := "add Role"
				s.operLoggerRepo.Add(userId, id, "ugc_admin_role", &action, &desc)
			}()
		}
		return nil
	})
}

// Edit 获取角色信息
func (s *RoleService) Edit(userId int64, params *dto.RoleUpdateRequest) error {
	txManager := db.NewTransactionManager("ugc")
	return txManager.WithinTransaction(func(tx *sqlx.Tx) error {
		adminRoleRepoTx := repository.NewUgcAdminRoleRepositoryTx(tx)
		userRepoTx := repository.NewUgcUserRepositoryTx(tx)
		role := repository.UgcAdminRole{
			RoleId:    params.RoleId,
			RoleName:  params.RoleName,
			RoleDesc:  &params.RoleDesc,
			AuthMenu:  params.AuthMenu,
			UpdatedAt: time.Now().Unix(),
		}
		if err := adminRoleRepoTx.Edit(&role); err != nil {
			logger.Log.Error(err.Error())
			return fmt.Errorf("edit role info error")
		}
		err := userRepoTx.EditUserRole(params.RoleId, params.UserIds)
		if err != nil {
			logger.Log.Error(err.Error())
			return fmt.Errorf("edit user role error")
		}
		if err == nil {
			go func() {
				action := "edit"
				desc := "edit Role"
				s.operLoggerRepo.Add(userId, params.RoleId, "ugc_admin_role", &action, &desc)
			}()
		}
		return nil
	})
}
