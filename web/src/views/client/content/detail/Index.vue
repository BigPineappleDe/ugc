<!--
User: xuqing
Date: 23:09
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {onMounted, ref, nextTick, watch, computed, onUnmounted} from "vue"
import {useRoute, useRouter} from "vue-router"
import {questionAPI} from "@/api/modules/question.js"
import {useMessage} from "naive-ui";
import {sleep, hexToRgba, formatTime} from "@/utils/base.js";
import defaultUserImage from "@/assets/images/default-user-bg2.png";
import Button from "@/components/button/Button.vue"
import HeartSVG from "@/assets/icons/heart.svg";
import Start1SVG from "@/assets/icons/start-1.svg";
import Heart2SVG from "@/assets/icons/heart-2.svg";
import Commit1SVG from "@/assets/icons/comment-1.svg";
import SendSVG from "@/assets/icons/send.svg";
import StartSVG from "@/assets/icons/start.svg";
import CommitSVG from "@/assets/icons/comment.svg";
import {useUserStoreHook} from "@/stores/modules/user.js"
import Comments from "./Comments.vue"
import {answerAPI} from "@/api/modules/answer.js";
import {useDetailStoreHook} from "@/stores/modules/detail.js"
import {subscribeUserAPI} from "@/api/modules/subscribe.js"
import UserCard from "@/components/user/Card.vue"
import OtherButton from "@/components/button/OtherButton.vue";
import HeadsetSVG from "@/assets/icons/headset.svg"
import Share from "@/components/share/Share.vue";
import {REPORT_TYPE} from "@/constants/report.js"
import Popover from "@/components/popover/Popover.vue"
import {useSysStoreHook} from "@/stores/modules/sys.js"

const env = import.meta.env
const detailStore = useDetailStoreHook()
const sysStore = useSysStoreHook()
const userStore = useUserStoreHook()

const route = useRoute()
const router = useRouter()
const message = useMessage()

const props = defineProps({
  mockDetail: {
    type: Object,
    default: () => {
    }
  },
  mockMobile: {
    type: Boolean,
    default: false
  },
  mockBgColor: {
    type: String,
    default: undefined
  },
  mockBtnColor: {
    type: String,
    default: "#2EB6B6"
  },
})

const btnColor = ref(props.mockBtnColor)

const detail = ref({})

const user = ref({})

const tags = ref([])

const category = ref({})

const focusInputStatus = ref(false)

const answerCount = ref(0)
const isCollect = ref(0)
const isLike = ref(0)
const likeCount = ref(0)

const subscribeStatus = ref(0)

const showContent = ref(false)

const getDetail = async () => {
  // 如果有模拟数据，使用模拟数据
  if (props.mockDetail && Object.keys(props.mockDetail).length > 0) {
    detail.value = props.mockDetail.detail || props.mockDetail
    user.value = props.mockDetail.user || userStore.user
    tags.value = props.mockDetail.tags || []
    category.value = props.mockDetail.category || {}
    answerCount.value = props.mockDetail.answer_count || 0
    isCollect.value = props.mockDetail.is_collect || 0
    isLike.value = props.mockDetail.is_like || 0
    likeCount.value = props.mockDetail.like_count || 0
    return
  }

  if (route.params.id === 'preview') {
    detail.value = {
      title: detailStore.preview.title,
      content: detailStore.preview.content,
      created_at: Math.floor((new Date).getTime() / 1000)
    }
    user.value = userStore.user
    tags.value = []
    detailStore.preview.tags.forEach(tag => {
      tags.value.push({tag_name: tag})
    })
    return
  }
  try {
    const {data} = await questionAPI.get({question_id: parseInt(route.params.id)})
    if (!data) {
      message.error("detail does not exist.")
      await sleep(1)
      await router.push("/404")
      return
    }
    answerCount.value = data.answer_count
    isCollect.value = data.is_collect
    isLike.value = data.is_like
    likeCount.value = data.like_count
    detail.value = data.detail
    category.value = data.category
    user.value = data.user
    tags.value = data.tags
    await nextTick()
    detailStore.setCategoryId(category.value.category_id)
    if (userStore.token) {
      const subscribeResult = await subscribeUserAPI.status(user.value.user_id)
      subscribeStatus.value = subscribeResult.data
    }
    // 最后再加载内容
    nextTick(async ()=>{
      const result = await questionAPI.get({question_id: parseInt(route.params.id), show: 1})
      if (result.code === 200){
        detail.value.content = result.data
        showContent.value = true
      }
    })
  } catch (e) {
    message.error(e.errMsg)
    await sleep(1)
    await router.push("/404")
  }
}

const getUserImage = (url) => {
  if (url) {
    const domain = window.location.origin
    return `${domain}${env.VITE_APP_BASE_API_KEY}/file/get.json?file_hash=${url}`
  }
  return defaultUserImage
}

const commentRef = ref(null)

const commentContent = ref(undefined)

const reply = ref(undefined)

const handleCommentCallback = async (target) => {
  await handlerCommentSearch(target)
}

const handlerCommentSearch = async (reply = undefined) => {
  let form = {
    question_id: parseInt(route.params.id),
    content: commentContent.value,
  }
  if (reply !== undefined) {
    form.answer_id = reply.answer_id
    form.reply_by = reply.reply_by
    if (reply.content) {
      form.content = reply.content
    }
  }
  try {
    const {code} = await answerAPI.add(form)
    if (code === 200) {
      commentContent.value = ""
      commentRef.value.handlerInit()
    } else {
      message.error(e.msg)
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const likeArticle = async () => {
  try {
    const {code} = await questionAPI.like({
      question_id: parseInt(route.params.id)
    })
    if (code === 200) {
      await getDetail()
    }
  } catch (e) {
    console.log(e)
  }
}

const collectionArticle = async () => {
  try {
    const {code} = await questionAPI.collection({
      question_id: parseInt(route.params.id)
    })
    if (code === 200) {
      await getDetail()
    }
  } catch (e) {
    console.log(e)
  }
}

const handleClickSubscribe = async () => {
  if (props.mockDetail && Object.keys(props.mockDetail).length > 0) return
  try {
    const {code} = await subscribeUserAPI.event(user.value.user_id)
    if (code === 200) {
      message.success('Subscribe Success')
      await getDetail()
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleCommentInputKeydown = (e) => {
  if (e.keyCode !== 46 && e.keyCode !== 8) return
  if (reply.value === undefined || reply.value === '') return;
  if (commentContent.value !== '' && commentContent.value !== undefined) return;
  reply.value = undefined
}

const getShareUrl = () => {
  return `${window.location.origin}${route.fullPath}`
}

const handleClickTags = (tag) => {
  if (props.mockDetail && Object.keys(props.mockDetail).length > 0) return
  router.push('/topic/' + tag.tag_name + '/' + detail.value.question_id)
}

const showShareModal = ref(false)

// 响应式控制
const windowWidth = ref(window.innerWidth)
const isMobileView = computed(() => windowWidth.value <= 1000)
const isMobile = () => props.mockMobile || isMobileView.value

const updateWidth = () => {
  windowWidth.value = window.innerWidth
}

const userTemplData = ref(undefined)

// CSS 自定义属性 - 保持原有样式完全不变
const cssVariables = computed(() => ({
  '--title-font-size': isMobile() ? '28px' : '38px',
  '--title-line-height': isMobile() ? '36px' : '56px',
  '--title-margin-top': isMobile() ? '20px' : '0',
  '--user-font-size': isMobile() ? '12px' : '14px',
  '--user-height': isMobile() ? '65px' : '90px',
  '--user-line-height': isMobile() ? '65px' : '90px',
  '--icon-size': isMobile() ? '35px' : '40px',
  '--tags-font-size': isMobile() ? '12px' : '16px',
  '--content-font-size': '18px',
  '--content-line-height': isMobile() ? '25px' : '28px',
  '--icon-gap': isMobile() ? '10px' : '40px',
  '--icon-svg-size': isMobile() ? '20px' : '25px',
  '--icon-font-size': isMobile() ? '16px' : '21px',
  '--comment-input-height': isMobile() ? '48px' : '56px',
  '--modal-width': isMobile() ? '90%' : '600px',
  '--userbtn-margin-left': isMobile() ? '0' : '16px',
  '--container-background': props.mockBgColor || userTemplData.value?.bgColor,
}));

onMounted(async () => {
  await getDetail()
  if (!!user.value.templ) {
    userTemplData.value = JSON.parse(user.value.templ)
    sysStore.setTmpl(userTemplData.value)
    btnColor.value = userTemplData.value.btnColor
  }
  scrollTo(0, 0)
  window.addEventListener('resize', updateWidth)
})


onUnmounted(() => {
  sysStore.setTmpl()
})

watch(() => route.params.id, async (val) => {
  await getDetail()
  scrollTo(0, 0)
})

// 监听模拟数据变化
watch(() => props.mockDetail, (newVal) => {
  if (newVal && Object.keys(newVal).length > 0) {
    getDetail()
  }
}, {deep: true})

watch(() => props.mockBtnColor, () => {
  btnColor.value = props.mockBtnColor
})

watch(() => props.mockMobile, () => {

})
</script>

<template>
  <div class="detail-container" :style="cssVariables">
    <div class="detail-title">{{ detail.title }}</div>
    <div class="detail-user">
      <div class="user-info">
        <n-flex justify="space-between" align="center">
          <Popover v-if="user.user_id" placement="bottom" class="usericon-popover">
            <template #default>
              <div class="user-icon" :style="{backgroundImage: `url(${getUserImage(user.avatar_url)})`}"></div>
            </template>
            <template #content>
              <UserCard :userId="user.user_id"/>
            </template>
          </Popover>
          <div class="user-name">By {{ user.username }} <span v-if="!isMobile">| {{
              formatTime(detail.created_at)
            }}</span></div>
        </n-flex>
        <div class="user-btn" v-if="userStore.user?.user_id!==user.user_id" @click="handleClickSubscribe">
          <Button
              :background="btnColor" color="#fff"
              :height="isMobile?'30px':'45px'"
              :fontSize="isMobile?'12px':'16px'"
              v-if="subscribeStatus===0">
            Subscribe
          </Button>
          <Button
              background="#F3F3F3" color="#272848"
              :height="isMobile?'30px':'45px'"
              :fontSize="isMobile?'12px':'16px'"
              v-else>Unsubscribe
          </Button>
        </div>
      </div>
      <div class="other" v-if="!isMobile">
        <Button background="#F3F2F2" color="#000">
          <div class="other-btn-svg">
            <HeadsetSVG/>
          </div>
          <div class="other-btn-listen">Listen <span style="color: #7E7E7E">(2min)</span></div>
        </Button>
      </div>
    </div>
    <div v-if="!showContent">
      <n-skeleton text :repeat="2" /> <n-skeleton text style="width: 40%" />
      <n-skeleton text :repeat="3" /> <n-skeleton text style="width: 50%" />
      <n-skeleton text :repeat="2" /> <n-skeleton text style="width: 60%" />
      <n-skeleton text :repeat="4" /> <n-skeleton text style="width: 20%" />
      <n-skeleton text :repeat="2" /> <n-skeleton text style="width: 30%" />
    </div>
    <div v-else class="detail-content" v-html="detail.content"></div>
    <n-flex class="detail-tags" :size="isMobile ? 4 : 7">
      <Button
          class="tags"
          :background="hexToRgba(btnColor,0.1)"
          :color="btnColor"
          :height="isMobile?'30px':'45px'"
          :fontSize="isMobile?'12px':'16px'"
          v-for="tag in tags"
          @click="handleClickTags(tag)">
        {{ tag.tag_name }}
      </Button>
    </n-flex>
    <n-flex justify="space-between" align="center">
      <n-flex class="detail-icon"
              v-show="route.params.id !== 'preview' && !props.mockDetail">
        <n-flex
            class="btn-icon"
            @click="likeArticle" align="center">
          <Heart2SVG class="icon-svg" v-if="isLike===0"/>
          <HeartSVG class="icon-svg" v-else/>
          <div class="icon-svg-font" v-if="likeCount>0">{{ likeCount }}</div>
        </n-flex>
        <n-flex class="btn-icon" align="center">
          <CommitSVG class="icon-svg" v-if="true"/>
          <Commit1SVG class="icon-svg" v-else/>
          <div class="icon-svg-font" v-if="answerCount>0">{{ answerCount }}</div>
        </n-flex>
        <n-flex @click="showShareModal=true" class="btn-icon"
                align="center">
          <SendSVG class="icon-svg"/>
        </n-flex>
        <n-flex class="btn-icon" @click="collectionArticle"
                align="center">
          <StartSVG class="icon-svg" v-if="isCollect===0"/>
          <Start1SVG class="icon-svg" v-else/>
        </n-flex>
      </n-flex>
      <OtherButton :shareUrl="getShareUrl()" :business="REPORT_TYPE.QUESTION" :id="parseInt(route.params.id)"/>
    </n-flex>
    <n-divider v-if="!props.mockDetail"/>
    <div class="comment" id="reply" v-show="route.params.id !== 'preview' && !props.mockDetail">
      <n-input
          class="comment-input"
          @keydown="handleCommentInputKeydown"
          @focus="focusInputStatus = true"
          @blur="focusInputStatus = false"
          v-model:value="commentContent"
          :size="isMobile ? 'medium' : 'large'"
          round
          placeholder="Share your thoughts~">
        <template #prefix>
          <div class="user-icon" :style="{backgroundImage: `url(${getUserImage(userStore.user?.avatar_url)})`}"></div>
          <div class="reply-body" v-if="reply">@{{ reply.reply_username }}</div>
        </template>
        <template #suffix>
          <Button
              class="comment-btn"
              background="#C4CBD1"
              color="#000"
              :style="{opacity: focusInputStatus?1:0.4}" height="35px"
              @click="handlerCommentSearch">
            Comment
          </Button>
        </template>
      </n-input>
      <Comments
          @handleCommentCallback="handleCommentCallback"
          :questionId="parseInt(route.params.id)"
          ref="commentRef"/>
    </div>
  </div>
  <n-modal
      v-model:show="showShareModal"
      title="Share"
      preset="card"
      :style="{width: '600px'}">
    <template #default>
      <Share :url="getShareUrl()" text="I found this fascinating, check it out!"></Share>
    </template>
  </n-modal>
</template>

<style scoped>
.detail-container {
  background: var(--container-background, #fff);
}

.detail-title {
  text-align: left;
  font-size: var(--title-font-size, 38px);
  font-weight: bold;
  line-height: var(--title-line-height, 56px);
  margin-top: var(--title-margin-top, 0);
}

.detail-user {
  width: 100%;
  height: var(--user-height, 90px);
  line-height: var(--user-line-height, 90px);
  font-size: var(--user-font-size, 14px);
  color: #999;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.user-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  gap: 8px;
}

.other {
  flex-shrink: 0;
}

.other:deep(.btn) {
  padding: 0 16px !important;
  display: flex !important;
  align-items: center !important;
  gap: 8px;
}

.other-btn-svg {
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.other-btn-listen {
  display: flex;
  align-items: center;
  gap: 3px;
  font-family: var(--font-family-btn), serif !important;
  font-size: 10px;
  font-weight: bold;
  color: #000000;
  line-height: 14px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.other-btn-listen > span {
  font-family: var(--font-family-btn), serif !important;
}

.user-icon {
  width: var(--icon-size, 40px);
  height: var(--icon-size, 40px);
  border-radius: 50%;
  border: 2px solid #ececec;
  background-size: cover;
  background-repeat: no-repeat;
  background-position: center;
}

.user-btn {
  margin-left: var(--userbtn-margin-left, 16px);
}

.detail-content {
  margin-bottom: 32px;
}

.detail-content:deep(img,video) {
  width: 100%;
  padding: 24px 0 24px 0;
}

.detail-content:deep(p) {
  min-height: 1em; /* 或者其他合适的值 */
}

.detail-content:deep(*) {
  font-size: var(--content-font-size, 18px);
  line-height: var(--content-line-height, 28px);
  color: #242424;
}

.detail-tags {
  width: 100%;
  margin-top: 8px;
  margin-bottom: 32px;
}

.tags {
  height: 35px !important;
  line-height: 35px !important;
  font-size: var(--tags-font-size, 16px) !important;
  font-style: italic;
}

.detail-icon {
  color: #5C5C66;
  font-size: 14px;
}

.icon-svg {
  width: var(--icon-svg-size, 25px);
  height: var(--icon-svg-size, 25px);
}

.icon-svg-font {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: var(--icon-font-size, 21px);
  color: #272848;
  line-height: 30px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.btn-icon {
  min-width: 45px;
  line-height: 18px;
  cursor: pointer;
  align-self: center !important;
}

.btn-icon:deep(p) {
  margin-left: 10px;
}

.comment-input {
  margin-bottom: 25px;
}

.comment-input :deep(.n-input__state-border) {
  display: none !important;
}

.comment-input :deep(.n-input.n-input__focus) {
  border-color: inherit !important;
  box-shadow: none !important;
}

.comment:deep(.n-input,.n-input__input-el) {
  height: var(--comment-input-height, 56px) !important;
  line-height: var(--comment-input-height, 56px) !important;
}

.reply-body {
  font-size: 16px;
  color: rgb(26, 163, 163);
  padding: 0 10px;
}
</style>