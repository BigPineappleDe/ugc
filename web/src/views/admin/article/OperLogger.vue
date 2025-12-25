<!--
User: xuqing
Date: 00:41
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, ref, onMounted} from "vue"
import {useMessage} from "naive-ui"
import {operLoggerAPI} from "@/api/modules/operLogger.js"

const message = useMessage()

const props = defineProps({
  item: {
    type: Object,
    default: {}
  }
})

const list = ref([])

const getList = async () => {
  try {
    const {data} = await operLoggerAPI.get("ugc_questions", props.item.question_id)
    list.value = data
  } catch (e) {
    message.error(e.errMsg)
  }
}

onMounted(() => {
  getList()
})

</script>

<template>
  <n-card title="Operation Log">
    <div class="body">
      <p v-for="item in list">[{{item.action_time}}] {{item.operator.username}}: {{item.action_content}} - {{item.description}}</p>
    </div>
  </n-card>
</template>

<style scoped>
.body {
  height: 50px;
  overflow-y: auto;
  background: #eee;
  padding: 20px;
  border-radius: 10px;
}
</style>