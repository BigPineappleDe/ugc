/**
 *
 *  User: xuqing
 *  Date: 23:18
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */
import {nextTick} from "vue";
import {sleep} from "@/utils/base.js";
import {useUserStoreHook} from "@/stores/modules/user.js";
import {reloadAdminRouterList} from "@/utils/router.js"


const userStore = useUserStoreHook()

export async function loginService(data) {
    userStore.setToken(data.jwt)
    userStore.setUser(data.user)
    userStore.setTmpUserInfo(null)
    await sleep(1)
    /*if (route.query && route.query.redirect) {
      router.push(route.query.redirect)
    } else {
      if (result.data.user.role === 0) {
        router.push('/')
      } else {
        router.push('/admin')
      }
    }*/
    if (!data.user.categories || data.user.categories === "") {
        window.location.href = '/bindCategory'
        return
    }
    window.location.href = '/'
}

export async function adminLoginService(data) {
    // 存入缓存
    userStore.setRole(data.role)
    await nextTick()
    //注册路由
    reloadAdminRouterList()
    // 存入缓存
    userStore.setToken(data.jwt)
    userStore.setUser(data.user)
    userStore.setTmpUserInfo(null)
    await sleep(1)
    window.location.href = '/'
}