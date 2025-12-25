<!--
User: xuqing
Date: 22:38
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, defineProps} from "vue"
import NoticeSVG from "@/assets/icons/notice.svg"
import {formatYearMonthDay} from "@/utils/base.js"

const props = defineProps({
  item:{
    type: Object,
    default: () => {
      return {}
    }
  }
})
</script>

<template>
  <div class="all-container">
    <n-flex style="margin-top: 20px;margin-bottom: 20px" :size="24">
      <div class="icon">
        <NoticeSVG/>
      </div>
      <div class="all-body">
        <div class="tips">
          {{props.item.content.message}}
        </div>
        <div class="timer">{{formatYearMonthDay(props.item.created_at)}}</div>
      </div>
    </n-flex>
  </div>
</template>

<style scoped>
.all-container {
  width: 100%;
  margin-top: 30px;
  overflow-y: hidden;
}

.icon {
  width: 82px;
  height: 82px;
  background: #F2F2F2;
  border-radius: 50%;
  line-height: 82px;
}

.all-body {
  width: calc(100% - 82px - 24px);
  overflow: hidden;
}

.tips {
  min-height: 48px;
  font-weight: 400;
  font-size: 16px;
  color: #272848;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.timer {
  font-weight: 400;
  font-size: 12px;
  color: #B0B3BE;
  line-height: 20px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}
</style>