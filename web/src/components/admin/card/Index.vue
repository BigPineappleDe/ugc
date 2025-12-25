<!--
User: xuqing
Date: 17:46
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 组件快
 -->

<script setup>
import {defineEmits, defineProps} from "vue"
import {useRoute} from "vue-router";
import {AddCircleSharp, ReloadCircleSharp} from "@vicons/ionicons5"

const props = defineProps({
  add: {
    type: Boolean,
    default: true
  }
})

const emits = defineEmits(['reload', 'add'])

const route = useRoute()


</script>

<template>
  <n-card
      :title="route.meta.title"
      :segmented="{
      content: true,
      footer: 'soft',
    }"
  >
    <n-row :gutter="[12, 8]">
      <n-col :span="24">
        <slot name="search" />
      </n-col>
      <n-col :span="24">
        <slot name="content"/>
      </n-col>
    </n-row>
    <template #action>
      <n-space>
        <n-button strong secondary circle type="success" @click="emits('reload')">
          <template #icon>
            <n-icon>
              <ReloadCircleSharp/>
            </n-icon>
          </template>
        </n-button>
        <n-button v-if="props.add" strong secondary circle type="info" @click="emits('add')">
          <template #icon>
            <n-icon>
              <AddCircleSharp/>
            </n-icon>
          </template>
        </n-button>
      </n-space>
    </template>
  </n-card>
</template>

<style scoped>

</style>