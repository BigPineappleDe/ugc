import {createApp} from 'vue'
import './style.css'
import App from './App.vue'
import {setupRouter} from "@/router/index.js";
import {setupStore} from "@/stores/index.js";
import 'vfonts/Lato.css' //通用字体
import {setupAppleLogin} from "@/utils/apple.js"
import {setupGoogleLogin} from "@/utils/google.js"

const app = createApp(App)

//绑定store
setupStore(app)

setupRouter(app)

setupAppleLogin(app)

setupGoogleLogin(app)

app.mount('#app')
