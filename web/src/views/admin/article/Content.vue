<!--
User: xuqing
Date: 23:57
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, onMounted, watch} from "vue"
import {} from "naive-ui"
import {questionAPI} from "@/api/modules/question.js"

const content = ref('')

const init = async () => {
  const {data} = await questionAPI.get({question_id: props.item.question_id})
  content.value = data.text_content
}


const props = defineProps({
  item: {
    type: Object,
    default: {}
  }
})

onMounted(() => {
  init()
})

watch(() => props.item, () => {
  init()
})

</script>

<template>
  <n-card class="content-body" title="Content">
    <h3>{{ props.item.title }}</h3>
    <p>Author: {{ props.item.author.username }} | Submit At: {{ props.item.created_at }}</p>
    <div class="content" v-html="content"></div>
  </n-card>
</template>

<style scoped>
.content {
  padding: 10px;
  border-radius: 20px;
  border: 2px solid #eee;
  margin-top: 5px;
  max-height: 500px;
  overflow-y: auto;
}

.content:deep(img) {
  width: 100%;
}
</style>