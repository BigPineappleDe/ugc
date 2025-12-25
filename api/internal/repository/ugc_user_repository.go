package repository

/**
 *
 *  User: System
 *  Date: 2025-08-13 11:47:14
 *  Email:
 *  Project: ugc
 *  Action:
 *
 */

type UgcUser struct {
	UserId         int64   `db:"user_id" json:"user_id"`                 //用户唯一ID
	Role           int     `db:"role" json:"role"`                       //角色：0-普通；1-管理员
	Account        string  `db:"account" json:"account"`                 //账号
	Username       string  `db:"username" json:"username"`               //用户名
	Nickname       string  `db:"nickname" json:"nickname"`               //昵称
	Email          string  `db:"email" json:"email"`                     //邮箱
	PasswordHash   string  `db:"password_hash" json:"-"`                 //密码
	Salt           string  `db:"salt" json:"-"`                          //盐值，与密码参与计算
	Status         int     `db:"status" json:"status"`                   //状态：0-关闭；1-正常
	ForbiddenAt    int64   `db:"forbidden_at" json:"forbidden_at"`       //封禁截止时间戳
	CreatedAt      int64   `db:"created_at" json:"created_at"`           //注册时间戳
	LastLoginAt    int64   `db:"last_login_at" json:"-"`                 //最后一次登录的时间戳
	Biography      *string `db:"biography" json:"biography"`             //个人简介
	AvatarUrl      *string `db:"avatar_url" json:"avatar_url"`           //头像地址
	BgUrl          *string `db:"bg_url" json:"bg_url"`                   //背景地址
	VerifiedStatus int     `db:"verified_status" json:"verified_status"` //验证状态：0-未验证；1-已验证
	School         *string `db:"school" json:"school"`                   //学校
	Categories     *string `db:"categories" json:"categories"`           //
	RoleId         int64   `db:"role_id" json:"role_id"`                 //角色ID 0-普通用户，1-引用角色表的权限
	ViolationCount int     `db:"violation_count" json:"violation_count"` // 违规次数
	Observer       int     `db:"observer" json:"observer"`               // 观察者标记：0-未标记；1-已标记
	Templ          *string `db:"templ" json:"templ"`                     // 主题模版JSON数据
}

// UgcUserRepository 数据交互接口
type UgcUserRepository interface {
	GetUserByAccount(account string) (*UgcUser, error)
	GetUserById(userId int64) (*UgcUser, error)
	GetUserByIdListMap(userId []int64) (map[int64]*UgcUser, error)
	GetUserByIdList(userId []int64) ([]*UgcUser, error)
	GetUserByEmail(email string) (*UgcUser, error)
	AddUser(params UgcUser) (int64, error)
	EditUser(params UgcUser) error
	CloseUser(userId int64) error
	GetSubscribeList(userId int64, page, pageSize int) ([]*UgcUser, error)
	GetUserList(username string, isAdmin, page, pageSize int) ([]*UgcUser, int, error)
	EditUserStatus(userId int64, str string) error
	ChangeUserPassword(userId int64, password string) error
	EditUserRole(roleId int64, userIds []int64) error
	GetRoleByUserListMap(roleIds []int64) (map[int64][]UgcUser, error)
	EditUserTmpl(userId int64, templ string) error
	UnsealedUser(userId int64) error
}
