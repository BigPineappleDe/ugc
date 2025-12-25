<!--
User: xuqing
Date: 00:48
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, onMounted, nextTick, onUnmounted, defineProps, watch, defineExpose} from 'vue'
import UserIcon from "@/components/user/Icon.vue"
import Button from "@/components/button/Button.vue"
import Other2SVG from "@/assets/icons/other-2.svg"
import ShareSVG from "@/assets/icons/share.svg"
import {messageAPI} from "@/api/modules/message.js"
import {useUserStoreHook} from "@/stores/modules/user.js"
import {formatTimeOrDate} from "@/utils/base.js"
import {useMessage} from "naive-ui"
import {subscribeUserAPI} from "@/api/modules/subscribe.js";
import {useRouter} from "vue-router"
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import {userAPI} from "@/api/modules/user.js";
import OtherButton from "@/components/button/OtherButton.vue";
import {REPORT_TYPE} from "@/constants/report.js";
import {useSysStoreHook} from "@/stores/modules/sys.js"

const sysStore = useSysStoreHook()

const msgStore = useMsgStoreHook()

const router = useRouter()

const message = useMessage()

const userStore = useUserStoreHook()

const props = defineProps({
  roomId: {
    type: Number,
    default: 0
  },
  userId: {
    type: Number,
    default: 0
  }
})

const pageSize = ref(1000 * 100 * 100 * 100)

const user = ref({})

const chatBoxRef = ref(null)

const setInputRef = ref(null)

// 滚动到底部的函数
const scrollToBottom = () => {
  nextTick(() => {
    if (chatBoxRef.value) {
      chatBoxRef.value.scrollTop = chatBoxRef.value.scrollHeight
    }
  })
}

// 处理粘贴事件，只允许粘贴纯文本
const handlePaste = (event) => {
  event.preventDefault()
  // 获取粘贴的纯文本
  let text = ''
  if (event.clipboardData || window.clipboardData) {
    text = (event.clipboardData || window.clipboardData).getData('text/plain')
  }
  // 插入文本到光标位置
  const selection = window.getSelection()
  if (!selection.rangeCount) return
  const range = selection.getRangeAt(0)
  range.deleteContents()
  const textNode = document.createTextNode(text)
  range.insertNode(textNode)
  // 移动光标到插入文本的末尾
  range.setStartAfter(textNode)
  range.setEndAfter(textNode)
  selection.removeAllRanges()
  selection.addRange(range)
}

const handleSubmit = async () => {
  if (!setInputRef.value) return
  const text = setInputRef.value.innerText.trim()
  //判断是否是空值
  if (!(text && text.replace(/\s/g, '').length > 0)) return
  try {
    const {code, msg} = await messageAPI.send(props.roomId, text)
    if (code !== 200) {
      message.error(msg)
      return
    }
    if (setInputRef.value) setInputRef.value.innerHTML = ""
    list.value = await getMessageList(props.roomId, 1, pageSize.value)
    await autoFocus()
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleKeyDown = (event) => {
  // 检查是否按下回车键（Enter）
  if (event.key === 'Enter' && !event.shiftKey) {
    event.preventDefault() // 阻止默认换行行为
    handleSubmit() // 调用发送消息函数
  }
}

const getMessageList = async (room_id, page, page_size) => {
  try {
    const {data} = await messageAPI.get({room_id, page, page_size})
    return data
  } catch (e) {
    console.log(e)
  }
}

const memberSubscribeStatus = ref(0)
const getMemberSubscribeStatus = async () => {
  if (props.userId === 0) return null
  const result = await subscribeUserAPI.status(props.userId)
  memberSubscribeStatus.value = result.data
}

const handleClickSubscribe = async () => {
  try {
    const {code} = await subscribeUserAPI.event(props.userId)
    if (code === 200) {
      message.success('Success!')
      await getMemberSubscribeStatus()
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const list = ref([])

const handlePushUserInfo = () => {
  msgStore.setShow(false)
  router.push('/info/' + props.userId)
}

const getUserInfo = async () => {
  if (!props.userId) return
  try {
    const {data} = await userAPI.getUserInfo(props.userId)
    user.value = data.user
  } catch (e) {
    message.error(e.errMsg)
  }
}

const autoFocus = async () => {
  await nextTick()
  const el = setInputRef.value
  if (!el) return
  if (!el.textContent) {
    el.textContent = ''
  }

  el.focus()

  const range = document.createRange()
  const selection = window.getSelection()
  const targetNode = el.firstChild || el

  range.setStart(targetNode, 0)
  range.setEnd(targetNode, 0)

  selection.removeAllRanges()
  selection.addRange(range)
}

// 组件挂载时滚动到底部
onMounted(async () => {
  // 添加粘贴事件监听器
  if (setInputRef.value) {
    await setInputRef.value.addEventListener('paste', handlePaste)
  }
  list.value = await getMessageList(props.roomId, 1, pageSize.value)
  await getMemberSubscribeStatus()
  await getUserInfo()
  await scrollToBottom()
  await autoFocus()
})

// 组件卸载时移除事件监听器
onUnmounted(() => {
  if (setInputRef.value) {
    setInputRef.value.removeEventListener('paste', handlePaste)
  }
})

watch(() => props.roomId, async (val) => {
  list.value = await getMessageList(val, 1, pageSize.value)
  await getMemberSubscribeStatus()
  await getUserInfo()
  await scrollToBottom()
  await autoFocus()
})

const reload = async () => {
  list.value = await getMessageList(props.roomId, 1, pageSize.value)
  await getMemberSubscribeStatus()
  await getUserInfo()
  // 窗口拉到最下
  await scrollToBottom()
  await autoFocus()
}

defineExpose({
  reload
})


</script>

<template>
  <div class="chat-container">
    <div class="chat-title" v-if="props.userId>0">
      <n-flex justify="space-between" align="center" style="height: 100%;">
        <n-flex align="center" :size="20">
          <UserIcon :url="user.avatar_url" :size="35"/>
          <div class="username">{{ user.username }}</div>
          <Button height="35px" @click="handlePushUserInfo">View profile</Button>
        </n-flex>
        <n-flex align="center" :size="20">
          <div @click="handleClickSubscribe">
            <Button v-if="memberSubscribeStatus===0" height="35px" background="transparent" color="#1AA3A3"
                    border="1px solid #ECECEC">Subscribe
            </Button>
            <Button v-else height="35px" background="transparent" color="#272848" border="1px solid #ECECEC">
              Unsubscribe
            </Button>
          </div>
          <OtherButton :business="REPORT_TYPE.USER" :id="user.user_id">
            <template #share-btn>
              <Other2SVG class="other-icon" @mousedown.prevent @selectstart.prevent/>
            </template>
          </OtherButton>
        </n-flex>
      </n-flex>
    </div>
    <div class="chat-body">
      <div class="chat-box" ref="chatBoxRef">
        <template v-for="item in list">
          <div class="message-timer">{{ formatTimeOrDate(item.created_at) }}</div>
          <!-- 左侧消息 -->
          <div class="message left" v-if="item.sender.user_id!==userStore.user.user_id">
            <UserIcon url="" :size="35"/>
            <div class="message-content">{{ item.content }}</div>
          </div>
          <!-- 右侧消息 -->
          <div class="message right" v-else>
            <div class="message-content">{{ item.content }}</div>
            <UserIcon url="" :size="35"/>
          </div>
        </template>
      </div>
      <div class="chat-comment" v-if="props.userId>0">
        <div
            class="chat-comment-edit" contenteditable="true" ref="setInputRef" tabindex="0" @keydown="handleKeyDown"
            @paste="handlePaste"></div>
        <div class="submit" @click="handleSubmit">
          <ShareSVG/>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chat-container {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
}

.chat-title {
  padding: 0 30px;
  height: 75px;
  border-bottom: 1px solid #ECECEC;
  flex-shrink: 0;
}

.username {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 20px;
  color: #272848;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.other-icon {
  cursor: pointer;
  /* 添加以下属性防止选中 */
  user-select: none;
  -webkit-user-select: none;
  -moz-user-select: none;
  -ms-user-select: none;
}

.chat-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 20px 30px;
}


.chat-box {
  flex: 1;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
  gap: 15px;
  padding-bottom: 20px;
}

.message-timer {
  font-family: var(--font-family-btn), serif;
  width: 100%;
  height: 20px;
  margin-bottom: 24px;
  margin-top: 20px;
  text-align: center;
  font-weight: 400;
  font-size: 12px;
  color: #B0B3BE;
  line-height: 20px;
  font-style: normal;
  text-transform: none;
}

.message {
  display: flex;
  align-items: flex-start;
  max-width: 100%;
}

.message.left {
  align-self: flex-start;
}

.message.right {
  align-self: flex-end;
}

.message-content {
  background-color: #f0f0f0;
  padding: 10px 15px;
  border-radius: 16px;
  margin: 0 10px;
  flex: 1;
  word-wrap: break-word;
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: #272848;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.message.left .message-content {
  background-color: #FFFFFF;
}

.message.right .message-content {
  background-color: rgba(26, 163, 163, 0.1);
}

.chat-comment {
  width: 100%;
  min-height: 55px;
  max-height: 150px;
  background: #fff;
  border-radius: 16px;
  border: 1px solid #E5E6EA;
  padding: 10px 15px;
  box-sizing: border-box;
  flex-shrink: 0;
  display: flex;
  gap: 5px;
}

.chat-comment-edit {
  flex: 1;
  overflow: hidden;
  overflow-y: auto;
  max-height: 130px; /* 留出padding空间 */
  outline: none; /* 移除焦点时的默认边框 */
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: #272848;
  text-align: left;
  font-style: normal;
  text-transform: none;
  word-wrap: break-word;
  padding: 5px 0; /* 添加一些内边距 */
}

.chat-comment-edit:empty:not(:focus)::before {
  content: "Type a message...";
  color: #B0B3BE;
}

.submit {
  cursor: pointer;
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: #000;
  text-align: center;
  line-height: 32px;
  display: flex; /* 添加flex布局 */
  align-items: center; /* 垂直居中 */
  justify-content: center; /* 水平居中 */
  flex-shrink: 0; /* 防止被压缩 */
}

@media (max-width: 1000px) {
  .chat-title {
    padding: 0 10px;
  }

  .chat-title:deep(.n-flex) {
    gap: 10px !important;
  }

  .chat-title:deep(.btn) {
    padding: 0 10px !important;
    font-size: 12px !important;
    height: 30px !important;
    line-height: 30px !important;
  }

  .message-timer {
    margin-top: 0;
    margin-bottom: 0;
  }
}

</style>