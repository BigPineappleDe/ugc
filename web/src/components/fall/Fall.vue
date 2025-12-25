<!--
User: xuqing
Date: 21:07
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 瀑布流
 -->

<script setup>
import {defineProps} from "vue"


const handleLoad = async () => {

}

</script>

<template>
  <n-infinite-scroll :distance="10" @load="handleLoad">

  </n-infinite-scroll>
</template>

<style scoped>

</style>