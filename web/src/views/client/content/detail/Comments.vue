<!--
User: xuqing
Date: 10:44
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, watch, defineProps, onMounted, defineExpose, defineEmits} from "vue"
import {answerAPI} from "@/api/modules/answer.js"
import SelectButton from "@/components/select/Button.vue";
import {useMessage} from "naive-ui";
import CommentItem from "./CommentItem.vue"

const emits = defineEmits(['handleCommentCallback'])

const props = defineProps({
  questionId: {
    type: Number,
    default: 0
  }
})

const searchForm = ref({
  type: "most_recent",
  question_id: parseInt(props.questionId),
  parent_id: 0
})

const message = useMessage()

const list = ref([])

const status = ref(true)

const getAnswerList = async (parentId = 0) => {
  if (!searchForm.value.question_id) return
  status.value = false
  searchForm.value.parent_id = parentId
  try {
    const {data} = await answerAPI.getList(searchForm.value)
    list.value = data
  } catch (e) {
    message.error(e.errMsg)
  } finally {
    status.value = true
  }
}

const handlerInit = () => {
  getAnswerList()
}

const commentTypes = ref([
  {
    label: "Most relevant",
    value: "most_relevant"
  },
  {
    label: "Most recent",
    value: "most_recent"
  }
])


const handleUpdateAnswerType = (val) => {
  searchForm.value.type = val
  getAnswerList()
}

const handleCommentCallback = (target) => {
  emits('handleCommentCallback', target)
}

onMounted(() => {
  getAnswerList()
})

watch(() => props.questionId, (val) => {
  searchForm.value.question_id = parseInt(val)
  getAnswerList()
})

defineExpose({
  handlerInit
})

</script>

<template>
  <div class="comment-body">
    <n-flex class="comment-item" :size="16">
      <div class="comment-length">{{ `${list ? (list.length) : 0} Comments` }}</div>
      <SelectButton :value="searchForm.type" :options="commentTypes" @update="handleUpdateAnswerType"/>
    </n-flex>
    <div class="comment-list">
      <CommentItem @commentCallback="handleCommentCallback" @likeCallback="handlerInit()" :sort="searchForm.type" v-for="it in list" :item="it"/>
    </div>
  </div>
</template>

<style scoped>

.comment-body {
  width: calc(100% - 50px);
  height: auto;
  margin: 0 auto;
}

.comment-length {
  font-size: 28px;
  font-weight: bold;
}

.comment-list {
  width: 100%;
  height: auto;
  margin-top: 54px;
  margin-bottom: 40px;
}

@media (max-width: 1000px) {
  .comment-body{
    width: 100%;
  }

  .comment-length {
    font-size: 18px;
  }

  .comment-item:deep(.btn) {
    height: 30px!important;
    line-height: 30px!important;
    padding: 0 10px !important;
    font-size: 12px!important;
  }

  .comment-list{
    margin-top: 34px;
    margin-bottom: 20px;
  }
}
</style>