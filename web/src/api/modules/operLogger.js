/**
 *
 *  User: xuqing
 *  Date: 20:02
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const operLoggerAPI = {
    get(business_type, business_id) {
        return apiClient.post("/operLogger/get.json", {business_type, business_id})
    },
    list(page,page_size){
        return apiClient.post("/operLogger/list.json", {page,page_size})
    }
}