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
 *  Date: 2025-08-13 11:47:14
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type ugcUserRepository struct {
	db        *sqlx.DB
	tx        *sqlx.Tx
	tableName string
}

func NewUgcUserRepository() UgcUserRepository {
	return &ugcUserRepository{
		db:        db.GetDB("ugc"),
		tableName: tables.UgcUser,
	}
}

func NewUgcUserRepositoryTx(tx *sqlx.Tx) UgcUserRepository {
	return &ugcUserRepository{
		tx:        tx,
		tableName: tables.UgcUser,
	}
}

// GetUserByAccount 通过账号获取用户信息
func (r *ugcUserRepository) GetUserByAccount(account string) (*UgcUser, error) {
	var user UgcUser
	query := fmt.Sprintf("select * from `%s` where (email=? or username=? or account=?) and verified_status=1", r.tableName)
	if err := r.db.Get(&user, query, account, account, account); err != nil {
		return nil, err
	}
	return &user, nil
}

func (r *ugcUserRepository) GetUserById(userId int64) (*UgcUser, error) {
	var user UgcUser
	query := fmt.Sprintf("select * from `%s` where user_id=?", r.tableName)
	if err := r.db.Get(&user, query, userId); err != nil {
		return nil, err
	}
	return &user, nil
}
func (r *ugcUserRepository) GetUserByIdListMap(userId []int64) (map[int64]*UgcUser, error) {
	query, args, err := sqlx.In(
		fmt.Sprintf("select * from `%s` where user_id in (?)", r.tableName),
		userId,
	)
	if err != nil {
		return nil, err
	}
	query = r.db.Rebind(query)
	var users []*UgcUser
	if err := r.db.Select(&users, query, args...); err != nil {
		return nil, err
	}
	m := make(map[int64]*UgcUser)
	for _, user := range users {
		m[user.UserId] = user
	}
	return m, nil
}
func (r *ugcUserRepository) GetUserByIdList(userId []int64) ([]*UgcUser, error) {
	query, args, err := sqlx.In(
		fmt.Sprintf("select * from `%s` where user_id in (?)", r.tableName),
		userId,
	)
	if err != nil {
		return nil, err
	}
	query = r.db.Rebind(query)
	var users []*UgcUser
	if err := r.db.Select(&users, query, args...); err != nil {
		return nil, err
	}
	return users, nil
}

func (r *ugcUserRepository) AddUser(params UgcUser) (int64, error) {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if r.tx != nil {
		dbExecutor = r.tx
	} else {
		dbExecutor = r.db
	}
	queryStr := fmt.Sprintf("insert into `%s` (account,username,nickname,email,password_hash,salt,created_at,avatar_url,last_login_at,status,verified_status,school) values (?,?,?,?,?,?,?,?,?,?,?,?)", r.tableName)
	user, err := dbExecutor.Exec(queryStr, params.Account, params.Username, params.Nickname, params.Email, params.PasswordHash, params.Salt, params.CreatedAt, params.AvatarUrl, params.LastLoginAt, params.Status, params.VerifiedStatus, params.School)
	if err != nil {
		return 0, err
	}
	id, err := user.LastInsertId()
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (r *ugcUserRepository) EditUser(params UgcUser) error {
	// 确认使用的数据库连接
	var dbExecutor sqlx.Ext
	if r.tx != nil {
		dbExecutor = r.tx
	} else {
		dbExecutor = r.db
	}
	queryStr := fmt.Sprintf("update `%s` set ", r.tableName)
	var vars []interface{}
	if params.AvatarUrl != nil {
		queryStr += " avatar_url=?,"
		vars = append(vars, params.AvatarUrl)
	}
	if params.BgUrl != nil {
		queryStr += " bg_url=?,"
		vars = append(vars, params.BgUrl)
	}
	if params.LastLoginAt != 0 {
		queryStr += " last_login_at=?,"
		vars = append(vars, params.LastLoginAt)
	}
	if params.Categories != nil {
		queryStr += " categories=?,"
		vars = append(vars, params.Categories)
	}
	if params.Username != "" {
		queryStr += " nickname=?,"
		vars = append(vars, params.Username)
	}
	if params.Biography != nil {
		queryStr += " biography=?,"
		vars = append(vars, params.Biography)
	}
	// 删除掉最后一位逗号
	queryStr = queryStr[:len(queryStr)-1]

	queryStr += " where user_id  = ? "
	vars = append(vars, params.UserId)
	_, err := dbExecutor.Exec(queryStr, vars...)
	if err != nil {
		return err
	}
	return nil
}

func (r *ugcUserRepository) GetUserByEmail(email string) (*UgcUser, error) {
	var user UgcUser
	query := fmt.Sprintf("select * from `%s` where email=?", r.tableName)
	if err := r.db.Get(&user, query, email); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *ugcUserRepository) CloseUser(userId int64) error {
	var dbExecutor sqlx.Ext
	if r.tx != nil {
		dbExecutor = r.tx
	} else {
		dbExecutor = r.db
	}
	query := fmt.Sprintf("update `%s` set status=0 where user_id=?", r.tableName)
	_, err := dbExecutor.Exec(query, userId)
	return err
}

func (r *ugcUserRepository) GetSubscribeList(userId int64, page, pageSize int) ([]*UgcUser, error) {
	var users []*UgcUser
	query := fmt.Sprintf("select * from `%s` where user_id in (select subscribed from `%s` where subscriber=?) limit ?,?", tables.UgcUser, tables.UgcSubscribeUser)
	err := r.db.Select(&users, query, userId, (page-1)*pageSize, pageSize)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return users, nil
}

func (r *ugcUserRepository) GetUserList(username string, isAdmin, page, pageSize int) ([]*UgcUser, int, error) {
	likeSearchUsername := "%" + username + "%"
	var users []*UgcUser
	query := fmt.Sprintf("select * from `%s` where CONCAT_WS(' ', username, account, nickname, email, school) like ? ", r.tableName)
	if isAdmin == 0 {
		query += " and status = 1 "
	}
	var count int
	if err := r.db.Get(&count, fmt.Sprintf("select count(*) from (%s) as t", query), likeSearchUsername); err != nil {
		return nil, 0, err
	}
	query += "  limit ?,? "
	if err := r.db.Select(&users, query, likeSearchUsername, (page-1)*pageSize, pageSize); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, nil
		}
		return nil, 0, err
	}
	return users, count, nil
}

func (r *ugcUserRepository) EditUserStatus(userId int64, str string) error {
	var dbExecutor sqlx.Ext
	if r.tx != nil {
		dbExecutor = r.tx
	} else {
		dbExecutor = r.db
	}
	quertStr := fmt.Sprintf("update `%s` set %s where user_id=?", r.tableName, str)
	_, err := dbExecutor.Exec(quertStr, userId)
	return err
}

func (r *ugcUserRepository) ChangeUserPassword(userId int64, password string) error {
	var dbExecutor sqlx.Ext
	if r.tx != nil {
		dbExecutor = r.tx
	} else {
		dbExecutor = r.db
	}
	queryStr := fmt.Sprintf("update `%s` set password_hash=? where user_id=?", r.tableName)
	_, err := dbExecutor.Exec(queryStr, password, userId)
	return err
}

func (r *ugcUserRepository) EditUserRole(roleId int64, userIds []int64) error {
	if r.tx == nil {
		return fmt.Errorf("tx is nil")
	}
	// 先把角色下的用户全部初始化 role = 0 role_id = 0
	queryStr := fmt.Sprintf("update `%s` set role=0,role_id=0 where role_id=?", r.tableName)
	_, err := r.tx.Exec(queryStr, roleId)
	if err != nil {
		return err
	}
	if len(userIds) > 0 {
		// 批量更新角色
		queryStr = fmt.Sprintf("update `%s` set role=1,role_id=? where user_id in (?)", r.tableName)
		query, args, err := sqlx.In(queryStr, roleId, userIds)
		if err != nil {
			return err
		}
		_, err = r.tx.Exec(query, args...)
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *ugcUserRepository) GetRoleByUserListMap(roleIds []int64) (map[int64][]UgcUser, error) {
	var users []*UgcUser
	query := fmt.Sprintf("select * from `%s` where role_id in (?)", r.tableName)
	query, args, err := sqlx.In(query, roleIds)
	if err != nil {
		return nil, err
	}
	if err := r.db.Select(&users, query, args...); err != nil {
		return nil, err
	}
	m := map[int64][]UgcUser{}
	for _, item := range users {
		m[item.RoleId] = append(m[item.RoleId], *item)
	}
	return m, nil
}

func (r *ugcUserRepository) EditUserTmpl(userId int64, templ string) error {
	queryStr := fmt.Sprintf("update `%s` set templ=? where user_id=?", r.tableName)
	fmt.Println(queryStr, templ, userId)
	_, err := r.db.Exec(queryStr, templ, userId)
	return err
}

func (r *ugcUserRepository) UnsealedUser(userId int64) error {
	queryStr := fmt.Sprintf("update `%s` set status=1,forbidden_at=0 where user_id=?", r.tableName)
	_, err := r.db.Exec(queryStr, userId)
	return err
}
