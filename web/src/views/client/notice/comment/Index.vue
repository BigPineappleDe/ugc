<!--
User: xuqing
Date: 22:38
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps} from "vue"
import Button from "@/components/button/Button.vue";
import defaultUserImage from "@/assets/images/default-user-bg2.png";
import {formatYearMonthDay} from "@/utils/base.js"
import {roomAPI} from "@/api/modules/room.js";
import {useMsgStoreHook} from "@/stores/modules/msg.js";
import {useRouter} from "vue-router"

const router = useRouter()
const msgStore = useMsgStoreHook()
const props = defineProps({
  item: {
    type: Object,
    default: () => {
      return {}
    }
  }
})

const getUserImage = (url) => {
  return url || defaultUserImage
}

const handleReply = async () => {
  if (props.item.type === 'chat') {
    const {code, msg} = await roomAPI.get(props.item.recipient_id)
    if (code !== 200) {
      message.error(msg)
      return
    }
    msgStore.setShow(true,props.item.recipient_id)
    return
  }
  if (props.item.type === 'comment'){
    router.push('/detail/'+props.item.source_id)
    return
  }
}
</script>

<template>
  <div class="comment-list">
    <n-flex :size="20" style="margin-bottom: 40px">
      <div class="userinfo" :style="{backgroundImage: `url(${getUserImage()})`}"></div>
      <div class="comment-item">
        <n-flex :size="16">
          <div class="username">{{ props.item.content.username }}</div>
          <div class="timer">{{ formatYearMonthDay(props.item.created_at) }}</div>
        </n-flex>
        <div class="reply">
          {{ props.item.content.message.a ? props.item.content.message.a : props.item.content.message }}
        </div>
        <div class="article" v-if="props.item.content.message.q">{{ props.item.content.message.q }}</div>
        <Button width="87px" @click="handleReply" height="40px" font-size="16px" color="#272848" background="#F3F3F3">
          Reply
        </Button>
      </div>
    </n-flex>
  </div>
</template>

<style scoped>

.comment-list {
  width: 100%;
  margin-bottom: 30px;
}


.userinfo {
  width: 78px;
  height: 78px;
  border-radius: 50%;
  border: 2px solid #ececec;
  background-size: auto;
  background-repeat: no-repeat;
  background-position: center;
}

.comment-item {
  flex: 0 0 auto;
  max-width: calc(100% - 82px - 24px);
}

.username {
  font-family: var(--font-family-btn), serif;
  font-weight: bold;
  font-size: 20px;
  color: #272848;
  line-height: 28px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.timer {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 14px;
  color: #B0B3BE;
  text-align: left;
  font-style: normal;
  text-transform: none;
  line-height: 28px;
}

.reply {
  font-weight: 400;
  font-size: 16px;
  color: #272848;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  margin-top: 8px;
  margin-bottom: 8px;
}

.article {
  margin-top: 8px;
  margin-bottom: 16px;
  font-weight: 400;
  font-size: 16px;
  color: #717991;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  padding-left: 8px;
  border-left: 1px solid #B0B3BE;
}

@media (max-width: 1000px) {
  .userinfo{
    width: 58px;
    height: 58px;
  }

  .comment-item{
    max-width: calc(100% - 62px - 24px);
  }

  .username{
    font-size: 16px;
  }
  .timer{
    font-size: 12px;
  }
  .reply{
    font-size: 14px;
    margin: 0;
  }
  .article{
    font-size: 14px;
  }
  .comment-item:deep(.btn){
    font-size: 12px!important;
    height: 20px!important;
    line-height: 20px!important;
    padding: 0 10px!important;
    border-radius: 20px!important;
  }
}
</style>