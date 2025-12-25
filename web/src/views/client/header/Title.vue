<!--
User: xuqing
Date: 12:38
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {watch, ref} from "vue"
import EditOutline from "@/assets/icons/edit-1.svg"
import Edit2Outline from "@/assets/icons/edit-2.svg"
import NoticeOutline from "@/assets/icons/notice-1.svg"
import Notice2Outline from "@/assets/icons/notice-2.svg"
import Comment5Outline from "@/assets/icons/comment-5.svg"
import {useRoute, useRouter} from "vue-router"
import {useUserStoreHook} from "@/stores/modules/user.js"
import Button from "@/components/button/Button.vue"
import UserIcon from "@/components/user/Icon.vue"
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import Popover from "@/components/popover/Popover.vue"
import {useSysStoreHook} from "@/stores/modules/sys.js"
import Search from "./Search.vue"

const sysStore = useSysStoreHook()

const userRemoveCount = ref(sysStore.badge)

watch(() => sysStore.badge, (val) => {
  userRemoveCount.value = val
})

const msgStore = useMsgStoreHook()

const userStore = useUserStoreHook()

const route = useRoute()

const router = useRouter()

const headback = ref(route.meta.headback)

const options = ref([
  {
    label: 'Profile',
    url: '/info/' + userStore.user?.user_id,
  },
  {
    label: 'Settings',
    url: '/setting',
  },
  {
    label: 'Favorites',
    url: '/info/' + userStore.user?.user_id + "?type=event",
  },
  {
    label: 'Collections',
    url: '/info/' + userStore.user?.user_id + "?type=collect",
  },
  {
    label: 'Sign Out',
    key: 'signout',
  }
])

const handleUser = () => {
  router.push('/info/' + userStore.user.user_id)
}

const handleComment = () => {
  msgStore.setShow(true)
}

watch(() => route.meta.headback, (val) => {
  headback.value = val
})


const handleGo = (url)=>{
  console.log(1234)
  router.push(url)
  msgStore.setShow(false)

}

const handleClickOption = (row)=>{
  if (row.key && row.key==="signout"){
    userStore.logout()
    return
  }
  router.push(row.url)
}

</script>

<template>
  <div :class="'header-container'+(headback?' black':'')">
    <div class="logo-search">
      <n-text class="logo" @click="router.push('/')">Origin Club</n-text>
      <Search />
    </div>
    <div class="btn-body">
      <div class="btn-icon">
        <div @click="handleGo('/detail/edit')" class="btn-icon-body">
          <Edit2Outline v-if="headback" class="icon-edit"/>
          <EditOutline v-else class="icon-edit"/>
        </div>
        <div @click="handleGo('/notice')" class="btn-icon-body">
          <Notice2Outline v-if="headback" class="icon-bell"/>
          <NoticeOutline v-else class="icon-bell"/>
          <div v-if="userRemoveCount?.notice_count>0" class="btn-icon-red"></div>
        </div>
        <div @click="handleComment" class="btn-icon-body">
          <Comment5Outline class="icon-comment"/>
          <div v-if="userRemoveCount?.chat_count>0" class="btn-icon-red"></div>
        </div>
      </div>
      <div class="btn-all">
        <Button v-if="!userStore.user" @click="handleGo('/login')">Log in</Button>
        <Popover v-else placement="bottom">
          <template #default>
            <UserIcon @click="handleUser" :url="userStore.user?.avatar_url" :size="45"></UserIcon>
          </template>
          <template #content>
            <div class="user-option">
              <div class="user-options" v-for="item in options"
                   @click="handleClickOption(item)"
                   :style="{borderTop:item?.key==='signout'?'1px solid #EBEBEB':'none' }">
                {{ item.label }}
              </div>
            </div>
          </template>

        </Popover>
      </div>
    </div>
  </div>
</template>

<style scoped>
.header-container {
  height: 120px;
  padding: 0 140px 0 140px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.black {
  color: #fff !important;
  background: #000;
}

.black > .logo-search > .logo {
  color: #fff !important;
  background: #000;
}

.black > .logo-search > .search {
  background: rgba(243, 243, 243, 0.47) !important;
  color: #fff;
}

.black > .logo-search > .search:deep(.n-input__input-el) {
  color: #fff;
}

.logo-search {
  display: flex;
  gap: 32px;
  align-items: center;
  flex: 1;
  min-width: 0;
  height: 120px;
}

.logo {
  min-width: 120px;
  width: fit-content;
  font-weight: bold;
  font-size: 56px;
  color: var(--font-color-black1);
  line-height: 1.2;
  text-align: left;
  font-style: normal;
  text-transform: none;
  flex-shrink: 0;
  align-self: center;
  cursor: pointer;

  /* 添加以下属性优化跨平台渲染 */
  -webkit-font-smoothing: antialiased;
  -moz-osx-font-smoothing: grayscale;
  text-rendering: optimizeLegibility;
  font-feature-settings: "liga" 0; /* 禁用连字以保证一致 */
}



.btn-body {
  display: flex;
  gap: 40px;
  height: 120px;
  align-items: center;
}

.btn-icon {
  display: flex;
  gap: 30px;
}

.icon-edit, .icon-bell, .icon-comment {
  width: 44px;
  height: 44px;
  cursor: pointer;
}

.btn-all {
  display: flex;
  gap: 16px;
}

.user-name {
  font-family: var(--font-family-btn), serif;
  color: #272848;
  font-size: 16pt;
  line-height: 44px;
}

.user-down {
  width: 10pt;
  height: 10pt;
  margin-top: 15px;
}

.black :deep(.user-name,.user-down) {
  color: rgba(255, 255, 255, 0.8) !important;
}

.user-container {
  cursor: pointer;
}

.user-option {
  padding: 8px;
}

.user-options {
  padding: 8px;
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 18px;
  color: #8C8C8C;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  width: 150px;
}

.user-options:hover {
  color: #1AA3A3;
  cursor: pointer;
}

.btn-icon-body {
  position: relative;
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

@media (max-width: 1300px) {
  .logo-search {
    gap: 16px !important;
  }

  .btn-body {
    gap: 16px !important;
  }

  .btn-icon {
    gap: 16px !important;
  }
}


@media (max-width: 1200px) {
  .header-container {
    padding: 0 20px 0 20px;
  }
}
</style>