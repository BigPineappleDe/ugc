/**
 *
 *  User: xuqing
 *  Date: 22:09
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const noticeAPI = {
    list(params = {}) {
        return apiClient.post("/notice/list.json", params)
    },
    remove(){
        return apiClient.post("/notice/remove.json")
    },
    allRead(){
        return apiClient.post("/notice/allRead.json")
    }
}