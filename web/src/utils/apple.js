/**
 *
 *  User: xuqing
 *  Date: 15:30
 *  Email: 544730126@qq.com
 *  Blog: https://blog.fenglide.com.cn/
 *  Project: web
 *  Action:
 *
 */

import AppleLogin from "vue3-apple-login"

export function setupAppleLogin(app) {
    app.use(AppleLogin, {
        clientId: import.meta.env.VITE_APP_APPLE_CLIENT_ID,
    })
}


export const appleConfig = {
    clientId: import.meta.env.VITE_APP_APPLE_CLIENT_ID,
    scope: "name email",
    redirectURI: "http://localhost:10880/auth/callback/apple",
    state: "login",
    nonce: "RANDOM_STRING",
    usePopup: true,
}