<!--
User: xuqing
Date: 00:13
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, ref, watch, onMounted} from "vue"
import {isDarkColor, getTextColorForBackground} from "@/utils/base.js"

const props = defineProps({
  width: {
    type: String,
    default: "auto"
  },
  height: {
    type: String,
    default: "45px"
  },
  background: {
    type: String,
    default: "#000"
  },
  color: {
    type: String,
    default: "#fff"
  },
  fontSize: {
    type: String,
    default: "16px"
  },
  border: {
    type: String,
    default: undefined
  },
  padding: {
    type: String,
    default: undefined
  }
})

const btnStyle = ref({
  width: props.width,
  height: props.height,
  borderRadius: props.height,
  backgroundColor: props.background,
  color: props.color,
  lineHeight: props.height,
  fontSize: props.fontSize,
  padding: props.padding ? props.padding : `0 calc(${props.height} - 10px)`,
})

const checkBgDarkColor = async () => {
  if (isDarkColor(btnStyle.value.backgroundColor)) {
    btnStyle.value.color = '#FFFFFF'
  }else{
    btnStyle.value.color=getTextColorForBackground(btnStyle.value.backgroundColor)
  }
}

onMounted(() => {
  if (props.border) btnStyle.value.border = props.border
})

watch(() => props.background, async (val) => {
  btnStyle.value.backgroundColor = val
  await checkBgDarkColor()
})
watch(() => props.color, (val) => {
  btnStyle.value.color = val
})

</script>

<template>
  <div class="btn" :style="btnStyle">
    <slot></slot>
  </div>
</template>

<style scoped>
.btn {
  display: flex;
  justify-content: center;
  align-items: center;
  cursor: pointer;
  -webkit-tap-highlight-color: transparent; /* 移除移动端点击高亮 */
  -webkit-touch-callout: none; /* 禁用移动端长按菜单 */
  -webkit-user-select: none; /* 禁止文本选择 */
  user-select: none;
  font-family: var(--font-family-btn), serif;
  font-weight: 600;
}

.btn:hover {
  opacity: 0.8;
}
</style>