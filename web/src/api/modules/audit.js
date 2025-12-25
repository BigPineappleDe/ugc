/**
 *
 *  User: xuqing
 *  Date: 14:25
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const auditAPI = {
    getList(params) {
        return apiClient.post("/audit/getList.json", params)
    },
    submit(params) {
        return apiClient.post("/audit/submit.json", params)
    },
    add(business_id, business_type, comment) {
        return apiClient.post("/audit/add.json", {business_id, business_type, comment})
    },
    getBusiness(business_id, business_type){
        return apiClient.post("/audit/getBusiness.json", {business_id, business_type})
    }
}