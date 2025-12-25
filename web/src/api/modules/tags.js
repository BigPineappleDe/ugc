/**
 *
 *  User: xuqing
 *  Date: 00:48
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const tagsAPI = {
    getTopUserList(tag_id) {
        return apiClient.post("/tag/user/top.json", {tag_id})
    },
    getSameList(tag_id) {
        return apiClient.post("/tag/same.json", {tag_id})
    },
    get(tag_name) {
        return apiClient.post("/tag/get.json", {tag_name})
    },
    count(tag_id) {
        return apiClient.post("/tag/count.json", {tag_id})
    },
    getTagList(params={}){
        return apiClient.post("/tag/list.json", params)
    }
}