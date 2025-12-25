/**
 *
 *  User: xuqing
 *  Date: 09:57
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import {createPinia} from "pinia"
import piniaPluginPersistedstate from "pinia-plugin-persistedstate"

const store = createPinia()
store.use(piniaPluginPersistedstate)

export function setupStore(app) {
    app.use(store)
}

export {store}
