/**
 *
 *  User: xuqing
 *  Date: 15:49
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const subscribeUserAPI = {
    event(user_id) {
        return apiClient.post("/subscribe/user/event.json", {user_id})
    },
    status(user_id) {
        return apiClient.post("/subscribe/user/status.json", {user_id})
    },
    subscribedCount(user_id) {
        return apiClient.post("/subscribe/user/count.json", {user_id})
    },
}
export const subscribeTagAPI = {
    getUserSubscribeTag(tag_id) {
        return apiClient.post("/subscribe/tag/get.json", {tag_id})
    },
    getUserSubscribeTagList() {
        return apiClient.post("/subscribe/tag/list.json")
    },
    eventUserSubscribeTag(tag_id) {
        return apiClient.post("/subscribe/tag/event.json", {tag_id})
    },
}