package middleware

/**
 *
 *  User: xuqing
 *  Date: 2025/10/17 02:21
 *  Email: 544730126@qq.com
 *  Project: api
 *  Action:
 *
 */

// WhiteList 白名单
var WhiteList = []string{
	"/user/login.json",
	"/user/glogin.json",
	"/user/captchaLogin.json",
	"/user/checkEmail.json",
	"/user/register.json",
	"/user/captcha.json",
	"/user/info.json",
	"/user/subscribes.json",
	"/user/list.json",
	"/file/get.json",
	"/question/get.json",
	"/question/list.json",
	"/question/events.json",
	"/question/topic.json",
	"/answer/get.json",
	"/tag/user/top.json",
	"/tag/same.json",
	"/tag/get.json",
	"/tag/list.json",
	"/tag/count.json",
	"/subscribe/tag/get.json",
	"/subscribe/tag/list.json",
	"/category/get.json",
	"/subscribe/user/count.json",
}

// UserStatusRouterList 需要验证用户状态的名单
var UserStatusRouterList = []string{
	"/question/add.json", // 发送文章
	"/answer/add.json",   // 发送回复
	"/message/send.json", // 发送私信
}
