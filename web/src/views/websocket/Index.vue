<!--
User: xuqing
Date: 10:43
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: websocket组件
 -->

<script setup>
import {onMounted} from "vue"
import {useWebSocket} from "@vueuse/core"
import {useUserStoreHook} from "@/stores/modules/user.js"

const userStore = useUserStoreHook()

onMounted(() => {
  if (!userStore.user) return
  const tokenStr = userStore.token.split(' ')[1]
  //识别是https就用wss
  const protocol = location.protocol === 'https:' ? 'wss' : 'ws'
  const url = `${protocol}://${location.host}${import.meta.env.VITE_APP_WS_API_KEY}/${userStore.user.user_id}?token=${tokenStr}`
  // 定义一个心跳消息对象
  const pingMessage = {type: 'ping'};
  const {data, status, send} = useWebSocket(url, {
    heartbeat: {
      message: JSON.stringify(pingMessage),
      interval: 10000,
      pongTimeout: 5000,
      onMessage(ws, event) {
        try {
          // 解析收到的消息为 JSON 对象
          const receivedData = JSON.parse(event.data);

          // 如果消息的 type 是 'pong'，返回 true，表示这是一条心跳响应
          if (receivedData.type === 'pong') {
            console.log('Received pong message:', receivedData);
            return true; // 告诉 useWebSocket 这是心跳响应，重置超时计时器
          }
        } catch (e) {
          // 如果解析失败，说明不是 JSON 格式，忽略
        }
        return false; // 不是心跳响应
      },
    },
    // 自动重连配置
    autoReconnect: {
      retries: 5,
      delay: 3000,
      onFailed() {
        console.log('Failed to reconnect after multiple attempts.');
      },
    },
  })
})


</script>

<template>

</template>

<style scoped>

</style>