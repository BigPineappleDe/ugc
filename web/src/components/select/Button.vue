<!--
User: xuqing
Date: 22:48
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, ref, defineEmits} from "vue"
import SelectDownSVG from "@/assets/icons/select-down.svg";
import Button from "@/components/button/Button.vue";
import YapSVG from "@/assets/icons/yap-1.svg"
import {sleep} from "@/utils/base.js";

const props = defineProps({
  value: {
    type: String,
    default: ""
  },
  options: {
    type: Array,
    default: []
  }
})

const emits = defineEmits("update")

const value = ref(props.value)

const showPopover = ref(false)

const handleActive = (val) => {
  value.value = val
  showPopover.value = false
  if (timer.value) clearTimeout(timer.value)
  emits('update', val)
}

const timer = ref(null)

const setPopoverState = (state, delay = 300) => {
  if (timer.value) clearTimeout(timer.value)
  timer.value = setTimeout(() => {
    showPopover.value = state
  }, delay)
}

</script>

<template>
  <div>
    <n-popover
        placement="bottom"
        trigger="manual"
        @mouseenter="setPopoverState(true)"
        @mouseleave="setPopoverState(false)"
        :show="showPopover"
    >
      <template #trigger>
        <Button @mouseenter="setPopoverState(true)" @mouseleave="setPopoverState(false)" background="#C4CBD1"
                color="#282828"
                height="40px">
          {{ options.find(v => v.value === value).label }}
          <SelectDownSVG/>
        </Button>
      </template>
      <div :class="`list-item ${item.value===value?'active':''}`" v-for="item in options"
           @click="handleActive(item.value)">
        <n-flex class="item">
          <YapSVG :style="{opacity:item.value===value?1:0}"/>
          {{ item.label }}
        </n-flex>
      </div>
    </n-popover>
  </div>
</template>

<style scoped>
.list-item {
  cursor: pointer;
  font-size: 14px;
  margin-top: 15px;
  margin-bottom: 10px;

}

.active {
  color: #1AA3A3;
}

.item {
  font-family: var(--font-family-btn), serif;
}
</style>