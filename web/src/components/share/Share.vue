<!--
User: xuqing
Date: 20:44
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import { Icon } from '@iconify/vue'
import {defineProps} from "vue"
import Button from "@/components/button/Button.vue"

const props = defineProps({
  url: { type: String, default: () => window.location.href },
  text: { type: String, default: '看看这个很棒的内容！' }
})

const openShare = (platform) => {
  const shareUrl = encodeURIComponent(props.url)
  const shareText = encodeURIComponent(props.text)
  let url = ''

  switch (platform) {
    case 'facebook':
      url = `https://www.facebook.com/sharer/sharer.php?u=${shareUrl}`
      break
    case 'x':
      url = `https://twitter.com/intent/tweet?url=${shareUrl}&text=${shareText}`
      break
    case 'linkedin':
      url = `https://www.linkedin.com/sharing/share-offsite/?url=${shareUrl}`
      break
    case 'bluesky':
      url = `https://bsky.app/intent/compose?text=${shareText}%20${shareUrl}`
      break
  }

  const w = 600, h = 500
  const left = (window.innerWidth - w) / 2
  const top = (window.innerHeight - h) / 2
  window.open(url, '_blank', `width=${w},height=${h},left=${left},top=${top}`)
}
</script>

<template>
  <div class="share-buttons">
    <Button @click="openShare('facebook')">
      <Icon icon="mdi:facebook" height="24" color="#fff" />&nbsp;&nbsp;Share to Facebook
    </Button>
    <Button @click="openShare('x')">
      <Icon icon="simple-icons:x" height="24" color="#fff" />&nbsp;&nbsp;Share to X (Twitter)
    </Button>
    <Button @click="openShare('linkedin')">
      <Icon icon="mdi:linkedin" height="24" color="#fff" />&nbsp;&nbsp;Share to LinkedIn
    </Button>
    <Button @click="openShare('bluesky')">
      <Icon icon="simple-icons:bluesky" height="24" color="#fff" />&nbsp;&nbsp;Share to Bluesky
    </Button>
  </div>
</template>

<style scoped>
.share-buttons {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  justify-content: center;
}

.share-buttons:deep(.btn) {
  width: 220px!important;
  padding: 0 10px !important;
}

</style>