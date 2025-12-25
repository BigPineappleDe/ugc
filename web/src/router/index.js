/**
 *
 *  User: xuqing
 *  Date: 22:25
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import {createRouter, createWebHistory} from 'vue-router'

import {useUserStoreHook} from "@/stores/modules/user.js"
import {useSysStoreHook} from "@/stores/modules/sys.js"
import errorRouterList from "./error/index.js"

const modules = import.meta.glob("@/**/*.vue")

const env = import.meta.env

const project_model = env.VITE_APP_PROJECT_ROLE

let routerModel = null

if (project_model === "admin") {
    routerModel = await import("./admin/index.js")
} else {
    routerModel = await import("./index/index.js")
}
const routerList = routerModel.default

const routes = [...routerList, ...errorRouterList]

const r = createRouter({
    history: createWebHistory(),
    routes: routes
})

// 路由守卫
r.beforeEach((to, from, next) => {
    const userStore = useUserStoreHook()
    const sysStore = useSysStoreHook()
    // 检查路由是否匹配
    const routeExists = r.resolve(to).matched.length > 0
    // 判断下是不是有token存在
    if (userStore.token) {
        // 判断是否前往登录页
        if (to.name && (to.name.includes("Login") || to.name === 'Register')) {
            next('/')
            return
        }
        //管理端的验证
        if (project_model==='admin') {
            try {
                //打开初始化
                sysStore.setInit(true)
                const adminRouterList = userStore.adminRouterList
                r.addRoute({
                    path: "/",
                    name: "Index",
                    component: () => import('@/views/admin/index.vue'),
                    redirect: adminRouterList[0]?.path,
                })
                // 加载子路由
                loadAdminRouter(adminRouterList, "Index")
                //完成加载
                sysStore.setIsAdmin(true)
            }catch (e){
                console.error('Failed to load admin routes:', e)
                next('/404')
                return
            }finally {
                //初始化结束
                sysStore.setInit(false)
            }

            // 重新检查路由是否存在
            const newRouteExists = r.resolve(to).matched.length > 0
            if (!newRouteExists) {
                next('/404') // 跳转到通用 404 页面
                return
            }
        }
    }
    if (!routeExists) {
        if (project_model==='admin'){
            next('/login')
        }else{
            next('/404')
        }
        return
    }

    next()
})


function loadAdminRouter(list, parentName) {
    list.forEach(item => {
        let rout = item
        if (item.dir) rout.component = modules[`/src${item.dir}`]
        r.addRoute(parentName, rout)
        if (item.children) {
            loadAdminRouter(item.children, item.name)
        }
    })
}

export const router = r

export function setupRouter(app) {
    app.use(router)
}
