<!--
User: xuqing
Date: 10:44
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, onMounted, ref, defineEmits, watch} from "vue"
import defaultUserImage from "@/assets/images/default-user-bg2.png";
import {formatTime, sleep} from "@/utils/base.js"
import SupportSVG from "@/assets/icons/support.svg"
import Comment3SVG from "@/assets/icons/comment-3.svg"
import SelfItem from "./CommentItem.vue"
import {answerAPI} from "@/api/modules/answer.js"
import UserCard from "@/components/user/Card.vue"
import Popover from "@/components/popover/Popover.vue";
import Button from "@/components/button/Button.vue";

const env = import.meta.env

const emit = defineEmits(['commentCallback', 'likeCallback'])

const props = defineProps({
  item: {
    type: Object,
    default: () => {
      return {}
    }
  },
  sort: {
    type: String,
    default: "most_recent"
  }
})

watch(() => props.sort, (val) => {
  init()
})

const voteCount = ref(props.item.vote_count)

const getUserImage = (url) => {
  if (url) {
    // 获取当前域名
    const domain = window.location.origin
    return `${domain}${env.VITE_APP_BASE_API_KEY}/file/get.json?file_hash=${url}`
  }
  return defaultUserImage
}

const list = ref([])

const status = ref(true)

const init = async () => {
  status.value = false
  try {
    const {data} = await answerAPI.getList({
      question_id: props.item.question_id,
      parent_id: props.item.answer_id,
      type: "most_recent",
    })
    list.value = data
  } catch (e) {
    console.log(e)
  } finally {
    status.value = true
  }
}

const handleLike = async () => {
  try {
    await answerAPI.like({answer_id: props.item.answer_id})
    emit('likeCallback')
  } catch (e) {
    console.log(e)
  }
}

const handleComment = async () => {
  let answer_id = props.item.parent_answer_id
  if (answer_id === 0) {
    answer_id = props.item.answer_id
  }
  emit('commentCallback', {
    answer_id: answer_id,
    reply_by: props.item.author_id,
    reply_username: props.item.author.username,
    content: commentContent.value
  })
  commentContent.value = ''
  showCommentNode.value = false
  await sleep(1)
  emit('likeCallback')
  await init()
}

const handleChildComment = (target) => {
  emit('commentCallback', target)
}

const handleChildLike = async () => {
  await init()
}

const showCommentNode = ref(false)
const commentContent = ref('')
const focusInputStatus = ref(false)
onMounted(() => {
  if (props.item.child_count > 0) init()
})

watch(() => props.item, (val) => {
  voteCount.value = val.vote_count
})

</script>

<template>
  <div class="comment-container">
    <n-flex class="comment-userinfo" :size="12">
      <n-flex :size="12">
        <Popover trigger="hover" placement="bottom">
          <template #default>
            <div class="userinfo"
                 :style="{backgroundImage: `url(${getUserImage(props.item.author?.avatar_url)})`}"></div>
          </template>
          <template #content>
            <UserCard v-if="props.item.author" :userId="props.item.author.user_id"/>
          </template>
        </Popover>
        <div class="username">{{ props.item.author?.nickname }}</div>
      </n-flex>
      <div class="created">{{ formatTime(props.item.created_at) }}</div>
    </n-flex>
    <div class="comment-content">
      <Popover v-if="props.item.reply_by>0" trigger="hover" placement="bottom">
        <template #default><span class="reply-user">@{{ props.item.reply?.nickname }}</span></template>
        <template #content>
          <UserCard :userId="props.item.reply?.user_id"/>
        </template>
      </Popover>
      {{ props.item.content }}
    </div>
    <n-flex class="comment-icon" :size="36">
      <n-flex class="comment-flex" :size="12" justify="space-between" align="center">
        <SupportSVG @click="handleLike" class="icon"/>
        <div v-show="voteCount>0">{{ voteCount }}</div>
      </n-flex>
      <n-flex class="comment-flex" :size="12" justify="space-between" align="center">
        <Comment3SVG class="icon" @click="showCommentNode=!showCommentNode"/>
        <div v-show="props.item.child_count>0">{{ props.item.child_count }}</div>
      </n-flex>
    </n-flex>
    <div class="comment-note" v-if="showCommentNode">
      <n-input
          class="comment-input"
          @focus="focusInputStatus = true"
          @blur="focusInputStatus = false"
          v-model:value="commentContent">
        <template #suffix>
          <Button
              class="comment-btn"
              background="#C4CBD1"
              color="#000"
              :style="{opacity: focusInputStatus?1:0.4}" height="35px"
              @click="handleComment">
            Comment
          </Button>
        </template>
      </n-input>
    </div>
    <div class="comment-child" v-if="props.item.child_count>0">
      <SelfItem
          @commentCallback="handleChildComment"
          @likeCallback="handleChildLike"
          v-for="child in list"
          :item="child"/>
    </div>
  </div>
</template>

<style scoped>
.comment-container {
  width: 100%;
  height: auto;
}

.comment-userinfo {
  width: 100%;
  margin-top: 6px;
  margin-bottom: 6px;
}

.userinfo {
  width: 45px;
  height: 45px;
  border-radius: 50%;
  border: 2px solid #ececec;
  background-size: cover;
  background-repeat: no-repeat;
  background-position: center;
}

.reply-tips {
  font-family: var(--font-family-btn), serif;
  font-size: 18px;
  line-height: 45px;
  color: #000;
}

.username {
  font-family: var(--font-family-btn), serif;
  font-weight: bold;
  font-size: 22px;
  line-height: 45px;
  color: #000;
}

.created {
  color: #B4BBC6;
  font-family: var(--font-family-btn), serif;
  font-size: 20px;
  line-height: 45px;
}

.comment-content {
  width: 100%;
  height: auto;
  font-family: var(--font-family-btn), serif;
  font-size: 18px;
  line-height: 38px;
  color: #272727;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.comment-icon {
  width: 100%;
  height: auto;
  margin-top: 16px;
  margin-bottom: 16px;

}

.comment-child:deep(.comment-icon) {

}

.comment-note {
  width: 100%;
}

.icon {
  cursor: pointer;
}

.comment-child {
  width: calc(100% - 24px);
  padding-left: 20px;
  position: relative;
}

.comment-child::before {
  content: '';
  position: absolute;
  left: 0;
  top: 36px; /* 从36px开始绘制border */
  bottom: 0;
  width: 1px;
  background-color: #D1D1D1;
}

.reply-user {
  color: rgb(26, 163, 163);
}

.comment-input {
  border: 25px;
  margin-bottom: 25px;
}


.comment-input :deep(.n-input__state-border) {
  display: none !important;
}

.comment-input :deep(.n-input.n-input__focus) {
  border-color: inherit !important;
  box-shadow: none !important;
}

.comment:deep(.n-input,.n-input__input-el) {
  height: 56px !important;
  line-height: 56px;
}

.comment-flex{
  min-width: 55px
}

@media (max-width: 1000px) {
  .comment-userinfo {
    margin-top: 4px;
    margin-bottom: 4px;
  }

  .userinfo {
    width: 35px;
    height: 35px;
  }

  .reply-tips {
    font-size: 16px;
    line-height: 35px;
  }

  .username {
    font-size: 15px;
    line-height: 35px;
  }

  .created {
    font-size: 16px;
    line-height: 35px;
  }

  .comment-content {
    font-size: 15px;
    line-height: 1.2;
  }

  .comment-icon {
    margin-top: 8px;
    margin-bottom: 8px;
    gap: 10px !important;
  }


  .comment-flex{
    min-width: 25px;
    gap: 5px!important;
  }
}
</style>