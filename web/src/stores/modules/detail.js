/**
 *
 *  User: xuqing
 *  Date: 13:29
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */


import {defineStore} from "pinia";
import {store} from "@/stores"

export const useDetailStore = defineStore('"ugc-detail"', {
    state: () => ({
        detailId: undefined,
        categoryId: undefined,
        preview: undefined,
    }),
    actions: {
        setDetailId(id) {
            this.detailId = parseInt(id)
        },
        setCategoryId(id) {
            this.categoryId = parseInt(id)
        },
        setPreview(data) {
            this.preview = data
        }
    },
    persist: {
        enabled: false,
        key: 'ugc-detail',
        storage: localStorage
    }
})

export function useDetailStoreHook() {
    return useDetailStore(store)
}