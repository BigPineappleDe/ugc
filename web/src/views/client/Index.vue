<!--
User: xuqing
Date: 00:41
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import HeaderComponent from "./header/Index.vue"
import Footer from "./footer/Index.vue"
import Ws from "../websocket/Index.vue"
import Recommended from "./content/recommended/Index.vue"
import {useRoute, useRouter} from "vue-router"
import {useMsgStoreHook} from "@/stores/modules/msg.js"
import MessageComponent from "./message/Index.vue"
import ChatPlatSVG from "@/assets/icons/chat-plat.svg"
import {useSysStoreHook} from "@/stores/modules/sys.js"
import AddSharp from "@/assets/icons/add1019.svg"
import {onMounted, watch, ref, nextTick} from "vue"

const router = useRouter()

const sysStore = useSysStoreHook()
const msgStore = useMsgStoreHook()

const route = useRoute()

const bgColor = ref("#fff")

watch(() => sysStore.tmpl, () => {
  bgColor.value = sysStore.tmpl.bgColor
}, {deep: true})

</script>

<template>
  <n-space id="client-body" vertical size="large">
    <n-layout>
      <n-layout-header>
        <HeaderComponent/>
      </n-layout-header>
      <n-layout-content class="client-content" :style="{backgroundColor:bgColor}">
        <MessageComponent v-if="msgStore.show"/>
        <div v-else>
          <div :class="route.name!=='Topic'?'client-content-main':'client-content-topic'">
            <router-view/>
          </div>
          <Recommended v-if="route.name==='Detail'"/>
          <div class="affix" v-if="route.name==='Home' && sysStore.isMobile">
            <ChatPlatSVG v-if="false"/>
            <AddSharp @click="router.push('/detail/edit')"/>
          </div>
        </div>
      </n-layout-content>
      <n-layout-footer>
        <Footer v-if="!msgStore.show"/>
      </n-layout-footer>
    </n-layout>
  </n-space>
  <Ws/>
</template>

<style scoped>
#client-body {
  width: 100%;
  height: auto;
}

.affix {
  position: fixed;
  z-index: 1000;
  right: 20%;
  bottom: 200px;
  background: transparent;
  border-radius: 5px;
}

.client-content {
  padding-top: 30px;
  height: auto;
}

@media (max-width: 1000px) {
  .client-content {
    padding-top: 0;
    margin-top: 68px;
  }

  .affix {
    display: flex;
    align-items: center;
    justify-content: center; /* 水平居中 */
    right: 20px;
    bottom: 80px;
  }

}

.client-content-main {
  width: calc(100% - 10px);
  max-width: calc(800px - 10px);
  padding-left: 5px;
  padding-right: 5px;
  height: auto;
  margin: 0 auto;
}

@media (max-width: 768px) {
  .client-content-main {
    width: 90%;
  }
}

.client-content-topic {
  width: calc(100% - 10px);
  max-width: calc(1200px - 10px);
  padding-left: 5px;
  padding-right: 5px;
  height: auto;
  margin: 0 auto;
}

</style>