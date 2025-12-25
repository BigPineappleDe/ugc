<!--
User: xuqing
Date: 10:28
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import {nextTick} from "vue"
import {useRouter} from "vue-router"
import {useSysStoreHook} from "@/stores/modules/sys.js";
import EmailIconSVG from "@/assets/icons/email.svg"
import GoogleIconSVG from "@/assets/icons/google.svg"
import AppleIconSVG from "@/assets/icons/apple.svg"
import {useMessage} from "naive-ui"
import {googleAsyncLogin} from "@/utils/google.js"
import {userAPI} from "@/api/modules/user.js"
import {useUserStoreHook} from "@/stores/modules/user.js"
import {loginService} from "./login.js"

const message = useMessage()

const sysStore = useSysStoreHook()
const router = useRouter()
const userStore = useUserStoreHook()

const handleApple = () => {
  message.warning("Apple login is not supported yet")
}

const handleGoogle = async () => {
  try {
    const result = await googleAsyncLogin()
    const {data} = await userAPI.googleToLogin({token_code: result.access_token})
    if (data.jwt && data.user) {
      await loginService(data)
    } else {
      userStore.setTmpUserInfo(data)
      await nextTick()
      router.push("/register?t=google")
    }
  } catch (e) {
    console.log(e)
  }
}

const platformLogin = async (data) => {
  console.log(data)
}

</script>

<template>
  <div class="login-main">
    <n-spin :show="sysStore.loading">
      <div class="content-wrapper">
        <div class="login-title">Welcome to Origin Club</div>
        <div class="login-form">
          <div class="login-form-title">Welcome Back.</div>
          <div class="login-form-tips">
            Don't have an account? <span class="login-form-create" @click="router.push('/login/join')">Create account</span>
          </div>
          <div class="login-form-target">
            <div class="login-form-target-item" @click="handleGoogle">
              <GoogleIconSVG/>
              <div>Sign up with Google</div>
            </div>
            <div class="login-form-target-item" @click="handleApple">
              <AppleIconSVG/>
              <div>Sign up with Apple</div>
            </div>
            <div class="login-form-target-item" @click="router.push('/login/email')">
              <EmailIconSVG/>
              <div>Sign up with Email</div>
            </div>
          </div>
          <div class="login-form-footer">Logging in represents reading and agreeing to the <u>User Privacy Policy</u>
          </div>
        </div>
      </div>
    </n-spin>
  </div>
</template>

<style scoped>
.login-main {
  display: flex;
  width: 100%;
  height: 100%;
  justify-content: center;
  align-items: center;
}

.content-wrapper {
  display: flex;
  flex-direction: column;
  align-items: center;
}

/* 确保标题和表单可以自适应内容 */
.login-title,
.login-form {
  flex-shrink: 0;
}

.login-title {
  font-family: var(--font-family-btn), serif;
  font-weight: 600;
  font-size: 60px;
  color: #FFFFFF;
  line-height: 126px;
  text-align: left;
  font-style: normal;
}

.login-form {
  position: relative;
  overflow: hidden;
  padding: 50px 45px 60px 45px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  border-radius: 32px;
  color: #fff;
  background-color: rgba(255, 255, 255, 0.08); /* 极低的透明度，更像玻璃 */
  backdrop-filter: blur(12px) saturate(150%);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.2), /* 内部亮边框 */ 0 8px 16px rgba(0, 0, 0, 0.2); /* 外部柔和阴影 */
}

.login-form::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  pointer-events: none;
  border-radius: 32px;
  background: linear-gradient(
      135deg,
      rgba(255, 255, 255, 0.3) 0%,
      rgba(255, 255, 255, 0) 50%
  );
}

.login-form-title, .login-form-tips, .login-form-footer {
  width: 100%;
}

.login-form-title {
  font-family: var(--font-family-btn), serif;
  font-weight: 500;
  font-size: 38px;
  color: #FFFFFF;
  line-height: 33px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.login-form-create, .login-form-tips {
  font-family: var(--font-family-btn), serif;
  font-weight: 500;
  font-size: 16px;
  color: #FFFFFF;
  line-height: 22px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.login-form-tips {
  margin: 20px 0;
}

.login-form-create {
  border-bottom: 1px solid #fff;
  padding-bottom: 3px;
}

.login-form-footer {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: rgba(255, 255, 255, 0.83);
  line-height: 22px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  margin-top: 38px;
}

.login-form-target {
  width: 100%;
  margin-top: 10px;
  display: flex;
  flex-direction: column;
  gap: 38px;
}

.login-form-target-item {
  height: 78px;
  cursor: pointer;
  padding-left: 30px;

  position: relative;
  overflow: hidden;
  display: flex;
  flex-direction: row;
  align-items: center;
  justify-content: flex-start;
  gap: 36px;
  border-radius: 50px;
  color: #fff;
  background-color: rgba(255, 255, 255, 0.08); /* 极低的透明度，更像玻璃 */
  backdrop-filter: blur(12px) saturate(150%);
  box-shadow: inset 0 0 0 1px rgba(255, 255, 255, 0.2), /* 内部亮边框 */ 0 8px 16px rgba(0, 0, 0, 0.2); /* 外部柔和阴影 */

  font-family: var(--font-family-btn), serif;
  font-weight: 500;
  font-size: 20px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.login-form-target-item > div {
  font-family: var(--font-family-btn), serif;
}

.login-form-target-item::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  pointer-events: none;
  border-radius: 50px;
  background: linear-gradient(
      135deg,
      rgba(255, 255, 255, 0.3) 0%,
      rgba(255, 255, 255, 0) 50%
  );
}

.login-form-create {
  cursor: pointer;
}

@media (max-width: 1000px) {
  .login-title {
    font-size: 30px;
    line-height: 63px;
  }

  .login-form {
    margin: 0 10px;
    padding: 25px 15px 30px 15px;
    border-radius: 16px;
  }

  .login-form::after {
    border-radius: 16px;
  }

  .login-form-title {
    font-size: 20px;
  }

  .login-form-tips {
    font-size: 12px;
    margin: 10px 0;
  }

  .login-form-footer {
    font-size: 12px;
    margin-top: 19px;
  }

  .login-form-target {
    gap: 20px;
  }

  .login-form-target-item {
    height: 60px;
    padding-left: 15px;
    gap: 15px;
    font-size: 14px;
  }

}


</style>