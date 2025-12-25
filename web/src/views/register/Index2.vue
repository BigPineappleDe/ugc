<!--
User: xuqing
Date: 10:03
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, reactive, onMounted, onUnmounted, watch} from "vue"
import {
  findSchoolNames,
} from "is-academic-email"
import {useSysStoreHook} from "@/stores/modules/sys.js";
import Button from "@/components/button/Button.vue"
import {useRoute} from "vue-router"
import {useUserStoreHook} from "@/stores/modules/user.js"
import {useMessage} from "naive-ui"
import md5 from "crypto-js/md5.js";
import {userAPI} from "@/api/modules/user.js"
import {loginService} from "@/views/login/login.js";
import UKSchoolDB from "@/assets/json/uk.json"

const route = useRoute()
const sysStore = useSysStoreHook()
const userStore = useUserStoreHook()
const message = useMessage()

const form = reactive({
  email: undefined,//"lreilly@stanford.edu"
  captcha: undefined,
  username: undefined,
  password: undefined,
  confirm_password: undefined,
  school: undefined
})

const formBodyRef = ref(null)
const showScrollbar = ref(true) // 默认显示滚动条
const thumbHeight = ref(50)
const thumbTop = ref(0)

// 滚动事件处理
const handleScroll = () => {
  const element = formBodyRef.value
  if (element) {
    const {scrollTop, scrollHeight, clientHeight} = element
    // 计算滚动条拇指高度
    const calculatedHeight = Math.max(30, (clientHeight / scrollHeight) * clientHeight)
    thumbHeight.value = calculatedHeight

    // 计算滚动条拇指位置
    const maxScrollTop = scrollHeight - clientHeight
    const maxThumbTop = clientHeight - calculatedHeight
    const thumbPosition = maxScrollTop > 0 ? (scrollTop / maxScrollTop) * maxThumbTop : 0
    thumbTop.value = thumbPosition
  }
}

// 滚动条拖拽处理
const handleThumbMouseDown = (e) => {
  e.preventDefault()
  const startY = e.clientY
  const startTop = thumbTop.value
  const element = formBodyRef.value
  const maxThumbTop = 380 - thumbHeight.value

  const handleMouseMove = (moveEvent) => {
    const deltaY = moveEvent.clientY - startY
    const newThumbTop = Math.max(0, Math.min(startTop + deltaY, maxThumbTop))
    thumbTop.value = newThumbTop

    // 同步更新内容滚动位置
    if (element) {
      const scrollHeight = element.scrollHeight
      const clientHeight = element.clientHeight
      const maxScrollTop = scrollHeight - clientHeight
      const scrollPosition = maxThumbTop > 0 ? (newThumbTop / maxThumbTop) * maxScrollTop : 0
      element.scrollTop = scrollPosition
    }
  }

  const handleMouseUp = () => {
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mouseup', handleMouseUp)
  }

  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', handleMouseUp)
}

// 添加点击滚动条轨道跳转功能
const handleScrollbarClick = (e) => {
  if (e.target.classList.contains('custom-scrollbar')) {
    const element = formBodyRef.value
    if (element) {
      const rect = e.target.getBoundingClientRect()
      const clickY = e.clientY - rect.top
      const scrollPercent = clickY / rect.height
      const maxScrollTop = element.scrollHeight - element.clientHeight
      element.scrollTop = scrollPercent * maxScrollTop
    }
  }
}

const init = () => {
  if (!userStore.tmpUserInfo) return
  form.email = userStore.tmpUserInfo.email
  form.username = userStore.tmpUserInfo.username
}

const handleSubmit = async () => {
  if (!form.email || !form.username || !form.password || !form.confirm_password) {
    message.error("Email/Name/Password can't be empty")
    return
  }
  if (form.password.length < 8) {
    message.error("Password length must be at least 8 characters")
    return
  }
  if (form.password !== form.confirm_password) {
    message.error("Password and confirm password are not the same")
    return
  }
  const userForm = reactive({
    username: form.username,
    email: form.email,
    password: md5(form.password).toString(),
    school: form.school
  })
  if (route.query.t && userStore.tmpUserInfo) {
    userForm.avatar_url = userStore.tmpUserInfo.avatar_url
    userForm.plat_type = userStore.tmpUserInfo.plat_type
    userForm.plat_user_id = userStore.tmpUserInfo.plat_user_id
  }
  if (form.captcha) userForm.captcha = form.captcha
  try {
    const {data, msg} = await userAPI.register(userForm)
    message.success(msg)
    await loginService(data)
  } catch (e) {
    console.log(e)
    message.error(e.errMsg)
    return
  }
}

// 识别邮箱学校，必须是英国的学校
const handleEmailBlur = async () => {
  if (!form.email || form.email === "") return
  const list = findSchoolNames(form.email)
  if (list.length > 0) {
    for (let k in list) {
      const schoolName = list[k]
      if (UKSchoolDB.includes(schoolName)) {
        form.school = schoolName
        break
      }
    }
  }
  if (!form.school) {
    message.warning("The email address must be from a UK school")
  }
}


// 计时器
const timer = ref(null)
const timerCount = ref(0)
const handleCaptcha = async () => {
  if (timer.value) return
  if (!form.email || form.email === "") {
    message.error("Email can't be empty")
    return
  }
  if (!form.school || form.school === "") {
    message.error("School can't be empty")
    return
  }
  try {
    timerCount.value = 60
    await userAPI.captcha({email: form.email})
    message.success("Captcha sent")
    timer.value = setInterval(() => {
      timerCount.value--
      if (timerCount.value <= 0) {
        clearInterval(timer.value)
        timer.value = null
      }
    }, 1000)
  } catch (e) {
    message.error(e.errMsg)
    if (timer.value) clearInterval(timer.value)
    timerCount.value = 0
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

  // 添加滚动事件监听
  if (formBodyRef.value) {
    formBodyRef.value.addEventListener('scroll', handleScroll)
    // 初始化滚动条状态
    handleScroll()
  }

  if (route.query.t) init()

})

// 清理事件监听器
onUnmounted(() => {
  if (formBodyRef.value) {
    formBodyRef.value.removeEventListener('scroll', handleScroll)
  }
})

watch(() => route.query.t, (val) => {
  if (val) init()
})

</script>

<template>
  <div class="login-main">
    <n-spin :show="sysStore.loading">
      <div class="content-wrapper">
        <div class="login-title">Sign Up to Origin Club</div>
        <div class="login-form">
          <div class="login-form-body" ref="formBodyRef">
            <div class="login-form-target">
              <n-input @blur="handleEmailBlur" class="login-input" placeholder="Email*" v-model:value="form.email"/>
            </div>
            <div class="login-form-target verification-code" v-if="!route.query.t || !userStore.tmpUserInfo">
              <n-input class="login-input" placeholder="Verification code*" v-model:value="form.captcha"/>
              <Button
                  class="login-form-footer-btn"
                  @click="handleCaptcha"
                  background="#fff" color="#000"
                  font-size="20px" height="80px">
                {{ timerCount > 0 ? timerCount : "Resend" }}
              </Button>
            </div>
            <div class="login-form-target">
              <n-input class="login-input" placeholder="Name/Nickname*" v-model:value="form.username"/>
            </div>
            <div class="login-form-target" v-if="!route.query.t || !userStore.tmpUserInfo">
              <n-input class="login-input" placeholder="School" v-model:value="form.school"/>
            </div>
            <div class="login-form-target">
              <n-input class="login-input" placeholder="Password*" type="password" v-model:value="form.password"/>
            </div>
            <div class="login-form-target">
              <n-input class="login-input" placeholder="Confirm Password*" type="password"
                       v-model:value="form.confirm_password"/>
            </div>
          </div>
          <!-- 自定义滚动条 -->
          <div class="custom-scrollbar" v-if="showScrollbar" @click="handleScrollbarClick">
            <div
                class="scrollbar-thumb"
                :style="{ height: thumbHeight + 'px', top: thumbTop + 'px' }"
                @mousedown="handleThumbMouseDown"
            ></div>
          </div>
          <div class="login-form-footer">
            <Button
                @click="handleSubmit"
                class="login-form-footer-btn"
                background="#fff" color="#000"
                font-size="20px" height="80px">
              Create Account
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
  overflow-y: scroll;
  mask: linear-gradient(to bottom, black 90%, transparent 100%);
  -webkit-mask: linear-gradient(to bottom, black 90%, transparent 100%);
  scrollbar-width: none; /* Firefox隐藏滚动条 */
  -ms-overflow-style: none; /* IE隐藏滚动条 */
}

.login-form-body::-webkit-scrollbar {
  display: none; /* Chrome隐藏滚动条 */
}

.custom-scrollbar {
  position: absolute;
  right: 20px; /* 右偏移10px */
  top: 50px;
  width: 8px;
  height: 380px;
  background: transparent;
}

.scrollbar-thumb {
  position: absolute;
  width: 100%;
  background: #ffffff;
  border-radius: 4px;
  cursor: pointer;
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

.verification-code {
  display: flex;
  gap: 16px;
  flex-direction: row;
  align-items: center;
  justify-content: space-between;
}

.verification-code :deep(.n-input) {
  width: 260px;
}

.verification-code :deep(.login-form-footer-btn) {
  width: 192px !important;
  padding: 0 !important;
  background: rgba(255, 255, 255, 0.32) !important;
  backdrop-filter: blur(10px) !important;
  color: #fff !important;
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

  .custom-scrollbar {
    width: 4px;
  }

  .custom-scrollbar {
    right: 5px;
  }

}

</style>