<!--
User: xuqing
Date: 10:03
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action:
 -->

<script setup>
import {ref, reactive, onMounted, onUnmounted} from "vue"
import Button from "@/components/button/Button.vue"
import md5 from "crypto-js/md5.js";
import {userAPI} from "@/api/modules/user.js";
import {useMessage} from "naive-ui"
import {loginService} from "../login.js"

const message = useMessage()

const form = reactive({
  account: undefined,
  password: undefined,
})

const loading = ref(false)

const handleSubmit = async () => {
  if (!form.account || form.account === "") {
    message.error("Email/Name can't be empty")
    return
  }
  if (!form.password || form.password === "") {
    message.error("Password can't be empty")
    return
  }
  loading.value = true
  // 验证通过发起请求
  const loginForm = {
    account: form.account,
    password: md5(form.password).toString()
  }
  try {
    const {data, msg} = await userAPI.emailToLogin(loginForm)
    message.success(msg)
    await loginService(data)
  } catch (e) {
    message.error(e.errMsg)
  } finally {
    loading.value = false
  }
}


onMounted(async () => {
  // console.log(isAcademic('jane.doe@ox.ac.uk')); // true ("ox.ac.uk"是一个已知的学术领域)
  // console.log(isAcademic('user@gmail.com')); // false ("gmail.com"不是学术的)
  //
  // console.log(isUnderTLD('prof@university.edu.ee')); // true ("edu.ee"是已知的学术顶级域名)
  // console.log(isStoplisted('https://mail.america.edu')); // true ("america.edu"被列入停止名单)
  //
  // console.log(findSchoolNames('alice@cs.stanford.edu')); // ["Stanford University"]  返回与主机关联的机构名称（如果没有则为空数组）

})

// 清理事件监听器
onUnmounted(() => {

})

</script>

<template>
  <div class="login-main">
    <n-spin :show="loading">
      <div class="content-wrapper">
        <div class="login-title">Login in to Origin Club</div>
        <div class="login-form">
          <div class="login-form-body">
            <div class="login-form-target">
              <n-input class="login-input" v-model:value="form.account" placeholder="Email/Name*"/>
            </div>
            <div class="login-form-target">
              <n-input class="login-input" v-model:value="form.password" type="password" placeholder="Password*"/>
            </div>
          </div>
          <div class="login-form-footer">
            <Button
                @click="handleSubmit"
                class="login-form-footer-btn"
                background="#fff" color="#000"
                font-size="20px" height="80px">
              Login in
            </Button>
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
  height: 100vh;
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

.login-form-body {
  width: 100%;
  height: 380px;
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
  /*background-color: rgba(255, 255, 255, 0.08);*/ /* 极低的透明度，更像玻璃 */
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

.login-form-footer {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: rgba(255, 255, 255, 0.83);
  line-height: 22px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  width: 100%;
}

.login-form-target {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 38px;
  margin-bottom: 24px;
}

.login-input {
  width: 480px;
  height: 80px;
  font-size: 20px;
  line-height: 80px;
  border-radius: 40px;
  background: rgba(255, 255, 255, 0.32);
  backdrop-filter: blur(10px);
  color: #fff;
}

.login-input:deep(.n-input__input) {
  padding-left: 20px;
  padding-right: 20px;
}

.login-input:deep(.n-input__placeholder) {
  padding-left: 20px;
  padding-right: 20px;
}

.login-input:deep(.n-input__state-border) {
  border: none !important;
  box-shadow: none !important;
}


::v-deep(.login-input.n-input) {
  font-family: var(--font-family-btn), serif !important;
  --n-color: #transparent !important; /* 默认背景 */
  --n-color-focus: #transparent !important; /* 聚焦时背景 */
  --n-text-color: #fff !important; /* 字体颜色 */
  --n-caret-color: #fff !important; /* 光标颜色 */
  --n-placeholder-color: #fff !important; /* 光标颜色 */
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

  .login-input {
    width: 100% !important;
    height: 60px;
    line-height: 60px;
    font-size: 16px;
  }


  .login-form-footer {
    font-size: 12px;
    margin-top: 19px;
  }

  .login-form-target {
    gap: 20px;
  }

  .login-form-footer-btn {
    height: 60px !important;
    line-height: 60px !important;
    font-size: 16px !important;
  }

}

</style>