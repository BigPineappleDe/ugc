/**
 *
 *  User: xuqing
 *  Date: 23:32
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */
import {setupRequestInterceptors} from "./request.js";
import {setupResponseInterceptors} from "./response.js";

export function setupInterceptors(instance) {
    setupRequestInterceptors(instance)
    setupResponseInterceptors(instance)
}