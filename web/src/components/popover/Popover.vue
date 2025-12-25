<!--
User: xuqing
Date: 21:43
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import {ref, onMounted, onBeforeUnmount} from 'vue'

// 定义组件属性
const props = defineProps({
  content: {
    type: String,
    default: ''
  },
  placement: {
    type: String,
    default: 'top'
  },
  trigger: {
    type: String,
    default: 'hover'
  },
  arrow: {
    type: Boolean,
    default: false
  },
  borderRadius: {
    type: String,
    default: '20px'
  }
})

const isShow = ref(false)
const popoverRef = ref(null)
const timer = ref(null)

// --- Added responsive state ---
const isSmallScreen = ref(false);
const checkScreenSize = () => {
  // Check if screen width is 1000px or less
  isSmallScreen.value = window.innerWidth <= 1000;
};

onMounted(() => {
  checkScreenSize();
  window.addEventListener('resize', checkScreenSize);
});

onBeforeUnmount(() => {
  window.removeEventListener('resize', checkScreenSize);
});
// ------------------------------

// 显示popover
const showPopover = () => {
  if (timer.value) {
    clearTimeout(timer.value)
    timer.value = null
  }

  if (props.trigger === 'hover') {
    isShow.value = true
  }
}

// 隐藏popover（添加延迟）
const hidePopover = () => {
  if (props.trigger === 'hover') {
    timer.value = setTimeout(() => {
      isShow.value = false
      timer.value = null
    }, 100) // 100ms 延迟关闭
  }
}

// 切换显示状态
const togglePopover = () => {
  if (props.trigger === 'click') {
    isShow.value = !isShow.value
  }
}
</script>

<template>
  <div class="popover-container" ref="popoverRef">
    <div
        class="popover-trigger"
        @mouseenter="showPopover"
        @mouseleave="hidePopover"
        @click="togglePopover"
    >
      <slot></slot>
    </div>

    <div
        v-show="isShow"
        class="popover-content"
        :style="{borderRadius: props.borderRadius}"
        :class="[
        `popover-${placement}`,
        // Added dynamic class for mobile/small screen override
        { 'popover-mobile-force-bottom-left': isSmallScreen }
      ]"
        @mouseenter="showPopover"
        @mouseleave="hidePopover"
    >
      <div class="popover-arrow" v-if="props.arrow"></div>
      <div class="popover-body">
        <slot name="content">{{ content }}</slot>
      </div>
    </div>
  </div>
</template>

<style scoped>
.popover-container {
  position: relative;
  display: inline-block;
}

.popover-content {
  position: absolute;
  z-index: 1000;
  background: #fff;
  border: 1px solid #e0e0e0;
  /*border-radius: 20px;*/
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.15);
  padding: 8px 12px;
  min-width: 120px;
  /*max-width: 300px;*/
  word-wrap: break-word;
}

.popover-top {
  bottom: 100%;
  left: 50%;
  transform: translateX(-50%);
  margin-bottom: 8px;
}

.popover-bottom {
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
  margin-top: 8px;
}

.popover-left {
  right: 100%;
  top: 50%;
  transform: translateY(-50%);
  margin-right: 8px;
}

.popover-right {
  left: 100%;
  top: 50%;
  transform: translateY(-50%);
  margin-left: 8px;
}

.popover-arrow {
  position: absolute;
  width: 8px;
  height: 8px;
  background: #fff;
  border: 1px solid #e0e0e0;
  transform: rotate(45deg);
}

.popover-top .popover-arrow {
  bottom: -4px;
  left: 50%;
  transform: translateX(-50%) rotate(45deg);
  border-top: none;
  border-left: none;
}

.popover-bottom .popover-arrow {
  top: -4px;
  left: 50%;
  transform: translateX(-50%) rotate(45deg);
  border-bottom: none;
  border-right: none;
}

.popover-left .popover-arrow {
  right: -4px;
  top: 50%;
  transform: translateY(-50%) rotate(45deg);
  border-bottom: none;
  border-left: none;
}

.popover-right .popover-arrow {
  left: -4px;
  top: 50%;
  transform: translateY(-50%) rotate(45deg);
  border-top: none;
  border-right: none;
}

.popover-body {
  position: relative;
  z-index: 1;
  font-size: 14px;
  line-height: 1.5;
}

/* --- 移动端适配 (小于 1000px) --- */
@media (max-width: 1000px) {
  .popover-mobile-force-bottom-left {
    /* 强制定位到底部 */
    top: 100% !important;
    bottom: auto !important;
    margin-top: 8px !important;
    margin-bottom: 0 !important;

    /* 强制左对齐 */
    left: 0 !important;
    right: auto !important;
    /* 移除所有 transform 居中效果，确保左对齐 */
    transform: none !important;
  }
}
</style>
