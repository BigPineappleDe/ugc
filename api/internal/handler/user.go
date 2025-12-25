package handler

import (
	"ugc/api/internal/dto"
	"ugc/api/internal/middleware"
	"ugc/api/internal/pkg/response"
	"ugc/api/internal/pkg/validate"
	"ugc/api/internal/service"

	"github.com/gin-gonic/gin"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/7/28 22:29
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

// RegisterUserRoutes 注册路由
func RegisterUserRoutes(r *gin.Engine) {
	u := NewUserHandler()
	ur := r.Group("user")
	{
		ur.POST("/login.json", u.Login)
		ur.POST("/captchaLogin.json", u.CaptchaLogin)
		ur.POST("/glogin.json", u.GoogleLogin)
		ur.POST("/info.json", u.UserInfo)
		ur.POST("/register.json", u.Register)
		ur.POST("/captcha.json", u.SendCaptcha)
		ur.POST("/bindCategories.json", u.BindCategories)
		ur.POST("/checkEmail.json", u.CheckEmail)
		ur.POST("/update.json", u.UpdateUserInfo)
		ur.POST("/subscribes.json", u.GetSubscribeList)
		ur.POST("/list.json", u.GetUserList)
		ur.POST("/updateTmpl.json", u.EditTmpl)

		aur := ur.Group("/admin")
		aur.Use(middleware.AdminHandler())
		{
			aur.POST("/editStatus.json", u.ChangeUserStatus)
			aur.POST("/changePassword.json", u.ChangeUserPassword)
		}

	}
}

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{
		userService: service.NewUserService(),
	}
}

// Login 登录
func (h *UserHandler) Login(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserLoginRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.userService.Login(input.Account, input.Password)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

// UserInfo 获取用户的基础信息(任意访问版)
func (h *UserHandler) UserInfo(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserInfoRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.userService.GetUserInfo(input.UserId)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

func (h *UserHandler) GoogleLogin(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserGoogleLoginRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.userService.GoogleLogin(input.TokenCode)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

func (h *UserHandler) Register(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserRegisterRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.userService.Register(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

func (h *UserHandler) SendCaptcha(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserSendCaptchaRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	if err := h.userService.SendCaptcha(input.Email); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *UserHandler) BindCategories(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserBindCategoryRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.userService.BindCategories(userId, input.Categories); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

func (h *UserHandler) CaptchaLogin(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserCaptchaLoginRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.userService.CaptchaLogin(input.Email, input.Captcha)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
	return
}

func (h *UserHandler) CheckEmail(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserCheckEmailRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	b, err := h.userService.CheckEmail(input.Email)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, b)
}

func (h *UserHandler) UpdateUserInfo(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserUpdateInfoRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.userService.UpdateUserInfo(userId, input); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

func (h *UserHandler) GetSubscribeList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserGetSubscribeListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.userService.GetSubscribeList(input.UserId, input.Page, input.PageSize)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *UserHandler) GetUserList(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserGetListRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	result, err := h.userService.GetUserList(input)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, result)
}

func (h *UserHandler) ChangeUserStatus(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserAdminStatusRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.userService.ChangeUserStatus(userId, input.UserId, input.Type, input.LiftinAt); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
}

func (h *UserHandler) ChangeUserPassword(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserAdminChangePasswordRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.userService.ChangeUserPassword(userId, input.Password); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}

func (h *UserHandler) EditTmpl(c *gin.Context) {
	input, err := validate.ParseAndValidate[dto.UserEditTmplRequest](c)
	if err != nil {
		response.Error(c, err.Error())
		return
	}
	userId := c.GetInt64("user_id")
	if err := h.userService.EditTmpl(userId, input.Tmpl); err != nil {
		response.Error(c, err.Error())
		return
	}
	response.Success(c, nil)
	return
}
