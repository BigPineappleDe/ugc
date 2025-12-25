/**
 *
 *  User: xuqing
 *  Date: 22:02
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const roleApi = {
    getList() {
        return apiClient.post("/role/get.json")
    },
    add(params = {}) {
        return apiClient.post("/role/add.json", params)
    },
    edit(params = {}) {
        return apiClient.post("/role/edit.json", params)
    }
}