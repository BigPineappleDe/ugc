<!--
User: xuqing
Date: 00:48
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, onMounted, defineEmits, watch, defineExpose} from "vue"
import {useMessage} from "naive-ui"
import NoteSVG from "@/assets/icons/note-edit.svg"
import SearchSVG from "@/assets/icons/search.svg"
import Tabs from "@/components/tab/Tabs.vue"
import UserIcon from "@/components/user/Icon.vue"
import {roomAPI} from "@/api/modules/room.js"
import {messageAPI} from "@/api/modules/message.js"
import {formatTimeOrDate, sleep} from "@/utils/base.js"
import SearchUserModal from "@/views/client/message/SearchUserModal.vue";
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import {useSysStoreHook} from "@/stores/modules/sys.js"
import {useUserStoreHook} from "@/stores/modules/user.js"

const message = useMessage()

const userStore = useUserStoreHook()

const sysStore = useSysStoreHook()

const chatCount = ref(0)

watch(() => sysStore.badge, async (val) => {
  if (!val) return
  if (val.chat_count !== chatCount.value) {
    const oldCount = chatCount.value
    chatCount.value = val.chat_count

    // 只有当聊天数量增加时才刷新列表
    if (val.chat_count > oldCount) {
      await getList()
      await handleCheckIsActive()
    }
  }
}, {deep: true})

const msgStore = useMsgStoreHook()

const emits = defineEmits(["changeRoomCallback", 'changeRoomChatCallback'])

const active = ref(undefined)
const list = ref([])

const onChangeTab = (val) => {
  console.log(val)
}

const getList = async () => {
  try {
    const {data} = await roomAPI.list()
    list.value = data
    if (data && data.length > 0) {
      if (msgStore.tmpSendUserId) {
        await handleChangeRoom(msgStore.tmpSendUserId)
        await msgStore.clearTmp()
      }
      for (let i = 0; i < data.length; i++) {
        const unreadCountResult = await messageAPI.getUnreadCount(list.value[i].room_id)
        list.value[i].unread_count = unreadCountResult.data
        const lastContentResult = await messageAPI.getLastContent(list.value[i].room_id)
        list.value[i].last_content = lastContentResult.data
      }
    }
  } catch (e) {
    console.log(e)
  }
}

const getUserName = (user) => {
  return user.nickname || user.contact.username
}

const handleCheckIsActive = async () => {
  if (!active.value) return
  const find = list.value.find(item => item.contact.user_id === active.value)
  if (!find) return;
  await sleep(1)
  find.unread_count = 0
  emits('changeRoomChatCallback')
}

const handleChangeRoom = async (user_id) => {
  if (user_id===userStore.user.user_id){
      message.error('Cannot send message to yourself')
     return
  }
  active.value = user_id
  const find = list.value.find(item => item.contact.user_id === user_id)
  if (!find) {
    await getList()
    await handleChangeRoom(user_id)
    return
  }
  find.unread_count = 0
  if (chatCount.value > 0) chatCount.value -= 1
  emits('changeRoomCallback', find.room_id, user_id)
}

const showSearchUserModal = ref(false)

const handleClickCallback = async (userId) => {
  await handleChangeRoom(userId)
  await getList()
}


onMounted(() => {
  getList()
})

</script>

<template>
  <div class="contacts-container">
    <n-flex class="title-body" justify="space-between">
      <div class="title">Message</div>
      <NoteSVG style="cursor: pointer" @click="showSearchUserModal=true"/>
    </n-flex>
    <div class="search">
      <n-input size="large" round placeholder="Search">
        <template #prefix>
          <SearchSVG/>
        </template>
      </n-input>
    </div>
    <Tabs
        class="tabs"
        justify-content="space-evenly"
        default-value="all"
        @on-change-callback="onChangeTab"
        :list="[{key:'all',value:'All'},{key:'direct',value:'Direct'},{key:'unread',value:'Unread'}]"/>
    <div class="list">
      <n-flex
          v-for="u in list" :size="18"
          :class="'item'+(u.contact.user_id===active?' active':'')"
          align="center"
          @click="handleChangeRoom(u.contact.user_id)">
        <div class="user-icon-body">
          <UserIcon :url="u.contact.avatar_url"/>
          <div v-if="u.unread_count>0" class="user-icon-unread">{{ u.unread_count }}</div>
        </div>
        <div class="userinfo-body">
          <n-flex :size="18" class="username-body" justify="space-between">
            <div class="username">{{ getUserName(u) }}</div>
            <div class="timer">{{ formatTimeOrDate(u.last_chat_at) }}</div>
          </n-flex>
          <div class="message">
            {{ u.last_content }}
          </div>
        </div>
      </n-flex>
    </div>
  </div>
  <SearchUserModal :showModalStatus="showSearchUserModal" @close="showSearchUserModal=false"
                   @clickCallback="handleClickCallback"/>
</template>

<style scoped>
.contacts-container {
  width: 100%;
  height: 100%;
}

.title-body {
  padding: 25px;
}

.title {
  font-weight: 400;
  font-size: 26px;
  color: #272848;
  line-height: 26px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.search {
  padding: 0 25px;
}

.search:deep(.n-input) {
  background: #F3F3F3 !important;
  caret-color: #000 !important;
}

.search :deep(.n-input__border) {
  border: none;
}

.tabs {
  padding-top: 30px;
}

.list {
  width: 100%;
  height: calc(100% - 222px);
  overflow-y: auto;
}

.item {
  padding-left: 25px;
  padding-right: 12px;
  height: 60px;
}

.item:hover {
  cursor: pointer;
  background: #f3f3f3;
}

.active {
  background: #f3f3f3;
}

.userinfo-body {
  flex: 1;
  min-width: 0;
}

.username {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 14px;
  color: #272848;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.message {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 8px;
  color: #717991;
  line-height: 20px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  overflow: hidden; /* 隐藏溢出内容 */
  text-overflow: ellipsis; /* 显示省略号 */
  white-space: nowrap; /* 不换行 */
  width: 100%;
}

.timer {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 8px;
  color: #717991;
  line-height: 20px;
  text-align: right;
  font-style: normal;
  text-transform: none;
}

.user-icon-body {
  position: relative;
}

.user-icon-unread {
  position: absolute;
  top: -4px;
  right: -6px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: red;
  text-align: center;
  line-height: 16px;
  font-size: 12px;
  color: #fff;
  font-family: var(--font-family-btn), serif;
  font-weight: 500;
  font-style: normal;
  text-transform: none;
}

@media (max-width: 1000px) {
  .title-body {
    padding: 15px;
  }

  .tabs {
    padding-top: 10px;
  }

  .list {
    height: calc(100% - 170px);
  }
}

</style>