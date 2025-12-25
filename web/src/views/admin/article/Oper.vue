<!--
User: xuqing
Date: 00:36
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps,defineEmits} from "vue"
import {useMessage} from "naive-ui"
import {questionAdminAPI} from "@/api/modules/question.js"

const emits = defineEmits(['callback'])

const message = useMessage()

const props = defineProps({
  item: {
    type: Object,
    default: {}
  }
})

const handleClick = async (type) => {

  try {
    await questionAdminAPI.editStatus(props.item.question_id,type)
    message.success('Success')
    emits('callback')
  }catch (e){
    message.error(e.errMsg)
  }
}

</script>

<template>
  <n-card title="Review">
    <n-space v-if="props.item.status===0">
      <n-button type="success" @click="handleClick('pass')">Pass</n-button>
      <n-button type="error" @click="handleClick('reject')">Reject</n-button>
      <n-button color="#999" @click="handleClick('hidden')">Hidden</n-button>
    </n-space>
    <div v-else>{{props.item.status===1?'Pass':'Reject'}}</div>
  </n-card>
</template>

<style scoped>

</style>