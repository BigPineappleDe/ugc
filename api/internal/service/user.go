package service

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"strconv"
	"strings"
	"time"
	"ugc/api/internal/dto"
	"ugc/api/internal/pkg/constant"
	"ugc/api/internal/pkg/db"
	"ugc/api/internal/pkg/encrypt"
	"ugc/api/internal/pkg/jwt"
	"ugc/api/internal/pkg/logger"
	"ugc/api/internal/pkg/pathutils"
	"ugc/api/internal/pkg/plat"
	"ugc/api/internal/pkg/utils"
	"ugc/api/internal/repository"

	"github.com/jmoiron/sqlx"
)

/**
 *
 *  User: xuqing
 *  Date: 2025/8/9 23:40
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action: 用户业务层
 *
 */

type UserService struct {
	txManager      *db.TransactionManager
	userRepo       repository.UgcUserRepository
	userPlatRepo   repository.UgcUserPlatRepository
	captchaRepo    repository.UgcCaptchaRepository
	fileRepo       repository.UgcFileRepository
	categoryRepo   repository.UgcCategoriesRepository
	roleRepo       repository.UgcAdminRoleRepository
	operLoggerRepo repository.UgcOperLoggerRepository
}

func NewUserService() *UserService {
	return &UserService{
		txManager:      db.NewTransactionManager("ugc"),
		userRepo:       repository.NewUgcUserRepository(), // 初始化用户仓库
		userPlatRepo:   repository.NewUgcUserPlatRepository(),
		captchaRepo:    repository.NewUgcCaptchaRepository(),
		fileRepo:       repository.NewUgcFileRepository(),
		categoryRepo:   repository.NewUgcCategoriesRepository(),
		roleRepo:       repository.NewUgcAdminRoleRepository(),
		operLoggerRepo: repository.NewUgcOperLoggerRepository(),
	}
}

// Login 用户登录
func (s *UserService) Login(account, password string) (interface{}, error) {
	user, err := s.userRepo.GetUserByAccount(account)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("%s is not verified", account)
	}
	// 验证一下密码 传过来的密码已经是md5过的了，所以这里不需要再进行md5了，直接跟系统密码对照一下
	passwordHash := encrypt.GenPassword(password, user.Salt)
	if passwordHash != user.PasswordHash {
		return nil, fmt.Errorf("password is error")
	}
	// 更新一下时间
	err = s.userRepo.EditUser(repository.UgcUser{
		UserId:      user.UserId,
		LastLoginAt: time.Now().Unix(),
	})
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("update user error")
	}
	//生成JWT
	token, err := jwt.GenToken(user.UserId, 24*time.Hour)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("generate token error")
	}
	m := make(map[string]interface{})
	m["jwt"] = fmt.Sprintf("Bearer %s", token)
	m["user"] = user
	if user.RoleId > 0 {
		role, err := s.roleRepo.RoleById(user.RoleId)
		if err != nil {
			logger.Log.Error(err.Error())
			return nil, fmt.Errorf("get user info error")
		}
		m["role"] = role
	}
	return m, nil
}

// GetUserInfo 获取用户信息
func (s *UserService) GetUserInfo(userId int64) (interface{}, error) {
	user, err := s.userRepo.GetUserById(userId)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("get user info error")
	}
	m := make(map[string]interface{})
	m["user"] = user

	if user.Categories != nil {
		categoryMap, err := s.categoryRepo.GetMap()
		if err != nil {
			logger.Log.Error(err.Error())
			return nil, fmt.Errorf("get user info error")
		}
		//分割
		var categories []repository.UgcCategories
		for _, v := range strings.Split(*user.Categories, ",") {
			categoryId := utils.ToInt64(v)
			categories = append(categories, *categoryMap[categoryId])
		}
		m["categories"] = categories
	}

	return m, nil
}

// GoogleLogin 谷歌登录
func (s *UserService) GoogleLogin(tokenCode string) (interface{}, error) {
	data, err := plat.GoogleToken2UserData(tokenCode)
	if err != nil {
		return nil, err
	}
	// 查看用户是否存在指定的账户信息
	plat, err := s.userPlatRepo.Get(data.GoogleUserId, "google")
	if plat == nil {
		// 空的就把信息返回出去
		var params = struct {
			Account    string `json:"account"`
			UserName   string `json:"username"`
			Email      string `json:"email"`
			AvatarURL  string `json:"avatar_url"`
			PlatUserId string `json:"plat_user_id"`
			PlatType   string `json:"plat_type"`
		}{
			Account:    data.Email,
			UserName:   data.UserName,
			Email:      data.Email,
			AvatarURL:  data.Picture,
			PlatUserId: data.GoogleUserId,
			PlatType:   "google",
		}
		return params, nil
	} else {
		// 非空的就把数据库的信息拿出来
		user, err := s.userRepo.GetUserById(plat.UserId)
		if err != nil {
			logger.Log.Error(err.Error())
			return nil, fmt.Errorf("get user info error")
		}
		err = s.userRepo.EditUser(repository.UgcUser{
			UserId:      user.UserId,
			LastLoginAt: time.Now().Unix(),
		})
		if err != nil {
			logger.Log.Error(err.Error())
			return nil, fmt.Errorf("update user error")
		}
		//生成JWT
		token, err := jwt.GenToken(user.UserId, 24*time.Hour)
		if err != nil {
			logger.Log.Error(err.Error())
			return nil, fmt.Errorf("generate token error")
		}
		m := make(map[string]interface{})
		m["jwt"] = fmt.Sprintf("Bearer %s", token)
		m["user"] = user
		if user.RoleId > 0 {
			role, err := s.roleRepo.RoleById(user.RoleId)
			if err != nil {
				logger.Log.Error(err.Error())
				return nil, fmt.Errorf("get user info error")
			}
			m["role"] = role
		}
		return m, nil
	}
	return nil, nil
}

func (s *UserService) Register(params *dto.UserRegisterRequest) (interface{}, error) {
	salt, err := encrypt.GenRandomStr(6)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("generate salt error")
	}
	user := repository.UgcUser{
		Account:        params.Email,
		Email:          params.Email,
		Username:       params.UserName,
		Nickname:       params.UserName,
		Salt:           salt,
		School:         &params.School,
		CreatedAt:      time.Now().Unix(),
		LastLoginAt:    time.Now().Unix(),
		AvatarUrl:      nil,
		VerifiedStatus: 1,
		Status:         1,
		PasswordHash:   "default",
	}
	//先判断下有没有这个账号
	data, _ := s.userRepo.GetUserByAccount(user.Account)
	if data != nil {
		return nil, fmt.Errorf("account is exist")
	}
	// 验证码的方式
	if params.Captcha == "" {
		return nil, fmt.Errorf("captcha is empty")
	}
	code, err := s.captchaRepo.Get(user.Email, params.Captcha)
	if err != nil {
		return nil, fmt.Errorf("captcha is error")
	}
	// 验证码过期
	if (time.Now().Unix() - code.CreatedAt) > 60*10 {
		return nil, fmt.Errorf("captcha is timeout")
	}
	// 验证码正确
	err = s.txManager.WithinTransaction(func(tx *sqlx.Tx) error {
		userRepoTx := repository.NewUgcUserRepositoryTx(tx)
		// 写入数据库
		userID, err := userRepoTx.AddUser(user)
		if err != nil {
			logger.Log.Error(err.Error())
			return fmt.Errorf("add user error")
		}
		// 如果是平台账号，也写入
		if params.PlatUserId != "" {
			userPlatRepoTx := repository.NewUgcUserPlatRepositoryTx(tx)
			err := userPlatRepoTx.Add(repository.UgcUserPlat{
				PlatUserId: params.PlatUserId,
				PlatType:   params.PlatType,
				UserId:     userID,
			})
			if err != nil {
				logger.Log.Error(err.Error())
				return fmt.Errorf("add plat user error")
			}
		}
		// 开一个事物，把账号录入数据库先
		if params.AvatarURL != "" {
			//把远程的图片转成文件
			blob, filesize, err := utils.GetRemoteBlob(params.AvatarURL)
			if err == nil {
				fullPath, err := pathutils.EnsureDirExists(fmt.Sprintf("%s/%s", constant.UploadDIR, time.Now().Format("20060102")))
				if err != nil {
					logger.Log.Error(err.Error())
					return fmt.Errorf("ensure dir error")
				}
				// 文件实际存放路径
				fileRealHashName := fmt.Sprintf("%s.png", encrypt.MD5(salt+user.Account+salt))
				realFilePath := fmt.Sprintf("%s/%s", fullPath, fileRealHashName)
				file := repository.UgcFile{
					FileName:  fileRealHashName,
					FileType:  "local",
					FilePath:  realFilePath,
					MimeType:  "image/png",
					FileSize:  filesize,
					FileHash:  encrypt.MD5(fileRealHashName),
					CreatedBy: userID,
					CreatedAt: time.Now().Unix(),
				}
				_, err = s.fileRepo.AddFile(file)
				if err != nil {
					logger.Log.Error(err.Error())
					return fmt.Errorf("add file error")
				}
				user.AvatarUrl = &file.FileHash
				user.UserId = userID
				user.LastLoginAt = time.Now().Unix()
				if err = userRepoTx.EditUser(user); err != nil {
					logger.Log.Error(err.Error())
					return fmt.Errorf("update user error")
				}
				// 把二进制文件写入到本地
				if err = os.WriteFile(realFilePath, blob, 0644); err != nil {
					logger.Log.Error(err.Error())
					return fmt.Errorf("write file error")
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	//return s.Login(user.Account, params.Password)
	return s.CaptchaLogin(user.Email, params.Captcha)
}

func (s *UserService) SendCaptcha(toEmail string) error {
	//获取8位随机数
	code, _ := encrypt.GenRandomInt(100000, 999999)
	//获取tmpl模版内容
	tmpl, err := template.ParseFiles("template/email/v1.tmpl")
	if err != nil {
		return fmt.Errorf("parse template error")
	}
	data := struct {
		Code string
	}{
		Code: strconv.FormatInt(code, 10),
	}
	var renderedBuffer bytes.Buffer
	if err := tmpl.Execute(&renderedBuffer, data); err != nil {
		logger.Log.Error(err.Error())
		return fmt.Errorf("execute template error")
	}
	if err := plat.GoogleEmailSend(toEmail, fmt.Sprintf("Your login code is %s", data.Code), renderedBuffer.String()); err != nil {
		return err
	}
	/*if err := plat.AwsSendEmail(toEmail, fmt.Sprintf("Your login code is %s", data.Code), renderedBuffer.String()); err != nil {
		return err
	}*/
	//入库
	if err := s.captchaRepo.Add(toEmail, data.Code); err != nil {
		return fmt.Errorf("add captcha error")
	}
	return nil
}

func (s *UserService) BindCategories(userId int64, categoryIds []int64) error {
	str := utils.Int64ToString(categoryIds, ",")
	err := s.userRepo.EditUser(repository.UgcUser{
		UserId:     userId,
		Categories: &str,
	})
	if err != nil {
		logger.Log.Error(err.Error())
		return fmt.Errorf("update user error")
	}
	return nil
}

func (s *UserService) CaptchaLogin(email, captcha string) (interface{}, error) {
	code, err := s.captchaRepo.Get(email, captcha)
	if err != nil {
		return nil, fmt.Errorf("captcha is error")
	}
	// 验证码过期
	if (time.Now().Unix() - code.CreatedAt) > 60*10 {
		return nil, fmt.Errorf("captcha is timeout")
	}
	user, err := s.userRepo.GetUserByAccount(email)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("%s is not verified", email)
	}
	// 更新一下时间
	err = s.userRepo.EditUser(repository.UgcUser{
		UserId:      user.UserId,
		LastLoginAt: time.Now().Unix(),
	})
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("update user error")
	}
	//生成JWT
	token, err := jwt.GenToken(user.UserId, 24*time.Hour)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("generate token error")
	}
	m := make(map[string]interface{})
	m["jwt"] = fmt.Sprintf("Bearer %s", token)
	m["user"] = user
	if user.RoleId > 0 {
		role, err := s.roleRepo.RoleById(user.RoleId)
		if err != nil {
			logger.Log.Error(err.Error())
			return nil, fmt.Errorf("get user info error")
		}
		m["role"] = role
	}
	return m, nil
}

func (s *UserService) CheckEmail(email string) (bool, error) {

	user, err := s.userRepo.GetUserByEmail(email)
	if err != nil {
		logger.Log.Error(err.Error())
		return false, fmt.Errorf("%s is not verified", email)
	}
	if user != nil {
		return true, nil
	}
	return false, nil
}

func (s *UserService) UpdateUserInfo(userId int64, input *dto.UserUpdateInfoRequest) error {
	categories := utils.Int64ToString(input.Categories, ",")
	err := s.userRepo.EditUser(repository.UgcUser{
		UserId:     userId,
		Username:   input.Username,
		Biography:  &input.Biography,
		AvatarUrl:  &input.AvatarUrl,
		BgUrl:      &input.BgUrl,
		Categories: &categories,
	})
	if err != nil {
		logger.Log.Error(err.Error())
		return fmt.Errorf("update user error")
	}
	return nil
}

func (s *UserService) GetSubscribeList(userId int64, page, pageSize int) (interface{}, error) {
	result, err := s.userRepo.GetSubscribeList(userId, page, pageSize)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("get subscribe list error")
	}
	return result, nil
}

func (s *UserService) GetUserList(input *dto.UserGetListRequest) (interface{}, error) {
	result, total, err := s.userRepo.GetUserList(input.Username, input.IsAdmin, input.Page, input.PageSize)
	if err != nil {
		logger.Log.Error(err.Error())
		return nil, fmt.Errorf("get user list error")
	}
	var data []interface{}
	for _, v := range result {
		item, _ := utils.StructToMap(v)
		item["created_at"] = time.Unix(v.CreatedAt, 0).Format("2006-01-02 15:04:05")
		data = append(data, item)
	}
	m := make(map[string]interface{})
	m["list"] = data
	m["count"] = total
	return m, nil
}

func (s *UserService) ChangeUserStatus(operUserId, userId int64, business string, liftinAt int64) error {
	var str string
	var noticeComment string
	// 警告
	if business == "warning" {
		str = "violation_count=violation_count+1"
		noticeComment = "You have been warned."
	}
	if business == "ban" {
		str = fmt.Sprintf("status=0,forbidden_at=%d", liftinAt)
		noticeComment = fmt.Sprintf("Your account has been restricted. The restriction will be automatically lifted on %s.", time.Unix(liftinAt, 0).Format("2006-01-02 15:04:05"))
	}
	if business == "normal" {
		str = "status=1,forbidden_at=0"
	}
	if business == "observer" {
		str = "observer=1"
	}
	if business == "cancel_observer" {
		str = "observer=0"
	}
	err := s.userRepo.EditUserStatus(userId, str)
	if err != nil {
		logger.Log.Error(err.Error())
		return fmt.Errorf("change user status error")
	}
	go func() {
		// 记录操作日志
		// 操作类型
		action := business
		// 描述
		desc := "change user status"
		s.operLoggerRepo.Add(operUserId, userId, "ugc_user", &action, &desc)
		// 通知用户的状态
		if noticeComment != "" {
			noticesService := NewNoticesService()
			m := make(map[string]interface{})
			m["message"] = noticeComment
			if err := noticesService.Add(userId, "report", userId, "report", utils.ToJson(m)); err != nil {
				logger.Log.Error(err.Error())
			}
		}
	}()
	return nil
}

func (s *UserService) ChangeUserPassword(userId int64, password string) error {
	user, err := s.userRepo.GetUserById(userId)
	if err != nil {
		logger.Log.Error(err.Error())
		return fmt.Errorf("get user error")
	}
	// 更换后的密码
	passwordHash := encrypt.GenPassword(password, user.Salt)
	err = s.userRepo.ChangeUserPassword(userId, passwordHash)
	if err != nil {
		logger.Log.Error(err.Error())
		return fmt.Errorf("change user password error")
	}
	return nil
}

func (s *UserService) EditTmpl(userId int64, tmpl string) error {
	if err := s.userRepo.EditUserTmpl(userId, tmpl); err != nil {
		logger.Log.Error(err.Error())
		return fmt.Errorf("edit user tmpl error")
	}
	return nil
}
