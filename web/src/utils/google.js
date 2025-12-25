/**
 *
 *  User: xuqing
 *  Date: 10:28
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import vue3GoogleLogin, {googleTokenLogin} from 'vue3-google-login'

export function setupGoogleLogin(app) {
    app.use(vue3GoogleLogin, {
        clientId: import.meta.env.VITE_APP_GOOGLE_CLIENT_ID,
    })
}


export async function googleAsyncLogin() {
    return await googleTokenLogin()
}