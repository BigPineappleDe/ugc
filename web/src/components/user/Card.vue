<!--
User: xuqing
Date: 09:37
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, defineProps, onMounted, watch,nextTick} from "vue"
import {userAPI} from "@/api/modules/user.js";
import defaultUserImage from "@/assets/images/default-user-bg2.png";
import UserIcon from "./Icon.vue"
import {useRouter} from "vue-router"
import Button from "@/components/button/Button.vue"
import {subscribeUserAPI} from "@/api/modules/subscribe.js";
import {useUserStoreHook} from "@/stores/modules/user.js"
import {useMessage} from "naive-ui"
import {roomAPI} from "@/api/modules/room.js";
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import {useSysStoreHook} from "@/stores/modules/sys.js"

const message = useMessage()

const sysStore = useSysStoreHook()

const msgStore = useMsgStoreHook()

const userStore = useUserStoreHook()

const router = useRouter()

const env = import.meta.env

const props = defineProps({
  userId: {
    type: Number,
    default: 0
  }
})

const user = ref({})
const subscribeStatus = ref(0)
const subscribeCount = ref(0)

const init = async () => {
  try {
    const {data} = await userAPI.getUserInfo(props.userId)
    user.value = data.user
    if (userStore.token) {
      const subscribeResult = await subscribeUserAPI.status(user.value.user_id)
      subscribeStatus.value = subscribeResult.data
      const subscribeCountResult = await subscribeUserAPI.subscribedCount(user.value.user_id)
      subscribeCount.value = subscribeCountResult.data
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}


const getUserImage = () => {
  if (user.value.avatar_url) {
    // 获取当前域名
    const domain = window.location.origin
    return `${domain}${env.VITE_APP_BASE_API_KEY}/file/get.json?file_hash=${user.value.avatar_url}`
  }
  return defaultUserImage
}


const handleClickSubscribe = async () => {
  try {
    const {code} = await subscribeUserAPI.event(user.value.user_id)
    if (code === 200) {
      message.success('Success!')
      await init()
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}


const handleShowMessage = async () => {
  const {code, msg} = await roomAPI.get(user.value.user_id)
  if (code !== 200) {
    message.error(msg)
    return
  }
  msgStore.setShow(true, user.value.user_id)
}

onMounted(async () => {
  await init()
})

watch(() => props.userId, async (val) => {
  await init()
})


</script>

<template>
  <div class="user-card-container">
    <n-flex @click="router.push('/info/'+props.userId)" :size="sysStore.isMobile?10:20">
      <UserIcon :size="45" :url="user.avatar_url"/>
      <n-flex :size="sysStore.isMobile?8:12" align="center" class="user-card-userinfo">
        <div class="user-card-nickname">{{ user.nickname }}</div>
        <div class="user-card-username">@{{ user.username }}</div>
      </n-flex>
    </n-flex>
    <div class="user-card-node">
      <div class="user-card-subscribers">{{subscribeCount}} Subscribers</div>
      <div class="user-card-desc">{{user.biography}}</div>
      <n-flex :size="sysStore.isMobile?5:30" align="center" v-if="userStore.user?.user_id!==user.user_id">
        <div class="user-subscribe" @click="handleClickSubscribe">
          <Button :height="sysStore.isMobile?'30px':'45px'" :fontSize="sysStore.isMobile?'12px':'16px'" background="#1AA3A3" v-if="subscribeStatus===0">Subscribe</Button>
          <Button :height="sysStore.isMobile?'30px':'45px'" :fontSize="sysStore.isMobile?'12px':'16px'" background="#F3F3F3" color="#272848" v-else>Unsubscribe</Button>
        </div>
        <Button :height="sysStore.isMobile?'30px':'45px'" :fontSize="sysStore.isMobile?'12px':'16px'" @click="handleShowMessage" background="#D3EA55" color="#272848">Message</Button>
      </n-flex>
    </div>
  </div>
</template>

<style scoped>

.user-card-container {
  width: 380px;
  padding-top: 15px;
  padding-bottom: 15px;
  padding-right: 15px;
}

.user-card-userinfo {
  font-family: var(--font-family-btn), serif;
  font-weight: 500;
  font-size: 30px;
  color: #404040;
  line-height: 30px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.user-card-username {
  font-weight: 400;
  font-size: 24px;
  color: #8C8C8C;
  line-height: 30px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.user-card-subscribers {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: #8C8C8C;
  line-height: 30px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  margin-bottom: 8px;
}

.user-card-node {
  width: calc(100% - 20px - 45px);
  margin-right: 0;
  margin-left: auto; /* 推送元素到右侧 */
}

.user-card-desc {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: #404040;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  margin-top: 8px;
  margin-bottom: 16px;
}

.user-subscribe:deep(.btn){
  padding: 0 10px!important;
}

@media (max-width: 1000px) {
  .user-card-container {
    width: 235px;
  }

  .user-card-node {
    width: calc(100% - 8px - 45px);
  }

  .user-card-desc{
    font-size: 12px;
    line-height: 1.5;
  }
  .user-card-desc{
    font-size: 12px;
    line-height: 1.5;
  }

}


</style>