/**
 *
 *  User: xuqing
 *  Date: 23:28
 *  Email: 544730126@qq.com
 *  Blog: https:
 *  //blog.fenglide.com.cn/
 *  Project: web
 *  Action: 响应拦截器
 *
 */

import {useSysStoreHook} from "@/stores/modules/sys.js"
import {useUserStoreHook} from "@/stores/modules/user.js"

const sysStore = useSysStoreHook()
const userStore = useUserStoreHook()

export function setupResponseInterceptors(instance) {
    // 响应拦截
    instance.interceptors.response.use(
        async (response) => {
            sysStore.setLoading(false)
            const data = response.data
            if (data.code === 401) {
                await userStore.logout(`${location.pathname}${location.search}`)
                return Promise.reject({
                    errCode: data.code,
                    errMsg: "The session has expired, please log in again!",
                })
            } else if (data.code !== 200) {
                return Promise.reject({
                    errCode: data.code,
                    errMsg: data.msg,
                })
            } else {
                return data
            }
        },
        (error) => {
            sysStore.setLoading(false)
            return Promise.reject(error)
        }
    )
}