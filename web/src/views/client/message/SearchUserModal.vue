<!--
User: xuqing
Date: 23:07
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>

import {watch, ref, defineProps, defineEmits, onMounted} from "vue"
import UserEvent from "@/components/user/Event.vue"
import SearchOutline from "@/assets/icons/search.svg";
import {NInput} from "naive-ui";
import {userAPI} from "@/api/modules/user.js"
import {roomAPI} from "@/api/modules/room.js";

const emit = defineEmits(['close', 'clickCallback'])

const props = defineProps({
  showModalStatus: {
    type: Boolean,
    default: false
  }
})

const showModal = ref(props.showModalStatus)

const searchUsername = ref('')

watch(() => props.showModalStatus, () => {
  showModal.value = props.showModalStatus
})

const searchLock = ref(null)
const handleSearchUserList = async () => {
  if (searchLock.value) {
    clearTimeout(searchLock.value)
    searchLock.value = null
  }
  searchLock.value = setTimeout(async () => {
    page.value = 1
    userList.value = await getUserList()
    clearTimeout(searchLock.value)
    searchLock.value = null
  })
}

const userList = ref([])

const page = ref(1)
const lock = ref(false)
const isEnd = ref(false)
const handleLoad = async () => {
  if (lock.value) return
  if (isEnd.value) return
  lock.value = true
  page.value += 1
  const data = await getUserList()
  if (data && data.length > 0) {
    data.forEach(item => {
      userList.value.push(item)
    })
    lock.value = false
    isEnd.value = false
  } else {
    isEnd.value = true
  }
}

const getUserList = async () => {
  const {data} = await userAPI.getUserList({
    username: searchUsername.value,
    page: page.value,
    page_size: 10
  })
  return data.list
}

const handleClickUser = async(userId)=>{
  await roomAPI.get(userId)
  await nextTick()
  emit('clickCallback',userId)
  emit('close')
}

onMounted(async () => {
  userList.value = await getUserList()
})

</script>

<template>
  <n-modal
      v-model:show="showModal"
      title="Search User"
      preset="card"
      :style="{width:'450px'}"
      @afterLeave="emit('close')">
    <template #default>
      <n-row :gutter="16">
        <n-col :span="24" style="padding-bottom:20px;border-bottom: 1px solid #ECECEC">
          <n-input
              class="search"
              @input="handleSearchUserList"
              v-model:value="searchUsername"
              placeholder="search username?">
            <template #prefix>
              <SearchOutline class="search-icon"/>
            </template>
          </n-input>
        </n-col>
        <n-col :span="24" style="max-height: 200px;overflow-y:auto ">
          <n-infinite-scroll :distance="10" @load="handleLoad">
            <!-- 竖着排列 -->
            <n-flex :size="0" wrap="wrap">
              <UserEvent
                  v-for="user in userList"
                  @click="handleClickUser(user.user_id)"
                  style="cursor: pointer"
                  :username="user.username"
                  :avatar="user.avatar_url"
                  :message="false"/>
            </n-flex>
          </n-infinite-scroll>
        </n-col>
      </n-row>
    </template>
  </n-modal>
</template>

<style scoped>

.search {
  max-width: 100%;
  min-width: 100px;
  height: 50px;
  line-height: 50px;
  background: #E9E9E9;
  border-radius: 36px;
  align-self: center;
}

/* 设置输入框字体大小 */
.search :deep(.n-input__input-el) {
  font-size: 16px !important;
  line-height: 24px !important;
  height: 50px;
  font-family: var(--font-family-btn), serif !important;
}

/* 更精确地设置 placeholder 样式 */
.search :deep(.n-input__placeholder>span) {
  font-size: 16px !important;
  line-height: 24px !important;
  font-family: var(--font-family-btn), serif !important;
}

.search :deep(.n-input__placeholder-inner) {
  font-size: 16px !important;
  line-height: 24px !important;
}

.search :deep(.n-input__prefix) {
  font-size: 16px !important;
  line-height: 24px !important;
  margin-right: 10px !important;
}


/* 移除边框 */
.search :deep(.n-input__border) {
  /*border: none;*/
}


.search :deep(.n-input__state-border) {
  display: none !important;
}

.search :deep(.n-input.n-input__focus) {
  border-color: inherit !important;
  box-shadow: none !important;
}

</style>