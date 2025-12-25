/**
 *
 *  User: xuqing
 *  Date: 23:39
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action: 消息
 *
 */

import {defineStore} from "pinia";
import {store} from "@/stores"

export const useMsgStore = defineStore('"ugc-msg"', {
    state: () => ({
        show: false,
        tmpSendUserId: undefined,
    }),
    actions: {
        setShow(val, userId = undefined) {
            this.show = val
            if (userId) this.tmpSendUserId = userId
        },
        clearTmp(){
            this.tmpSendUserId = undefined
        }
    },
    persist: {
        enabled: false,
        key: 'ugc-msg',
        storage: localStorage
    }
})

export function useMsgStoreHook() {
    return useMsgStore(store)
}