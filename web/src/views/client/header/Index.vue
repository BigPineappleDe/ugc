<!--
User: xuqing
Date: 09:47
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, onMounted, onUnmounted} from 'vue'
import HeaderTitle from "./Title.vue";
import HeaderMenu from "./Menu.vue";
import {useMsgStoreHook} from "@/stores/modules/msg.js";
import MobleHeader from "./Moble.vue"
import {sysAPI} from "@/api/modules/sys.js"
import {useSysStoreHook} from "@/stores/modules/sys.js";
import {useUserStoreHook} from "@/stores/modules/user.js";
import {useRoute} from "vue-router"

const route = useRoute()

const sysStore = useSysStoreHook()
const userStore = useUserStoreHook()
const msgStore = useMsgStoreHook()

const getBadgeData = async () => {
  if (!userStore.token) return
  // 定时刷新角标
  setInterval(async () => {
    const {data} = await sysAPI.getUserRemind()
    sysStore.setBadge(data)
  }, 1000 * 5)

}

const isShowMenu = () => {
  if (msgStore.show) {
    return false
  } else {
    if (route.meta.menuShow !== undefined) {
      return route.meta.menuShow
    }
    return true
  }
}

// 初始化检查
onMounted(() => {
  getBadgeData()
})

</script>

<template>
  <div v-if="!sysStore.isMobile">
    <HeaderTitle/>
    <HeaderMenu v-if="isShowMenu()"/>
  </div>
  <MobleHeader v-else/>
</template>

<style scoped>

</style>