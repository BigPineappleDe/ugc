<!--
User: xuqing
Date: 23:33
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->


<script setup>
import {onMounted, onUnmounted, ref, watch} from "vue"
import {useRoute} from "vue-router"
import {ArrowNarrowLeft} from "@vicons/tabler"
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import Chat from "./Chat.vue"
import Contacts from "./Contacts.vue";


const chatRef = ref(null)

const route = useRoute()

const activeId = ref(0)
const userId = ref(0)
const msgStore = useMsgStoreHook()
const handleChangeRoom = (roomId, uid) => {
  activeId.value = roomId
  userId.value = uid
  if (isMobile.value) {
    nowNode.value = 'chat'
  }
}

watch(() => route.name, (val) => {
  msgStore.setShow(false)
})


// 响应式数据判断是否为手机设备
const isMobile = ref(false)

// 判断是否为手机设备
const checkIsMobile = () => {
  isMobile.value = window.innerWidth <= 1000
}

// 初始化检查
onMounted(() => {
  checkIsMobile()
  // 监听窗口大小变化
  window.addEventListener('resize', checkIsMobile)
})

// 组件卸载时移除事件监听
onUnmounted(() => {
  window.removeEventListener('resize', checkIsMobile)
})

const nowNode = ref('contacts')

const checkNodeDisplay = (node) => {
  if (!isMobile.value) {
    return true
  }
  return node === nowNode.value
}

const handleChangeChatData = ()=>{
  if (!chatRef.value)  return
  chatRef.value.reload()
}

</script>

<template>
  <div class="edit-container">
    <div class="header">
      <div class="back" @click="msgStore.setShow(false)">
        <n-space>
          <n-icon size="22px">
            <ArrowNarrowLeft/>
          </n-icon>
          Return
        </n-space>
      </div>
    </div>
    <div class="content">
      <div class="contacts" v-if="checkNodeDisplay('contacts')">
        <Contacts @changeRoomCallback="handleChangeRoom" @changeRoomChatCallback="handleChangeChatData"/>
      </div>
      <div class="chat" v-if="checkNodeDisplay('chat')">
        <Chat :roomId="activeId" :userId="userId" ref="chatRef"/>
      </div>
    </div>
  </div>
</template>

<style scoped>
.edit-container {
  width: 100%;
  max-width: 1200px;
  height: auto;
  margin: 0 auto;
}

.header {
  width: 100%;
  height: 80px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.back {
  cursor: pointer;
  font-size: 32px;
  color: #6d6d75;
}


.content {
  width: 100%;
  height: calc(100vh - 245px);
  overflow: auto;
  border: 1px solid #ECECEC;
  border-radius: 12px;
  display: flex;
}


.contacts {
  flex-basis: 310px;
  flex-grow: 1;
  max-width: 310px;
  background: #fff;
}

.chat {
  flex-basis: 890px;
  flex-grow: 1;
  max-width: 890px;
  background: #F5F5F5;
}

@media (max-width: 1000px) {

  .edit-container {
    width: 90%;
  }

  .header {
    height: 80px;
  }

  .content {
    margin-top: 0;
    height: calc(100vh - 150px);
  }

  .contacts {
    max-width: 100%;

  }
}

</style>