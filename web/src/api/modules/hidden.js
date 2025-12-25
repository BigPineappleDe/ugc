/**
 *
 *  User: xuqing
 *  Date: 01:42
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const hiddenAPI = {
    add(business_type,business_id) {
        return apiClient.post("/hidden/add.json", {business_type,business_id})
    },
}