/**
 *
 *  User: xuqing
 *  Date: 23:25
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: API配置和实例创建
 *
 */

import axios from "axios"
import {setupInterceptors} from "@/api/interceptors/index.js";

const apiClient = axios.create({
    baseURL: import.meta.env.VITE_APP_BASE_API_KEY,
    timeout: 60 * 1000
})

// 设置拦截器
setupInterceptors(apiClient)

export default apiClient