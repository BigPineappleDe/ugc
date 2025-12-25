<!--
User: xuqing
Date: 22:38
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import {ref, defineProps, computed, onMounted} from "vue"
import UserIcon from "./Icon.vue"
import Button from "@/components/button/Button.vue";
import {roomAPI} from "@/api/modules/room.js";
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import {useMessage} from "naive-ui"

const msgStore = useMsgStoreHook()
const message = useMessage()

const props = defineProps({
  userId: {
    type: Number,
    default: 0
  },
  username: {
    type: String,
    default: ''
  },
  avatar: {
    type: String,
    default: ''
  },
  fontSize: {
    type: String,
    default: '24px'
  },
  message: {
    type: Boolean,
    default: true
  },
  compact: {
    type: Boolean,
    default: false
  }
})

const handleShowMessage = async () => {
  const {code, msg} = await roomAPI.get(props.userId)
  if (code !== 200) {
    message.error(msg)
    return
  }
  msgStore.setShow(true,props.userId)
}

// 响应式控制
const windowWidth = ref(window.innerWidth)
const isMobileView = computed(() => windowWidth.value <= 1000)
const isCompact = computed(() => props.compact || isMobileView.value)

// CSS 自定义属性
const cssVariables = computed(() => {
  const compact = isCompact.value

  return {
    '--icon-size': compact ? '35px' : '45px',
    '--username-font-size': compact ? '16px' : '24px',
    '--button-width': compact ? '120px' : '150px',
    '--button-height': compact ? '35px' : 'auto',
    '--button-font-size': compact ? '12px' : '14px',
    '--button-padding': compact ? '0 10px' : '0 20px',
    '--button-radius': compact ? '35px' : '8px',
    '--item-padding-vertical': compact ? '8px' : '10px',
    '--item-gap': compact ? '8px' : '12px'
  }
})

const updateWidth = () => {
  windowWidth.value = window.innerWidth
}

onMounted(() => {
  window.addEventListener('resize', updateWidth)
})
</script>

<template>
  <n-flex align="center" justify="space-between" class="user-event" :style="cssVariables" :class="{ 'compact-mode': isCompact }">
    <n-flex align="center" :size="isCompact ? 8 : 12">
      <UserIcon :url="props.avatar" :size="isCompact ? 35 : 45"/>
      <div class="username">{{ props.username }}</div>
    </n-flex>
    <Button
        v-if="props.message"
        @click="handleShowMessage"
        :width="isCompact ? '120px' : '150px'"
        :height="isCompact ? '35px' : '35px'"
        background="#D3EA55"
        color="#272848"
    >
      Message
    </Button>
  </n-flex>
</template>

<style scoped>
.user-event {
  width: 100%;
  border-bottom: 1px solid #ECECEC;
  padding-bottom: var(--item-padding-vertical, 10px);
  padding-top: var(--item-padding-vertical, 10px);
  box-sizing: border-box;
}

.username {
  font-family: var(--font-family-btn), serif;
  font-size: var(--username-font-size, 24px);
  font-weight: 500;
  color: #000;
  box-sizing: border-box;
}

/* 移除媒体查询，完全通过 CSS 变量控制 */

/* 防止内容溢出 */
.user-event * {
  max-width: 100%;
  box-sizing: border-box;
}
</style>