<!--
User: xuqing
Date: 22:43
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import { defineProps, defineEmits, ref, watch, nextTick, onMounted } from 'vue'

const props = defineProps({
  value: { type: String, default: '' },
  maxLength: { type: Number, default: 50 },
  placeholder: { type: String, default: 'default' },
  disabled: { type: Boolean, default: false },
})

const emit = defineEmits(['update:value'])
const inputValue = ref(props.value)

// 监听外部 value 变化
watch(() => props.value, (newVal) => {
  if (inputValue.value !== newVal) {
    inputValue.value = newVal
    emit('update:value', inputValue.value)
  }
})

// 输入事件
const handleInput = () => {
  if (props.disabled) {
    return;
  }
  //判断是否超过限制
  if (inputValue.value.length > props.maxLength) {
    inputValue.value = inputValue.value.slice(0, props.maxLength)
  }

  emit('update:value', inputValue.value)
}

const handleKeydown = (e) => {
  if (e.key === 'Enter') e.preventDefault()
}

// 初始化文本
onMounted(() => {
  emit('update:value', inputValue.value)
})

</script>

<template>
  <input
      class="round-input"
      @keydown="handleKeydown"
      @input="handleInput"
      :class="{ 'disabled': props.disabled }"
      :disabled="props.disabled" type="text"
      :placeholder="props.placeholder"
      v-model="inputValue"/>
</template>

<style scoped>
.round-input {
  width: 100%;
  height: 68px;
  border-radius: 68px;
  line-height: 68px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(31, 38, 135, 0.1),
  inset 0 1px 0 1px rgba(255, 255, 255, 0.4),
  inset 0 -1px 0 1px rgba(255, 255, 255, 0.2);
  background: rgba(255, 255, 255, 0.4);
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 20px;
  color: #FFFFFF;
  text-align: left;
  text-transform: none;
  cursor: text;
  white-space: nowrap;
  overflow: hidden;
  padding: 0 20px;
  box-sizing: border-box;
  word-break: keep-all;
  word-wrap: normal;
  flex-shrink: 0;
  outline: none
}



.round-input::placeholder {
  color: rgba(255, 255, 255, 0.6); /* 修改为你想要的颜色 */
  opacity: 1; /* 确保不透明度为1 */
}

.round-input.disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.round-input.disabled:before {
  color: rgba(255, 255, 255, 0.4);
}

@media (max-width: 1000px) {
  .round-input {
    height: 48px;
    border-radius: 48px;
    font-size: 12px;
    line-height: 48px;
    padding: 0 10px;
  }
}
</style>
