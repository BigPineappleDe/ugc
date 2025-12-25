package dto

/**
 *
 *  User: xuqing
 *  Date: 2025/8/11 09:34
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 用户请求结构
 *
 */

// UserLoginRequest 登录验证
type UserLoginRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type UserInfoRequest struct {
	UserId int64 `json:"user_id" binding:"required"`
}

type UserGoogleLoginRequest struct {
	TokenCode string `json:"token_code" binding:"required"`
}

type UserRegisterRequest struct {
	// 如果是注册状态，这些信息就要录入
	PlatUserId string `json:"plat_user_id"`
	PlatType   string `json:"plat_type"`
	UserName   string `json:"username" binding:"required"`
	Email      string `json:"email" binding:"required,email"`
	//Password   string  `json:"password" binding:"required"`
	AvatarURL  string  `json:"avatar_url"`
	School     string  `json:"school"`
	Captcha    string  `json:"captcha"`
	Categories []int64 `json:"categories"`
}

type UserSendCaptchaRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type UserBindCategoryRequest struct {
	Categories []int64 `json:"category_ids" binding:"required"`
}

type UserCaptchaLoginRequest struct {
	Email   string `json:"email" binding:"required,email"`
	Captcha string `json:"captcha" binding:"required"`
}

type UserCheckEmailRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type UserUpdateInfoRequest struct {
	AvatarUrl  string  `json:"avatar_url" binding:"required"`
	BgUrl      string  `json:"bg_url"`
	Username   string  `json:"username" binding:"required"`
	Biography  string  `json:"biography"`
	Categories []int64 `json:"categories"`
}

type UserGetSubscribeListRequest struct {
	UserId   int64 `json:"user_id" binding:"required"`
	Page     int   `json:"page" binding:"required"`
	PageSize int   `json:"page_size" binding:"required"`
}

type UserGetListRequest struct {
	Username string `json:"username"`
	IsAdmin  int    `json:"is_admin"`
	Page     int    `json:"page" binding:"required"`
	PageSize int    `json:"page_size" binding:"required"`
}

type UserAdminStatusRequest struct {
	UserId   int64  `json:"user_id" binding:"required"`
	Type     string `json:"type" binding:"required"`
	LiftinAt int64  `json:"liftin_at"`
}

type UserAdminChangePasswordRequest struct {
	Password string `json:"password" binding:"required"`
}

type UserEditTmplRequest struct {
	Tmpl string `json:"tmpl" binding:"required"`
}
