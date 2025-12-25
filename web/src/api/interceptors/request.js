/**
 *
 *  User: xuqing
 *  Date: 23:28
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 请求拦截器
 *
 */

import {useUserStoreHook} from "@/stores/modules/user.js"
import {useSysStoreHook} from "@/stores/modules/sys.js"

const userStore = useUserStoreHook()

const sysStore = useSysStoreHook()

export function setupRequestInterceptors(instance) {
    // 请求拦截
    instance.interceptors.request.use(
        (config) => {
            if (config['noLoading'] === undefined || config['noLoading'] !== true) {
                sysStore.setLoading(true)
            }
            // 添加token
            if (userStore.token) config.headers["Authorization"] = userStore.token
            // 其他处理
            return config
        },
        (error) => {
            return Promise.reject(error)
        }
    )
}