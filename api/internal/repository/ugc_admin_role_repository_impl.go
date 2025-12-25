package repository

import (
	"database/sql"
	"errors"
	"fmt"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/tables"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: System
 *  Date: 2025-10-16 17:48:21
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcAdminRoleRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func (u ugcAdminRoleRepository) Get() ([]*UgcAdminRole, error) {
	var roles []*UgcAdminRole
	err := u.db.Select(&roles, fmt.Sprintf("SELECT * FROM %s", u.tableName))
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return roles, err
}

func (u ugcAdminRoleRepository) Add(params *UgcAdminRole) (int64, error) {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	queryStr := fmt.Sprintf("INSERT INTO %s (role_name, role_desc, auth_menu, created_by, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?)", u.tableName)
	q, err := dbExecutor.Exec(queryStr, params.RoleName, params.RoleDesc, params.AuthMenu, params.CreatedBy, params.CreatedAt, params.UpdatedAt)
	if err != nil {
		return 0, err
	}
	id, err := q.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (u ugcAdminRoleRepository) Edit(params *UgcAdminRole) error {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if u.tx != nil {
		dbExecutor = u.tx
	} else {
		dbExecutor = u.db
	}
	queryStr := fmt.Sprintf("UPDATE %s SET role_name = ?, role_desc = ?, auth_menu = ?,  updated_at = ? WHERE role_id = ?", u.tableName)
	_, err := dbExecutor.Exec(queryStr, params.RoleName, params.RoleDesc, params.AuthMenu, params.UpdatedAt, params.RoleId)
	return err
}

func (u ugcAdminRoleRepository) RoleById(roleId int64) (*UgcAdminRole, error) {
	queryStr := fmt.Sprintf("SELECT * FROM %s WHERE role_id = ?", u.tableName)
	var role UgcAdminRole
	err := u.db.Get(&role, queryStr, roleId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &role, nil
}

func NewUgcAdminRoleRepositoryTx(tx *sqlx.Tx) UgcAdminRoleRepository {
	return &ugcAdminRoleRepository{
		tx:        tx,
		tableName: tables.UgcAdminRole,
	}
}

func NewUgcAdminRoleRepository() UgcAdminRoleRepository {
	return &ugcAdminRoleRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcAdminRole,
	}
}
