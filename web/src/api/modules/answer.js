/**
 *
 *  User: xuqing
 *  Date: 21:06
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 回答业务
 *
 */

import apiClient from "@/api/index.js";

export const answerAPI = {
    getList(params = {}) {
        return apiClient.post("/answer/get.json", params)
    },
    add(params = {}) {
        return apiClient.post("/answer/add.json", params)
    },
    like(params = {}) {
        return apiClient.post("/answer/vote/like.json", params)
    }
}