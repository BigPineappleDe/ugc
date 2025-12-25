package repository

/**
 *
 *  User: System
 *  Date: 2025-10-16 17:48:21
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcAdminRole struct {
	RoleId    int64   `db:"role_id" json:"role_id"`       //角色ID
	RoleName  string  `db:"role_name" json:"role_name"`   //角色名
	RoleDesc  *string `db:"role_desc" json:"role_desc"`   //角色描述
	AuthMenu  string  `db:"auth_menu" json:"auth_menu"`   //授权菜单名(vue)，逗号分隔-&#39;all&#39;代表拥有所有授权
	CreatedBy int64   `db:"created_by" json:"created_by"` //创建人
	CreatedAt int64   `db:"created_at" json:"created_at"` //
	UpdatedAt int64   `db:"updated_at" json:"updated_at"` //
}

// UgcAdminRoleRepository 数据交互接口
type UgcAdminRoleRepository interface {
	RoleById(roleId int64) (*UgcAdminRole, error)
	Get() ([]*UgcAdminRole, error)
	Add(params *UgcAdminRole) (int64, error)
	Edit(params *UgcAdminRole) error
}
