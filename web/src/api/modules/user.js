/**
 *
 *  User: xuqing
 *  Date: 23:34
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 用户业务请求接口
 *
 */

import apiClient from "@/api/index.js";

// 用户业务
export const userAPI = {
    // 邮箱登录接口
    emailToLogin(data) {
        return apiClient.post("/user/login.json", data)
    },
    // 谷歌登录接口
    googleToLogin(param) {
        return apiClient.post("/user/glogin.json", param)
    },

    //获取用户信息
    getUserInfo(userId) {
        return apiClient.post("/user/info.json", {user_id: userId})
    },

    register(data) {
        return apiClient.post("/user/register.json", data)
    },

    captcha(data) {
        return apiClient.post("/user/captcha.json", data)
    },

    bindCategories(data) {
        return apiClient.post("/user/bindCategories.json", data)
    },

    captchaLogin(data) {
        return apiClient.post("/user/captchaLogin.json", data)
    },

    checkEmail(email) {
        return apiClient.post("/user/checkEmail.json", {email})
    },

    editUserInfo(data) {
        return apiClient.post("/user/update.json", data)
    },

    getSubscribeList(user_id, page, page_size) {
        return apiClient.post("/user/subscribes.json", {user_id, page, page_size})
    },

    getUserList(params) {
        return apiClient.post("/user/list.json", params)
    },

    editStatus(user_id, type, liftin_at = undefined) {
        return apiClient.post("/user/admin/editStatus.json", {user_id, type, liftin_at})
    },
    editTheme(tmpl) {
        return apiClient.post("/user/updateTmpl.json", {tmpl})
    },
}

export const userAdminAPI = {
    login(loginForm) {
        return apiClient.post("/user/login.json", loginForm)
    },
    changePassword(password) {
        return apiClient.post("/user/admin/changePassword.json", {password})
    }
}