<!--
User: xuqing
Date: 10:13
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, onMounted, watch, onBeforeUnmount} from "vue"
import {NInput} from "naive-ui";
import SearchOutline from "@/assets/icons/search.svg";
import {categoryAPI} from "@/api/modules/category.js"
import {useRoute, useRouter} from "vue-router"
import Button from "@/components/button/Button.vue"
import {useUserStoreHook} from "@/stores/modules/user.js"
import ChatPlatSVG from "@/assets/icons/chat-plat-mob.svg"
import SearchBlackSVG from "@/assets/icons/search1019.svg"
import NoticeOutline from "@/assets/icons/Bell1019.svg";
import MenuOutline from "@/assets/icons/BarsSort1019.svg";
import Comment4Outline from "@/assets/icons/comment-4.svg";
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import {useSysStoreHook} from "@/stores/modules/sys.js";
import UserIcon from "@/components/user/Icon.vue"
import Search from "./Search.vue"


const sysStore = useSysStoreHook()

const userRemoveCount = ref(sysStore.badge)

watch(() => sysStore.badge, (val) => {
  userRemoveCount.value = val
})

const route = useRoute()
const router = useRouter()
const userStore = useUserStoreHook()
const msgStore = useMsgStoreHook()

const showMenu = ref(false)

const setMenu = (url = undefined) => {
  msgStore.setShow(false)
  if (url) {
    router.push(url)
  } else {
    showMenu.value = !showMenu.value
  }
}


const categoryList = ref([])
const getCategoryList = async () => {
  try {
    const {data} = await categoryAPI.get({is_client: 1})
    categoryList.value = data
  } catch (e) {
    console.log(e)
  }
}

const handleLogout = async () => {
  await userStore.logout()
  await router.push('/login')
}


const handleComment = () => {
  showMenu.value = false
  msgStore.setShow(true)
}

const searchContent = ref("")


onMounted(() => {
  getCategoryList();
})

watch(() => route.path, () => {
  showMenu.value = false
})
watch(() => route.query, () => {
  showMenu.value = false
})


const searchStatus = ref(false)
const openSearch = (event) => {
  event.stopPropagation();
  searchStatus.value = true
  showMenu.value = false
}
const searchRef = ref(null)
const handleClickOutside = (event) => {
  // 只有在搜索状态开启时才处理点击外部事件
  if (searchStatus.value && searchRef.value && !searchRef.value.contains(event.target)) {
    // 点击了 menu-search 外部
    searchStatus.value = false
  }
}


const addClickOutsideListener = () => {
  document.addEventListener('click', handleClickOutside)
}

const removeClickOutsideListener = () => {
  document.removeEventListener('click', handleClickOutside)
}


// 监听 searchStatus 的变化
watch(() => searchStatus.value, (newVal) => {
  if (newVal) {
    // 开启搜索时添加监听器
    nextTick(() => {
      addClickOutsideListener()
    })
  } else {
    // 关闭搜索时移除监听器
    removeClickOutsideListener()
  }
})

// 组件卸载时确保移除监听器
onBeforeUnmount(() => {
  removeClickOutsideListener()
})
</script>

<template>
  <div class="moble-container">
    <div>
      <div class="menu-body" v-if="!searchStatus">
        <div class="menu-logo" @click="router.push('/')">Origin Club</div>
        <n-flex>
          <div class="menu-btn" @click="openSearch">
            <SearchBlackSVG/>
          </div>
          <div @click="setMenu('/notice')" class="btn-icon-body">
            <NoticeOutline @click="router.push('/notice')"/>
            <div v-if="userRemoveCount?.notice_count>0" class="btn-icon-red"></div>
          </div>
          <div class="menu-btn" @click="setMenu()">
            <MenuOutline/>
          </div>
        </n-flex>
      </div>
      <div v-else class="menu-logo-search" ref="searchRef">
        <Search :close="true" @closeCallback="searchStatus=false"/>
      </div>
    </div>
    <div class="menu-target" v-if="showMenu">
      <div class="user-info">
        <Button
            v-if="!userStore.user"
            @click="router.push('/login')"
            height="35px" fontSize="14px">
          Log in
        </Button>
        <n-flex v-else align="center" justify="space-between">
          <n-flex align="center" justify="space-between">
            <UserIcon :url="userStore.user.avatar_url"/>
            <div class="user-info-name">{{ userStore.user.nickname }}</div>
          </n-flex>
          <Button
              @click="handleLogout"
              background="rgb(196, 203, 209)"
              color="#000"
              height="35px" fontSize="14px">
            Logout
          </Button>
        </n-flex>
      </div>
      <div class="menu-search">
        <n-input
            v-if="false"
            class="menu-search-input"
            v-model:value="searchContent"
            @keyup.enter="handleSearch"
            placeholder="What are you looking for?">
          <template #prefix>
            <SearchOutline class="search-icon"/>
          </template>
        </n-input>
        <Search/>
      </div>
      <div class="menu-list">
        <a :class="route.name==='Home'?'active':''" href="javascript:void(0)" @click="router.push('/home')">Home</a>
        <a :class="route.name==='Category' && route.params.name===item.category_name?'active':''"
           @click="router.push('/category/'+item.category_name)"
           v-for="item in categoryList" href="javascript:void(0)">{{ item.category_name }}</a>
      </div>
      <div class="btn-icon">
        <div @click="handleComment" class="btn-icon-body">
          <Comment4Outline @click="handleComment"/>
          <div v-if="userRemoveCount?.chat_count>0" class="btn-icon-red"></div>
        </div>
        <div class="btn-icon-body">
          <ChatPlatSVG/>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.moble-container {
  width: 100%;
  min-height: 48px;
  padding: 0 16px;
  position: fixed;
  top: 0;
  background: #fff;
  z-index: 1100;
  box-sizing: border-box;
  border-bottom: 1px solid #eee;
  box-shadow: 0 2px 10px rgba(0, 0, 0, 0.05);
}

.menu-body {
  width: 100%;
  display: flex;
  align-items: center;
  justify-content: space-between;
  box-sizing: border-box;
  padding: 12px 0;
}

.menu-logo-search {
  padding: 12px 0;
}

.menu-logo {
  font-weight: 800;
  font-size: 24px;
  color: #000;
  letter-spacing: -0.5px;
}

.menu-btn {
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 12px;
  transition: all 0.2s ease;
  cursor: pointer;
  color: #000;
}

.menu-btn:hover {
  transform: scale(1.05);
}

.menu-search {
  padding: 0 16px;
  margin-top: 20px;
  margin-bottom: 20px;
}

.menu-search-input {
  width: 100%;
  height: 44px;
  background: #f8f9fa;
  border-radius: 22px;
  border: 1px solid #e9ecef;
  transition: all 0.3s ease;
  color: #000;
}

.menu-search-input :deep(.n-input__input-el) {
  color: #000;
}

.menu-search-input :deep(.n-input__placeholder) {
  color: #888;
}


.menu-search-input :deep(.n-input__state-border) {
  display: none !important;
}

.menu-search-input :deep(.n-input.n-input__focus) {
  border-color: inherit !important;
  box-shadow: none !important;
}

.menu-search-input :deep(.n-input__input-el) {
  font-size: 15px !important;
  height: 44px !important;
  font-family: var(--font-family-btn), serif !important;
}

.menu-search-input :deep(.n-input__placeholder>span) {
  font-size: 15px !important;
  font-family: var(--font-family-btn), serif !important;
}

.menu-search-input :deep(.n-input__placeholder-inner) {
  font-size: 15px !important;
}

.menu-search-input :deep(.n-input__prefix) {
  margin-right: 12px !important;
  color: #888;
}

.menu-target {
  padding-top: 16px;
  padding-bottom: 16px;
  animation: slideDown 0.3s ease-out;
  background: #fff;
  overscroll-behavior: contain;
}

@keyframes slideDown {
  from {
    opacity: 0;
    transform: translateY(-10px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}

.menu-list {
  width: 100%;
  max-height: 300px;
  overflow-y: auto;
  border-radius: 12px;
}

/* 自定义滚动条样式 */
.menu-list::-webkit-scrollbar {
  width: 6px;
}

.menu-list::-webkit-scrollbar-track {
  background: #f8f9fa;
  border-radius: 3px;
}

.menu-list::-webkit-scrollbar-thumb {
  background: #888;
  border-radius: 3px;
}

.menu-list::-webkit-scrollbar-thumb:hover {
  background: #555;
}

.menu-list > a {
  display: block;
  color: #495057;
  text-decoration: none;
  padding: 14px 20px;
  border-radius: 12px;
  margin-bottom: 8px;
  font-size: 16px;
  font-weight: 500;
  transition: all 0.2s ease;
}

.menu-list > a:hover {
  background: #f8f9fa;
  color: #000;
  transform: translateX(4px);
}

.menu-list > a.active {
  background: #000;
  color: #fff !important;
  font-weight: 600;
}

.user-info {
  padding: 20px 16px 16px;
  border-top: 1px solid #eee;
  border-bottom: 1px solid #eee;
}

.user-info :deep(.btn) {
  width: 100%;
  height: 44px;
  font-size: 16px;
  font-weight: 500;
  border-radius: 12px;
}

.btn-icon {
  display: flex;
  justify-content: center;
  gap: 24px;
  padding: 16px 16px;
  border-top: 1px solid #eee;
  margin-top: 16px;
}

.btn-icon-body {
  position: relative;
  width: 40px;
  height: 40px;
  display: flex;
  align-items: center;
  justify-content: center;
}

.btn-icon-red {
  position: absolute;
  width: 12px;
  height: 12px;
  background: red;
  right: 5px;
  top: 5px;
  border-radius: 50%;
}
</style>