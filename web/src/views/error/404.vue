<!--
User: xuqing
Date: 00:42
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import { IosAirplane } from '@vicons/ionicons4'
import {useRouter} from "vue-router"

const router = useRouter()
</script>

<template>
  <n-empty description="404 not found">
    <template #icon>
      <n-icon>
        <IosAirplane />
      </n-icon>
    </template>
    <template #extra>
      <n-button size="small" @click="router.go(-1)">
        Back
      </n-button>
    </template>
  </n-empty>
</template>

<style scoped>

</style>