/**
 *
 *  User: xuqing
 *  Date: 09:59
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */


import {defineStore} from "pinia";
import {store} from "@/stores"

export const useUserStore = defineStore('"ugc-user"', {
    state: () => ({
        token: null,
        user: null,
        tmpUserInfo: null,
        role: null,
        adminRouterList: [],
    }),
    actions: {
        // 登出
        async logout(redirect = undefined) {
            // 重置state
            this.$reset()
            let url = '/login'
            if (redirect) url += `?redirect=${redirect}`
            window.location.href = url
        },
        // 登录
        setToken(token) {
            this.token = token
        },
        setUser(user) {
            this.user = user
        },
        setTmpUserInfo(user) {
            this.tmpUserInfo = user
        },
        setRole(role) {
            this.role = role
        },
        setAdminRouterList(routerList) {
            this.adminRouterList = routerList
        }
    },
    persist: {
        enabled: true,
        key: 'ugc-user',
        storage: localStorage
    }
})

export function useUserStoreHook() {
    return useUserStore(store)
}