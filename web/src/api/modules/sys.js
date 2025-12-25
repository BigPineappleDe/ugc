/**
 *
 *  User: xuqing
 *  Date: 16:52
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import apiClient from "@/api/index.js";

export const sysAPI ={
    getDashboard(){
        return apiClient.post('/sysCfg/dashboard.json')
    },
    getUserRemind(){
        return apiClient.post('/sysCfg/remind.json')
    }
}