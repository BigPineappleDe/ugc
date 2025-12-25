/**
 *
 *  User: xuqing
 *  Date: 14:22
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const messageAPI = {
    get(params = {}) {
        return apiClient.post("/message/get.json", params)
    },
    send(room_id, content) {
        return apiClient.post("/message/send.json", {room_id, content})
    },
    getUnreadCount(room_id) {
        return apiClient.post("/message/getUnreadCount.json", {room_id})
    },
    getLastContent(room_id) {
        return apiClient.post("/message/getLastContent.json", {room_id})
    }
}