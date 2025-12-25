<!--
User: xuqing
Date: 22:32
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action:
 -->

<script setup>
import FormCard from "./components/FormCard.vue"
import RoundButton from "./components/RoundButton.vue"
import GoogleIcon from "@/assets/icons/google.svg"
import GoogleSmallIcon from "@/assets/icons/google-small.svg"
import AppleIcon from "@/assets/icons/apple.svg"
import AppleSmallIcon from "@/assets/icons/apple-small.svg"
import EmailIcon from "@/assets/icons/email.svg"
import EmailSmallIcon from "@/assets/icons/email-small.svg"
import {ref, onMounted, onUnmounted, nextTick} from 'vue'
import {useRouter} from "vue-router"
import {googleAsyncLogin} from "@/utils/google.js";
import {userAPI} from "@/api/modules/user.js";
import {loginService} from "@/views/login/login.js";
import {useUserStoreHook} from "@/stores/modules/user.js";

const userStore = useUserStoreHook()

const router = useRouter()

const windowWidth = ref(window.innerWidth)

const handleResize = () => {
  windowWidth.value = window.innerWidth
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
      router.push("/login/form/google")
    }
  } catch (e) {
    console.log(e)
  }
}

onMounted(() => {
  window.addEventListener('resize', handleResize)
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
})



const openURL = (url)=>{
  const routeData = router.resolve({ path: url })
  window.open(routeData.href, '_blank')
}
</script>

<template>
  <FormCard>
    <template #title>Join Origin Club .</template>
    <template #tips>Already have an account? <span class="tips-span" @click="router.push('/login/main')">Sign in</span></template>
    <template #body>
      <n-flex class="form-body">
        <RoundButton @click="handleGoogle">
          <template #icon><GoogleIcon  v-if="windowWidth > 768" /> <GoogleSmallIcon v-else /></template>
          Sign up with Google
        </RoundButton>
        <RoundButton v-if="false">
          <template #icon><AppleIcon v-if="windowWidth > 768" /> <AppleSmallIcon v-else /></template>
          Sign up with Apple
        </RoundButton>
        <RoundButton @click="router.push('/login/form/register')">
          <template #icon><EmailIcon v-if="windowWidth > 768" /> <EmailSmallIcon v-else /></template>
          Sign up with Email
        </RoundButton>
      </n-flex>
    </template>
    <template #footer>
      By clicking "Sign in", you accept Origin Club's <span class="tips-span2" @click="openURL('/termsofservice')">Terms of Service</span> and <span class="tips-span2" @click="openURL('/privacypolicy')">Privacy Policy</span>.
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

.form-body{
  margin-bottom: 54px;
  gap: 32px!important;
}

@media (max-width: 1000px) {
  .form-body{
    margin-bottom: 32px;
    gap: 16px!important;
  }
}
</style>