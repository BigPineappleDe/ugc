/**
 *
 *  User: xuqing
 *  Date: 21:32
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import {useUserStoreHook} from "@/stores/modules/user.js"

const userStore = useUserStoreHook()

export function reloadAdminRouterList() {
    const adminModels = import.meta.glob('@/router/admin/model/*.js', {eager: true})
    let routerList = []
    // 判断是否是all
    if (userStore.role.auth_menu === "all") {
        for (const path in adminModels) {
            routerList.push(adminModels[path].default)
        }
    } else {
        const authMenus = userStore.role.auth_menu.split(",")
        for (let i = 0; i < authMenus.length; i++) {
            routerList.push(adminModels[`/src/router/admin/model/${authMenus[i]}.js`].default)
        }
    }
    // routerList里要根据meta.id来排序
    routerList.sort((a, b) => {
        return a.meta.id - b.meta.id
    })
    userStore.setAdminRouterList(routerList)
}