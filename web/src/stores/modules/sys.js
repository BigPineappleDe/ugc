/**
 *
 *  User: xuqing
 *  Date: 00:11
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 系统模块
 *
 */


import {defineStore} from "pinia";
import {store} from "@/stores"

export const useSysStore = defineStore('"ugc-sys"', {
    state: () => ({
        //是否正在请求
        loading: false,
        //是否加载管理页面
        isAdmin: false,
        //页面初始化状态
        init: false,
        //角标统计
        badge: {},
        //是否移动端
        isMobile: false,
        //主题
        tmpl: {
            bgColor: '#FFFFFF',
            btnColor: '#2EB6B6',
        },
    }),
    actions: {
        setLoading(loading) {
            this.loading = loading
        },
        setIsAdmin(isAdmin) {
            this.isAdmin = isAdmin
        },
        setTmpl(val = undefined) {
            if (val === undefined) {
                this.tmpl = {
                    bgColor: '#FFFFFF',
                    btnColor: '#2EB6B6',
                }
            } else {
                this.tmpl = val
            }
        },
        setInit(status) {
            this.init = status
        },
        setBadge(val) {
            this.badge = val
        },
        setIsMobile(val) {
            this.isMobile = val
        }
    },
})

export function useSysStoreHook() {
    return useSysStore(store)
}