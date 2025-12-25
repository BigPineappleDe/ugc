<!--
User: xuqing
Date: 22:32
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action:
 -->

<script setup>
import FormCard from "@/views/login/components/FormCard.vue"
import RoundInput from "@/views/login/components/RoundInput.vue";
import RoundSelect from "@/views/login/components/RoundSelect.vue"
import LeftIcon from "@/assets/icons/left.svg"
import {ref, onMounted, onUnmounted, watch} from 'vue'
import {useRouter, useRoute} from "vue-router"
import {reactive} from "vue"
import {useMessage} from "naive-ui"
import {userAPI} from "@/api/modules/user.js";
import {loginService} from "../login/login.js"
import {findSchoolNames} from "is-academic-email";
import {useUserStoreHook} from "@/stores/modules/user.js";

const schoolNameList = ref([
  'King’s College London',
  'London School of Economics and Political Science',
  'University College London',
  'Imperial College London',
  'University of the Arts London',
  'University of Oxford',
  'University of Cambridge',
  'University of Warwick',
  "City St George's, University of London",
  'University of St Andrews',
  'Durham University',
  'Queen Mary University of London',
])

const userStore = useUserStoreHook()

const message = useMessage()

const router = useRouter()

const route = useRoute()

const routeType = ref(route.params.type)
const isRegister = () => {
  return routeType.value === 'register' || routeType.value === 'google'
}

const form = reactive({
  email: undefined,//lreilly@stanford.edu jane.doe@ox.ac.uk
  school: undefined,
  username: undefined,
  captcha: undefined,
})

const handleSubmit = async () => {
  let result = null
  try {
    if (!form.email || form.email === "") {
      message.error("Email can't be empty")
      return
    }
    if (!form.captcha || form.captcha === "") {
      message.error("Captcha can't be empty")
      return
    }
    if (isRegister()) {
      if (!form.username || form.username === "") {
        message.error("Name can't be empty")
        return
      }
      if (!form.school || form.school === "") {
        message.error("School can't be empty")
        return
      }
      const {data} = await userAPI.register(form)
      result = data
    } else {
      //登录
      const {data} = await userAPI.captchaLogin(form)
      result = data
    }
    if (result) await loginService(result)
  } catch (e) {
    message.error(e.errMsg)
  }
}


// 计时器
const timer = ref(null)
const timerCount = ref(0)
const handleCaptcha = async () => {
  if (isRegister() && !form.school) {
    message.error("Please enter the correct school")
    return
  }
  if (timer.value) return
  if (!form.email || form.email === "") {
    message.error("Email can't be empty")
    return
  }
  timerCount.value = 60
  timer.value = setInterval(() => {
    timerCount.value--
    if (timerCount.value <= 0) {
      clearInterval(timer.value)
      timer.value = null
    }
  }, 1000)
  try {
    await userAPI.captcha({email: form.email})
    //message.success("Captcha sent")
  } catch (e) {
    message.error(e.errMsg)
    if (timer.value) clearInterval(timer.value)
    timerCount.value = 0
    timer.value = null
  }
}

const handleBlueEmail = async () => {
  if (existStatus.value || codeStatus.value) return
  if (!form.email || form.email === "") return
  if (!isRegister()) return;
  /*const list = findSchoolNames(form.email)
  if (list.length > 0) {
    form.school = list[0]
  }*/
  /*if (!form.school) {
    message.warning("The email address must be from a UK school")
    return;
  }*/
  const {data} = await userAPI.checkEmail(form.email)
  existStatus.value = data
}

const existStatus = ref(false)
const codeStatus = ref(false)

const windowWidth = ref(window.innerWidth)

const handleResize = () => {
  windowWidth.value = window.innerWidth
}

const isDefault = ref(true)

const openURL = (url) => {
  const routeData = router.resolve({path: url})
  window.open(routeData.href, '_blank')
}

onMounted(() => {
  window.addEventListener('resize', handleResize)

  if (routeType.value === 'google' && userStore.tmpUserInfo) {
    form.email = userStore.tmpUserInfo.email
    form.username = userStore.tmpUserInfo.username
    form.avatar_url = userStore.tmpUserInfo.avatar_url
    form.plat_type = userStore.tmpUserInfo.plat_type
    form.plat_user_id = userStore.tmpUserInfo.plat_user_id
  }
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
})

watch(() => route.params.type, (newValue) => {
  routeType.value = newValue
})
</script>

<template>
  <FormCard>
    <template #title>
      <div class="title-node" @click="router.go(-1)">
        <LeftIcon class="title-node-icon"/>
        <div class="title-node-back">Back</div>
      </div>
    </template>
    <template #tips>To sign in, click the magic link or enter the code we sent, Please note that we only accept campus
      email addresses.
    </template>
    <template #body>
      <div class="form-body">
        <div class="form-body-node">
          <RoundInput
              :disabled="routeType!=='register' && routeType!=='email'" v-model:value="form.email"
              @blur="handleBlueEmail" placeholder="Enter your email address"/>
        </div>
        <div v-if="existStatus" class="form-tips">
          This email is already registered with Origin Club. Please <span class="tips-span2"
                                                                          @click="router.push('/login/form/email')">sign in to continue.</span>
        </div>
        <div class="form-body-node" v-if="isRegister()">
          <RoundSelect
              v-model:value="form.school"
              :options="schoolNameList"
              @changeCallback="()=>isDefault=false"
              placeholder="Please select your university"/>
        </div>
        <div v-if="!isDefault && !form.school" class="form-tips">
          Please enter the correct school
        </div>
        <div class="form-body-node" v-if="isRegister()">
          <RoundInput v-model:value="form.username" placeholder="*Name/Nickname"/>
        </div>
        <n-flex class="code-flex form-body-node" align="center" justify="space-between">
          <RoundInput class="vercode" v-model:value="form.captcha" placeholder="*Verification code"/>
          <div class="btn resend-code" @click="handleCaptcha">{{ timerCount > 0 ? timerCount : "Send Code" }}</div>
        </n-flex>
        <div v-if="codeStatus" class="form-tips">You entered an incorrect code. Please try again.</div>
        <div class="form-body-node">
          <div @click="handleSubmit" class="btn submit">
            {{ isRegister() ? 'Create account' : 'Validate' }}
          </div>
        </div>
      </div>
    </template>
    <template #footer>
      By clicking "Sign in", you accept Origin Club's <span class="tips-span2" @click="openURL('/termsofservice')">Terms of Service</span>
      and <span
        class="tips-span2" @click="openURL('/privacypolicy')">Privacy Policy</span>.
    </template>
  </FormCard>
</template>

<style scoped>
.tips-span {
  border-bottom: 1px solid #fff;
  padding-bottom: 4px;
  cursor: pointer;
}

.tips-span2 {
  border-bottom: 1px solid rgba(255, 255, 255, 0.7);
  cursor: pointer;
}

.form-body {
  width: 100%;
  margin-bottom: 54px;
  /*gap: 32px !important;*/
}

.form-body-node {
  padding-bottom: 12px !important;
  padding-top: 12px !important;
}

.btn {
  font-family: var(--font-family-btn), serif;
  font-size: 16px;
  color: #404040;
  background: #fff;
  text-align: center;
  font-style: normal;
  text-transform: none;
  padding: 0 24px;
  border-radius: 68px;
  height: 68px;
  line-height: 68px;
  font-weight: bold;
  cursor: pointer;
}

.submit {
  font-size: 20px
}

.form-tips {
  width: 96%;
  margin: 0 auto;
  font-family: var(--font-family-btn), serif;
  font-size: 12px;
  color: #FFFFFF;
  line-height: 22px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.email-tips > span {
  font-family: var(--font-family-btn), serif;
  cursor: pointer;
  text-decoration: underline;
}

.title-node {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
}

.title-node-icon, .title-node-back {
  align-self: center;
}

.title-node-back {
  font-family: var(--font-family-btn), serif;
}

.vercode {
  width: 328px;
}

.resend-code {
  min-width: 100px;
}

.code-flex {
  width: 100%;
}

@media (max-width: 1000px) {
  .form-body {
    margin-bottom: 32px;
    /*gap: 16px !important;*/
  }


  .form-body-node {
    padding-bottom: 6px !important;
    padding-top: 6px !important;
  }

  .form-tips {
    font-size: 10px;
    line-height: 14px;
  }

  .btn {
    font-size: 14px;
    height: 48px;
    line-height: 48px;
    padding: 0 12px;
  }

  .vercode {
    flex: 1;
    width: 128px;
  }

  .resend-code {
    flex-shrink: 0;
    padding: 0 2px !important;
  }

  .submit {
    font-size: 16px
  }

  .code-flex {
    gap: 2px !important;
  }
}
</style>