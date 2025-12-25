<!--
User: xuqing
Date: 22:43
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {
  defineEmits,
  defineProps,
  onMounted,
  onUnmounted,
  ref,
  computed,
  watch,
} from 'vue'
import {ChevronDownOutline, ChevronUpOutline} from "@vicons/ionicons5"

const props = defineProps({
  value: {type: String, default: ''},
  placeholder: {type: String, default: 'default'},
  disabled: {type: Boolean, default: false},
  options: {type: Array, default: () => []},
})

const emit = defineEmits(['update:value', 'changeCallback'])
const selectRef = ref(null)
const dropdownRef = ref(null)
const isOpen = ref(false)

// 当前显示的值
const displayValue = computed(() => {
  return props.value || props.placeholder
})

// 完全阻止原生select的所有可能交互
const handleMousedown = (event) => {
  if (props.disabled) return
  event.preventDefault() // 阻止默认下拉
  isOpen.value = !isOpen.value
}

const handleFocus = () => {
  // 聚焦时不显示自定义下拉，只在点击时显示
  if (isOpen.value) {
    isOpen.value = false
  }
}

// 处理原生select变化（如果通过键盘操作触发）
const handleSelectChange = (event) => {
  const value = event.target.value
  emit('update:value', value)
  emit('changeCallback')
  isOpen.value = false
}

// 选择选项（自定义下拉框）
const selectOption = (option) => {
  if (selectRef.value) {
    selectRef.value.value = option
    // 触发原生change事件
    const event = new Event('change', { bubbles: true })
    selectRef.value.dispatchEvent(event)
  }
  isOpen.value = false
}

// 点击外部关闭
const handleClickOutside = (event) => {
  const wrapper = document.querySelector('.select-wrapper')
  if (wrapper && !wrapper.contains(event.target)) {
    isOpen.value = false
  }
}

// 键盘事件 - 完全接管键盘控制
const handleKeydown = (e) => {
  if (props.disabled) return

  switch (e.key) {
    case 'Enter':
    case ' ':
      e.preventDefault()
      isOpen.value = !isOpen.value
      break
    case 'Escape':
      isOpen.value = false
      break
    case 'ArrowDown':
      if (!isOpen.value) {
        e.preventDefault()
        isOpen.value = true
      }
      break
    case 'ArrowUp':
      if (!isOpen.value) {
        e.preventDefault()
        isOpen.value = true
      }
      break
    case 'Tab':
      isOpen.value = false
      break
  }
}

// 监听value变化
watch(() => props.value, (newVal) => {
  if (selectRef.value && newVal !== selectRef.value.value) {
    selectRef.value.value = newVal
  }
})

onMounted(() => {
  if (selectRef.value) {
    selectRef.value.value = props.value || ''

    // 添加更多事件监听来完全阻止默认行为
    selectRef.value.addEventListener('mousedown', handleMousedown)
    selectRef.value.addEventListener('click', (e) => e.preventDefault())

    // 阻止右键菜单
    selectRef.value.addEventListener('contextmenu', (e) => e.preventDefault())
  }

  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  if (selectRef.value) {
    selectRef.value.removeEventListener('mousedown', handleMousedown)
    selectRef.value.removeEventListener('click', (e) => e.preventDefault())
    selectRef.value.removeEventListener('contextmenu', (e) => e.preventDefault())
  }
  document.removeEventListener('click', handleClickOutside)
})
</script>

<template>
  <div class="select-wrapper">
    <!-- 原生select（完全不可见但用于表单提交） -->
    <select
        ref="selectRef"
        :value="value"
        :disabled="disabled"
        @change="handleSelectChange"
        @focus="handleFocus"
        @keydown="handleKeydown"
        class="native-select"
        :class="{ 'opened': isOpen }"
        style="
        position: absolute;
        width: 100%;
        height: 68px;
        opacity: 0;
        cursor: pointer;
        z-index: 10;
      "
    >
      <option value="" disabled hidden>
        {{ placeholder }}
      </option>
      <option
          v-for="option in options"
          :key="option"
          :value="option"
      >
        {{ option }}
      </option>
    </select>

    <!-- 自定义视觉选框 -->
    <div
        class="custom-select-visual"
        :class="{
        'disabled': disabled,
        'opened': isOpen,
        'has-value': !!value
      }"
        @mousedown="handleMousedown"
        @keydown="handleKeydown"
        tabindex="0"
        role="combobox"
        aria-haspopup="listbox"
        :aria-expanded="isOpen"
        :aria-disabled="disabled"
    >
      <span class="selected-text">
        {{ displayValue }}
      </span>

      <n-icon class="dropdown-icon">
        <ChevronDownOutline v-if="!isOpen" />
        <ChevronUpOutline v-else />
      </n-icon>
    </div>

    <!-- 自定义下拉框 -->
    <div
        v-if="isOpen && options.length > 0"
        ref="dropdownRef"
        class="dropdown-container"
        :class="{ 'opened': isOpen }"
    >
      <ul class="dropdown-options">
        <li
            v-for="option in options"
            :key="option"
            class="dropdown-option"
            :class="{ 'selected': option === value }"
            @click="selectOption(option)"
            :title="option"
            role="option"
            :aria-selected="option === value"
        >
          {{ option }}
        </li>
      </ul>
    </div>

    <!-- 无选项提示 -->
    <div
        v-if="isOpen && options.length === 0"
        class="dropdown-container no-results-container"
    >
      <div class="no-results">
        No options available
      </div>
    </div>
  </div>
</template>

<style scoped>
/* 使用统一的字体 */
.select-wrapper,
.custom-select-visual,
.selected-text,
.dropdown-option,
.dropdown-option.selected,
.no-results {
  font-family: var(--font-family-btn), serif;
}

/* 箭头向右调整 */
.dropdown-icon {
  right: 28px;
  pointer-events: none;
  color: rgba(255, 255, 255, 0.6);
  font-size: 20px;
  z-index: 2;
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
}

.dropdown-icon svg {
  width: 20px;
  height: 20px;
}

/* 自定义视觉选框 - 修复高度和padding */
.select-wrapper {
  position: relative;
  width: 100%;
  max-width: 100%;
  height: 68px;
  overflow: visible !important;
}

.custom-select-visual {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 68px;
  min-height: 68px;
  border-radius: 68px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(31, 38, 135, 0.1),
  inset 0 1px 0 1px rgba(255, 255, 255, 0.4),
  inset 0 -1px 0 1px rgba(255, 255, 255, 0.2);
  background: rgba(255, 255, 255, 0.4);
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 20px;
  color: #FFFFFF;
  padding: 0 20px;
  padding-right: 60px;
  box-sizing: border-box;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: space-between;
  user-select: none;
  outline: none;
  z-index: 1;
  overflow: visible !important;
  line-height: normal; /* 修复：使用正常行高 */
}

/* 修复文字显示问题 */
.selected-text {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  color: rgba(255, 255, 255, 0.6);
  padding-right: 8px;
  font-family: var(--font-family-btn), serif;
  font-size: 20px;
  line-height: 1.2; /* 修复：调整行高让文字完全显示 */
  display: flex;
  align-items: center;
  height: 100%;
}

.custom-select-visual.has-value .selected-text {
  color: #FFFFFF;
}

/* 确保文字垂直居中显示 */
.custom-select-visual {
  display: flex;
  align-items: center;
}

/* 下拉状态 */
.custom-select-visual.opened {
  border-radius: 34px 34px 0 0;
  box-shadow: 0 8px 32px rgba(31, 38, 135, 0.1),
  inset 0 1px 0 1px rgba(255, 255, 255, 0.4),
  inset 0 -1px 0 0 transparent;
}

/* 禁用状态 */
.custom-select-visual.disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* 原生select样式 */
.native-select {
  opacity: 0 !important;
  position: absolute !important;
  top: 0;
  left: 0;
  width: 100% !important;
  height: 100% !important;
  z-index: 10 !important;
  cursor: pointer !important;
  background: transparent !important;
  border: none !important;
  outline: none !important;
  box-shadow: none !important;
  -webkit-appearance: none !important;
  -moz-appearance: none !important;
  appearance: none !important;
  padding-right: 60px !important;
  font-family: var(--font-family-btn), serif;
}

/* 自定义下拉框容器 */
.dropdown-container {
  position: absolute;
  top: 100%;
  left: 0;
  right: 0;
  background: rgba(255, 255, 255, 0.8);
  backdrop-filter: blur(8px);
  border-radius: 0 0 32px 32px;
  box-shadow: 0 6px 24px rgba(0, 0, 0, 0.15);
  z-index: 1000;
  overflow: hidden;
  border: 1px solid rgba(0, 0, 0, 0.1);
  max-height: 200px;
  overflow-y: auto;
  margin-top: -1px;
}

.dropdown-options {
  list-style: none;
  margin: 0;
  padding: 0;
}

.dropdown-option {
  height: 48px;
  line-height: 48px;
  padding: 0 16px;
  cursor: pointer;
  color: #333;
  font-size: 14px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  transition: background-color 0.15s ease;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  font-family: var(--font-family-btn), serif;
  display: flex;
  align-items: center; /* 确保下拉选项文字垂直居中 */
}

.dropdown-option:last-child {
  border-bottom: none;
}

/* 移除鼠标经过的抖动效果 */
.dropdown-option:hover {
  background-color: #fff;
}

/* 下拉框选中项样式修改 */
.dropdown-option.selected {
  background-color: #FFFFFF !important;
  font-weight: 500;
  color: #1AA3A3 !important;
  font-family: var(--font-family-btn), serif;
}

/* 确保选中状态在hover时也保持颜色 */
.dropdown-option.selected:hover {
  color: #1AA3A3 !important;
  background-color: #FFFFFF !important;
}

.no-results-container {
  padding: 20px;
  text-align: center;
}

.no-results {
  color: #666;
  font-size: 14px;
  line-height: 1.5;
  font-family: var(--font-family-btn), serif;
}

/* 移动端适配 */
@media (max-width: 1000px) {
  .select-wrapper {
    height: 48px;
  }

  .dropdown-icon {
    right: 18px;
    font-size: 16px;
  }

  .dropdown-icon svg {
    width: 16px;
    height: 16px;
  }

  .custom-select-visual {
    height: 48px;
    min-height: 48px;
    border-radius: 48px;
    font-size: 12px;
    padding: 0 10px;
    padding-right: 50px;
  }

  .custom-select-visual.opened {
    border-radius: 24px 24px 0 0;
  }

  .selected-text {
    font-size: 12px;
    line-height: 1.2;
  }

  .native-select {
    padding-right: 50px !important;
  }

  .dropdown-option {
    height: 32px;
    line-height: 32px;
    font-size: 12px;
    padding: 0 12px;
  }

  .dropdown-container {
    border-radius: 0 0 24px 24px;
  }
}

/* 焦点样式 */
.custom-select-visual:focus {
  outline: none;
  box-shadow: 0 0 0 2px rgba(26, 163, 163, 0.2),
  0 8px 32px rgba(31, 38, 135, 0.1),
  inset 0 1px 0 1px rgba(255, 255, 255, 0.4),
  inset 0 -1px 0 1px rgba(255, 255, 255, 0.2);
}

/* 修复iOS点击问题 */
@supports (-webkit-touch-callout: none) {
  .custom-select-visual {
    cursor: pointer;
  }
}

/* placeholder颜色样式 */
.native-select option[value=""][disabled] {
  color: rgba(255, 255, 255, 0.6);
  font-family: var(--font-family-btn), serif;
}

.native-select option {
  background: rgba(255, 255, 255, 0.8);
  color: #333;
  font-size: 14px;
  padding: 12px 16px;
  font-family: var(--font-family-btn), serif;
}
</style>
