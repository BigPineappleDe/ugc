<!--
User: xuqing
Date: 21:53
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, watch, defineProps, defineEmits, defineExpose,} from 'vue'
import {CloseCircleSharp} from "@vicons/ionicons5"

const emits = defineEmits(['close', 'confirm'])


const props = defineProps({
  status: {
    type: Boolean,
    default: false
  },
  title: {
    type: String,
    default: undefined
  },
  style: {
    type: String,
    default: {width: '800px', position: 'fixed', top: '50px', left: '25%', right: '25%'}
  }
})

const showModal = ref(false)

const openModal = () => {
  showModal.value = true
}

watch(()=>props.status,(b)=>{
  showModal.value = b
})

defineExpose({
  openModal
})

</script>

<template>
  <n-modal v-model:show="showModal" :mask-closable="false">
    <n-card
        :style="props.style"
        :title="props.title"
        :bordered="false"
        size="huge"
        role="dialog"
        aria-modal="true"
    >
      <template #header-extra>
        <n-button strong secondary circle @click="emits('close')">
          <n-icon>
            <CloseCircleSharp/>
          </n-icon>
        </n-button>
      </template>
      <slot name="default"></slot>
      <template #footer>
        <n-space>
          <n-button @click="emits('close')">Cancel</n-button>
          <n-button type="info" @click="emits('confirm')">Submit</n-button>
        </n-space>
      </template>
    </n-card>
  </n-modal>
</template>

<style scoped>

</style>