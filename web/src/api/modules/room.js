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

export const roomAPI = {
    get(member_id) {
      return apiClient.post("/room/get.json", {member_id})
    },
    list() {
      return apiClient.post("/room/list.json")
    },
}