<!--
User: xuqing
Date: 09:54
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps} from "vue"
import defaultUserImage from "@/assets/images/default-user.png";

const env = import.meta.env

const props = defineProps({
  url: {
    type: String,
    default: undefined
  },
  border: {
    type: String,
    default: "none"
  },
  size: {
    type: Number,
    default: 35
  }
})

const getUserImage = () => {
  if (props.url){
    // 获取当前域名
    const domain = window.location.origin
    return `${domain}${env.VITE_APP_BASE_API_KEY}/file/get.json?file_hash=${props.url}`
  }
  return defaultUserImage
}

</script>

<template>
  <div class="user-icon"
       :style="{backgroundImage: `url(${getUserImage()})`, border: border,width: `${size}px`, height: `${size}px`}"></div>
</template>

<style scoped>
.user-icon {
  border-radius: 50%;
  background-size: cover;
  background-repeat: no-repeat;
  background-position: center;
}

</style>