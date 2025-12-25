<!--
User: xuqing
Date: 21:57
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action:
 -->

<script setup>
import {ref, onMounted, watch, nextTick, defineProps, computed, onUnmounted} from "vue"
import {useRoute, useRouter} from "vue-router"
import {useMessage} from "naive-ui"
import {useUserStoreHook} from "@/stores/modules/user.js"
import {userAPI} from "@/api/modules/user.js"
import defaultUserImage from "@/assets/images/default-user-bg2.png"
import Button from "@/components/button/Button.vue"
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import {subscribeTagAPI, subscribeUserAPI} from "@/api/modules/subscribe.js"
import {questionAPI} from "@/api/modules/question.js"
import Event from "@/components/article/Event.vue"
import {roomAPI} from "@/api/modules/room.js"
import OtherButton from "@/components/button/OtherButton.vue";
import {categoryAPI} from "@/api/modules/category.js";
import {fileAPI} from "@/api/modules/file.js";
import UserEvent from "@/components/user/Event.vue"
import {REPORT_TYPE} from "@/constants/report.js"
import {useSysStoreHook} from "@/stores/modules/sys.js"

const sysStore = useSysStoreHook()

const props = defineProps({
  mockUserId: {
    type: Number,
    default: undefined
  },
  mockBgColor: {
    type: String,
    default: undefined
  },
  mockBtnColor: {
    type: String,
    default: undefined
  },
  mockMobile: {
    type: Boolean,
    default: false
  }
})

const env = import.meta.env

const route = useRoute()
const router = useRouter()
const message = useMessage()
const msgStore = useMsgStoreHook()
const userStore = useUserStoreHook()

const userId = ref(parseInt(route.params.userid))

const user = ref({})

const categories = ref([])

const page = ref(1)

const subscribeStatus = ref(0)
const subscribeCount = ref(0)
const getUserInfo = async () => {
  try {
    const res = await userAPI.getUserInfo(userId.value)
    const val = res.data
    user.value = val.user
    if (val.categories) categories.value = val.categories
    if (userStore.token) {
      const subscribeResult = await subscribeUserAPI.status(user.value.user_id)
      subscribeStatus.value = subscribeResult.data
    }
    const {data} = await subscribeUserAPI.subscribedCount(user.value.user_id)
    subscribeCount.value = data
  } catch (e) {
    console.log(e)
    message.error(e.errMsg)
  }
}

const getUserImage = (url = undefined) => {
  if (url) {
    // 获取当前域名
    const domain = window.location.origin
    return `${domain}${env.VITE_APP_BASE_API_KEY}/file/get.json?file_hash=${url}`
  }
  return defaultUserImage
}

const handleClickSubscribe = async () => {
  try {
    const {code} = await subscribeUserAPI.event(user.value.user_id)
    if (code === 200) {
      message.success('Success!')
      await getUserInfo()
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const eventTag = ref("event")
const userContentList = ref([])
const getUserEventList = async () => {
  let data = null
  if (eventTag.value === 'subscribe') {
    const result = await userAPI.getSubscribeList(user.value.user_id, page.value, 10)
    data = result.data
  } else {
    const result = await questionAPI.getUserEvents(eventTag.value, user.value.user_id, page.value, 10)
    data = result.data
  }

  return data
}
const handleChangeUserTags = async (tag) => {
  eventTag.value = tag
  lock.value = false
  isEnd.value = false
  page.value = 1
  userContentList.value = await getUserEventList()
}

const tagList = ref([])
const getUserSubscribeTagList = async () => {
  try {
    const {data} = await subscribeTagAPI.getUserSubscribeTagList()
    tagList.value = data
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

const lock = ref(false)
const isEnd = ref(false)
const handleLoad = async () => {
  if (lock.value) return
  if (isEnd.value) return
  lock.value = true
  page.value += 1
  const data = await getUserEventList()
  if (data && data.length > 0) {
    data.forEach(item => {
      userContentList.value.push(item)
    })
    lock.value = false
    isEnd.value = false
  } else {
    isEnd.value = true
  }
}

const init = async () => {
  eventTag.value = "event"
  lock.value = false
  isEnd.value = false
  page.value = 1
  await getUserInfo()
  await handleChangeUserTags(eventTag.value)
  if (userStore.user) await getUserSubscribeTagList()
}

watch(() => route.params.userid, async (id) => {
  userId.value = parseInt(id)
  await nextTick()
  await init()
})

const getShareUrl = () => {
  return `${window.location.origin}${route.fullPath}`
}

const getUserBiography = (val) => {
  if (!val) return '';
  // 匹配 http/https 链接
  let txt = val.replace(/(https?:\/\/[^\s]+)/g, '<a href="$1" target="_blank" class="biography-link">$1</a>');
  // 匹配 www. 开头的域名
  txt = txt.replace(/(^|\s)(www\.[a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]*\.[a-zA-Z]{2,}(?:\/[^\s]*)?)(?=\s|$|[^\w])/g, (match, prefix, url) => {
    const fullUrl = `https://${url}`;
    return `${prefix}<a href="${fullUrl}" target="_blank" class="biography-link">${url}</a>`;
  });
  // 匹配其他域名格式 (不以www开头)
  txt = txt.replace(/(^|\s)([a-zA-Z0-9][a-zA-Z0-9-]*[a-zA-Z0-9]*\.[a-zA-Z]{2,}(?:\/[^\s]*)?)(?=\s|$|[^\w])(?<!\bw{3}\.[^\s]*)/g, (match, prefix, url) => {
    // 确保不是以www开头的链接
    if (url.startsWith('www.')) return match;
    const fullUrl = `https://${url}`;
    return `${prefix}<a href="${fullUrl}" target="_blank" class="biography-link">${url}</a>`;
  });
  return txt;
}

// 添加响应式控制
const windowWidth = ref(window.innerWidth)
const isMobile = computed(() => {
  if (props.mockMobile) return true
  return windowWidth.value <= 1000
})

const updateWidth = () => {
  windowWidth.value = window.innerWidth
}

const userTemplData = ref(undefined)

// CSS 自定义属性
const cssVariables = computed(() => ({
  '--container-padding': isMobile.value ? '0 16px' : '0 20px',
  '--bg-height': isMobile.value ? '100px' : '200px',
  '--bg-radius': isMobile.value ? '12px' : '20px',
  '--avatar-size': isMobile.value ? '80px' : '110px',
  '--avatar-position-top': isMobile.value ? '55px' : '155px',
  '--avatar-position-right': isMobile.value ? '16px' : '38px',
  '--username-top': isMobile.value ? '120px' : '230px',
  '--username-size': isMobile.value ? '24px' : '32px',
  '--username-line-height': isMobile.value ? '24px' : '32px',
  '--handle-size': isMobile.value ? '14px' : '16px',
  '--count-size': isMobile.value ? '14px' : '16px',
  '--biography-size': isMobile.value ? '14px' : '16px',
  '--biography-width': isMobile.value ? '100%' : 'calc(100% - 120px)',
  '--button-width': isMobile.value ? '100%' : '250px',
  '--button-gap': isMobile.value ? '12px' : '24px',
  '--section-margin-bottom': isMobile.value ? '20px' : '40px',
  '--tags-margin-top': isMobile.value ? '12px' : '16px',
  '--container-background': props.mockBgColor || userTemplData.value?.bgColor
}))

onMounted(async () => {
  if (props.mockUserId) {
    userId.value = props.mockUserId
  }
  await init()

  if (!props.mockUserId){
    if (!!user.value.templ) {
      userTemplData.value = JSON.parse(user.value.templ)
      sysStore.setTmpl(userTemplData.value)
    }
  }

  if (route.query.type) eventTag.value = route.query.type

  window.addEventListener('resize', updateWidth)
})

onUnmounted(() => {
  sysStore.setTmpl()
})
</script>

<template>
  <n-infinite-scroll :distance="10" @load="handleLoad">
    <div class="userinfo-container" :style="cssVariables">
      <div class="userinfo-image">
        <div class="userinfo-bg" :style="{backgroundImage: `url(${getUserImage(user.bg_url)})`}"></div>
        <div class="userinfo-title" :style="{backgroundImage: `url(${getUserImage(user.avatar_url)})`}"></div>
        <div class="userinfo-username">{{ user.nickname }}</div>
      </div>
      <div class="userinfo-other-username">@{{ user.username }}</div>
      <div class="userinfo-other-biography" v-if="user.biography" v-html="getUserBiography(user.biography)"></div>
      <n-flex class="userinfo-other-tags" :size="isMobile ? 12 : 26" :wrap="true">
        <Button
            v-for="cat in categories"
            background="#F3F3F3"
            color="#717991"
            :height="isMobile ? '20px' : '45px'"
            @click="router.push('/category/'+cat.category_name)"
        >
          {{ cat.category_name }}
        </Button>
      </n-flex>
      <div class="userinfo-count">{{ subscribeCount }} Subscribers</div>
      <div class="userinfo-button">
        <n-flex justify="space-between" :vertical="isMobile" :wrap="false">
          <n-flex :size="isMobile ? 12 : 24" :wrap="isMobile" :style="{ width: isMobile ? '100%' : 'auto' }">
            <div v-if="userStore.user?.user_id!==userId" class="action-buttons">
              <div @click="handleClickSubscribe" class="button-item">
                <Button
                    :width="isMobile ? 'auto' : '250px'"
                    :background="sysStore.tmpl.btnColor" v-if="subscribeStatus===0">
                  Subscribe
                </Button>
                <Button
                    :width="isMobile ? 'auto' : '250px'"
                    background="#F3F3F3" color="#272848" v-else>
                  Unsubscribe
                </Button>
              </div>
              <div class="button-item">
                <Button @click="handleShowMessage" :width="isMobile ? 'auto)' : '250px'" background="#D3EA55"
                        color="#272848">Message
                </Button>
              </div>
            </div>
            <Button v-else @click="router.push('/setting')">
              Edit
            </Button>
          </n-flex>
          <OtherButton
              :business="REPORT_TYPE.USER"
              :shareUrl="getShareUrl()" :id="userId"
              v-if="userStore?.user?.user_id!==userId"
              :style="{ marginTop: isMobile ? '12px' : '0' }"
          />
        </n-flex>
      </div>
      <div class="userinfo-menu">
        <n-tabs class="userinfo-tags" type="line" v-model:value="eventTag" @update:value="handleChangeUserTags"
                animated :size="isMobile ? 'medium' : 'large'">
          <n-tab-pane name="event" tab="Event"/>
          <n-tab-pane name="post" tab="Post"/>
          <n-tab-pane name="collect" tab="Collect"/>
          <n-tab-pane name="subscribe" tab="Subscribe"/>
        </n-tabs>
      </div>
      <div class="contents">
        <Event
            v-if="eventTag!=='subscribe'"
            v-for="item in userContentList"
            :item="item"
            :compact="isMobile"
        />
        <UserEvent
            v-else
            v-for="item in userContentList"
            :userId="item.user_id"
            :username="item.username"
            :avatar="item.avatar_url"
            :compact="isMobile"
        />
      </div>
    </div>
  </n-infinite-scroll>
</template>

<style scoped>
/* 基础重置 */
.userinfo-container {
  /* 使用 CSS 自定义属性 */
  width: 100%;
  height: auto;
  padding: var(--container-padding, 0 20px);
  margin-top: var(--container-margin-top, 0);
  box-sizing: border-box;
  overflow-x: hidden; /* 防止横向滚动 */
  background: var(--container-background, #fff);
}

.userinfo-image {
  width: 100%;
  height: calc(var(--bg-height, 200px) + var(--avatar-size, 110px) / 2);
  position: relative;
  box-sizing: border-box;
}

.userinfo-bg {
  width: 100%;
  height: var(--bg-height, 200px);
  border-radius: var(--bg-radius, 20px);
  background-size: cover;
  background-repeat: no-repeat;
  background-position: center;
  box-sizing: border-box;
}

.userinfo-title {
  position: absolute;
  width: var(--avatar-size, 110px);
  height: var(--avatar-size, 110px);
  top: var(--avatar-position-top, 155px);
  right: var(--avatar-position-right, 38px);
  border-radius: 50%;
  border: var(--avatar-border, 2px solid #ececec);
  background-size: cover;
  background-repeat: no-repeat;
  background-position: center;
  box-sizing: border-box;
}

.userinfo-username {
  position: absolute;
  font-size: var(--username-size, 32px);
  line-height: var(--username-line-height, 32px);
  text-align: left;
  top: var(--username-top, 230px);
  font-weight: bold;
  color: #000;
  width: calc(100% - var(--avatar-position-right, 38px) - var(--avatar-size, 110px) - 20px);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  box-sizing: border-box;
}

.userinfo-other-username {
  width: 100%;
  height: auto;
  font-size: var(--handle-size, 16px);
  margin-top: var(--handle-margin-top, 10px);
  color: #666;
  box-sizing: border-box;
}

.userinfo-other-biography {
  margin-top: var(--biography-margin-top, 20px);
  width: var(--biography-width, calc(100% - 120px));
  height: auto;
  font-size: var(--biography-size, 16px);
  line-height: var(--biography-line-height, 20px);
  color: #717991;
  text-align: left;
  font-style: normal;
  text-transform: none;
  box-sizing: border-box;
  word-wrap: break-word;
  overflow-wrap: break-word;
}

.userinfo-other-biography:deep(a) {
  color: #717991 !important;
  text-decoration: none !important;
  cursor: pointer;
  word-break: break-all;
}

.userinfo-other-tags {
  width: 100%;
  height: auto;
  margin-top: var(--tags-margin-top, 16px);
  box-sizing: border-box;
}

.userinfo-button {
  width: 100%;
  height: auto;
  margin-bottom: var(--section-margin-bottom, 40px);
  box-sizing: border-box;
}

.userinfo-count {
  color: #717991;
  font-size: var(--count-size, 16px);
  line-height: var(--count-line-height, 48px);
  box-sizing: border-box;
}

.userinfo-other-tags:deep(.btn) {
  font-size: var(--tag-font-size, 12px) !important;
  line-height: var(--tag-line-height, 28px) !important;
  height: var(--tag-height, 28px) !important;
  border-radius: var(--tag-radius, 28px) !important;
  padding: var(--tag-padding, 0 28px) !important;
  box-sizing: border-box;
  flex-shrink: 0;
}

/* 按钮区域优化 */
.action-buttons {
  display: flex;
  flex-direction: var(--button-direction, row);
  gap: var(--button-gap, 24px);
  width: 100%;
  box-sizing: border-box;
}

.button-item {
  flex: 1;
  min-width: 0;
  box-sizing: border-box;
}

.userinfo-tags:deep(.n-tabs-tab) {
  font-size: var(--tab-font-size, 18px);
  line-height: var(--tab-line-height, 24px);
  box-sizing: border-box;
}

.userinfo-tags:deep(.n-tabs-nav-scroll-content) {
  border-color: #ECECEC !important;
  box-sizing: border-box;
}

.userinfo-tags:deep(.n-tabs-tab) {
  color: #272848;
  box-sizing: border-box;
}

.userinfo-tags:deep(.n-tabs-tab:hover) {
  color: #272848;
}

.userinfo-tags:deep(.n-tabs-tab.n-tabs-tab--active) {
  color: #272848;
  font-weight: bold;
}

.userinfo-tags:deep(.n-tabs-bar) {
  background-color: #272848;
}

.contents {
  width: 100%;
  box-sizing: border-box;
}

/* 媒体查询 - 现在只需要设置 CSS 变量 */
@media (max-width: 1000px) {
  .userinfo-container {
    --container-margin-top: 20px;
    --container-padding: 0 16px;
    --bg-height: 100px;
    --bg-radius: 12px;
    --avatar-size: 80px;
    --avatar-position-top: 55px;
    --avatar-position-right: 16px;
    --avatar-border: 1px solid #ececec;
    --username-top: 120px;
    --username-size: 24px;
    --username-line-height: 24px;
    --handle-size: 14px;
    --handle-margin-top: 8px;
    --count-size: 14px;
    --count-line-height: 32px;
    --biography-size: 14px;
    --biography-line-height: 18px;
    --biography-width: 100%;
    --biography-margin-top: 16px;
    --tags-margin-top: 12px;
    --section-margin-bottom: 20px;
    --tag-font-size: 11px;
    --tag-line-height: 24px;
    --tag-height: 24px;
    --tag-radius: 24px;
    --tag-padding: 0 16px;
    --tab-font-size: 16px;
    --tab-line-height: 20px;
    --button-direction: column;
    --button-gap: 12px;
  }

  .userinfo-username {
    width: calc(100% - var(--avatar-position-right, 16px) - var(--avatar-size, 80px) - 10px);
  }
}

/* 超小屏幕适配 */
@media (max-width: 375px) {
  .userinfo-container {
    --container-padding: 0 12px;
    --avatar-size: 70px;
    --avatar-position-top: 45px;
    --username-size: 20px;
    --username-line-height: 20px;
    --username-top: 110px;
    --tab-font-size: 14px;
    --tag-padding: 0 12px;
  }

  .userinfo-username {
    width: calc(100% - var(--avatar-position-right, 12px) - var(--avatar-size, 70px) - 8px);
  }
}

/* 防止内容溢出 */
* {
  max-width: 100%;
}

/* 确保所有元素都在容器内 */
.userinfo-container > * {
  max-width: 100%;
  box-sizing: border-box;
}
</style>