<!--
User: xuqing
Date: 22:20
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {reactive, ref, onMounted, watch} from "vue"
import Tabs from "@/components/tab/Tabs.vue"
import {noticeAPI} from "@/api/modules/notice.js"
import {useMessage} from "naive-ui"
import SystemNotice from "./system/Index.vue"
import CommentNotice from "./comment/Index.vue"
import EyeSVG from "@/assets/icons/eye.svg";
import Button from "@/components/button/Button.vue";
import Email3SVG from "@/assets/icons/email-1.svg"
import DeleteSVG from "@/assets/icons/delete.svg"
import {useSysStoreHook} from "@/stores/modules/sys.js";
const sysStore = useSysStoreHook()
const message = useMessage()

const searchForm = reactive({
  page: 1,
  page_size: 10,
  type: "all",
})

const onChangeTab = async (val) => {
  searchForm.page = 1
  searchForm.type = val
  list.value = await getList()
}

const list = ref([])
const is_end = ref(false)
const lock = ref(false)
const total = ref(0)
const handleLoad = async () => {
  if (is_end.value) return
  if (lock.value) return
  lock.value = true
  searchForm.page += 1
  const data = await getList()
  if (data && data.length > 0) {
    list.value.push(...data)
  } else {
    is_end.value = true
  }
  lock.value = false
}

const getList = async () => {
  try {
    const {data} = await noticeAPI.list(searchForm)
    if (!data) {
      total.value = 0
      return []
    }
    total.value = data.total
    return data.data
  } catch (e) {
    message.error(e.errMsg)
    return []
  }
}

const handleRemove = async () => {
  try {
    await noticeAPI.remove()
    list.value = await getList()
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleAllRead = async () => {
  try {
    await noticeAPI.allRead()
    sysStore.setBadge({})
    message.success("All read")
    list.value = await getList()
  } catch (e) {
    message.error(e.errMsg)
  }
}

onMounted(async () => {
  list.value = await getList()
})
</script>

<template>
  <n-infinite-scroll :distance="10" @load="handleLoad">
    <div class="comment-container">
      <div class="comment-title">Notification Center</div>
      <Tabs
          :style="{marginTop: '24px',marginBottom: '24px'}"
          default-value="all"
          :value="searchForm.type"
          @on-change-callback="onChangeTab"
          :list="[{key:'all',value:'All'},{key:'chat',value:'Comment'},{key:'comment',value:'Mentioned'},{key:'report',value:'Report and Feedback'}]">
        <template #suffix>
          <n-flex align="center" :size="30">
            <Email3SVG style="cursor: pointer" @click="handleAllRead()"/>
            <DeleteSVG style="cursor: pointer" @click="handleRemove()"/>
          </n-flex>
        </template>
      </Tabs>
      <n-flex style="margin-top: 30px;margin-bottom: 30px">
        <div class="comment-desc">There are a total of <span class="comment-desc-count">{{ total }}</span> items</div>
        <Button background="#F3F3F3" color="#272848" height="30px" font-size="14px" v-if="false">
          <EyeSVG style="margin-right: 5px"/>
          Mark as read
        </Button>
      </n-flex>
      <template v-for="item in list">
        <SystemNotice v-if="item.type==='system'" :item="item"/>
        <CommentNotice v-else :item="item"/>
      </template>
    </div>
  </n-infinite-scroll>
</template>

<style scoped>
.comment-container {
  width: 100%;
  height: auto;
  margin-top: 35px;
}

.comment-title {
  font-weight: 400;
  font-size: 32px;
  color: #272848;
  line-height: 32px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}


.comment-desc {
  font-weight: bold;
  font-size: 18px;
  color: #272848;
  line-height: 30px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.comment-desc-count {
  color: #1AA3A3;
}

@media (max-width: 1000px) {
  .comment-container{
    width: 95%;
    margin: 0 auto;
    padding-top: 40px;
  }
  .comment-title {
    font-size: 24px;
    line-height: 24px;
  }
}
</style>