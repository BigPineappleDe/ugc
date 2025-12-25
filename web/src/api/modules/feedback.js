/**
 *
 *  User: xuqing
 *  Date: 12:32
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 反馈业务
 *
 */

import apiClient from "@/api/index.js";

export const feedbackAPI = {
    add(params = {}) {
        return apiClient.post('/feedback/add.json', params)
    }
}

export const feedbackAdminAPI = {
    list(params = {}) {
        return apiClient.post('/feedback/list.json', params)
    },
    editStatus(id,status){
        return apiClient.post('/feedback/editStatus.json', {id,status})
    }
}