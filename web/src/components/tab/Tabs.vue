<!--
User: xuqing
Date: 23:23
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, defineEmits, onMounted} from "vue"

const emits = defineEmits(['onChangeCallback'])

const props = defineProps({
  list: {
    type: Array,
    default: () => []
  },
  defaultValue: {
    type: String,
    default: undefined,
  },
  justifyContent:{
    type: String,
    default: undefined
  }
})

const handleUpdateValue = (value) => {
  emits('onChangeCallback', value)
}

onMounted(() => {
  emits('onChangeCallback', props.defaultValue)
})


</script>

<template>
  <n-tabs class="tabs" :justify-content="props.justifyContent" type="line" @update:value="handleUpdateValue" :default-value="props.defaultValue" animated>
    <n-tab-pane v-for="item in props.list" :name="item.key" :tab="item.value"/>
    <template #suffix><slot name="suffix"/></template>
  </n-tabs>
</template>

<style scoped>
:deep(.n-tabs) {
  --n-tab-text-color: #272848;
  --n-tab-text-color-active: #272848;
  --n-tab-text-color-hover: #272848;
  --n-bar-color: #272848;
}

.tabs :deep(.n-tabs-tab) {
  color: #272848 !important;
  font-weight: normal !important;
}

.tabs :deep(.n-tabs-tab--active) {
  color: #272848 !important;
  font-weight: bold !important;
}

.tabs :deep(.n-tabs-bar) {
  background-color: #272848 !important;
}

.tabs :deep(.n-tabs-tab__label) {
  font-size: 18px !important;
  font-family: var(--font-family-base),serif;
}

.tabs :deep(.n-tab-pane) {
  padding: 0!important;
}
</style>