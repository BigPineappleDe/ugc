<!--
User: xuqing
Date: 16:19
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import {ref, defineProps, defineEmits, watch, onMounted, computed} from "vue"
import DownIconSVG from "@/assets/icons/down.svg";
import Popover from "@/components/popover/Popover.vue";

const props = defineProps({
  value: {
    type: String,
    default: '#FFFFFF'
  },
  colors: {
    type: Array,
    default: () => []
  },
  compact: {
    type: Boolean,
    default: false
  }
})

const emits = defineEmits(['callback', 'update:value'])

const active = ref(props.value)
const activeTxt = ref(props.value.slice(1))

const handleSelectColor = (color) => {
  active.value = color
  // 去掉#
  activeTxt.value = color.slice(1)
}

const handleInputColor = (value) => {
  active.value = `#${value}`
}

const onlyAllowNumberString = (value) => {
  //只允许数字、字母，可以空
  if (!value) return true;
  return /^[0-9a-zA-Z]+$/.test(value);
}

const handleInputEvent = () => {
  // 转成大写
  activeTxt.value = activeTxt.value.toUpperCase()
  active.value = `#${activeTxt.value}`
}

// 响应式控制
const windowWidth = ref(window.innerWidth)
const isMobile = computed(() => windowWidth.value <= 1000 || props.compact)

const updateWidth = () => {
  windowWidth.value = window.innerWidth
}

// CSS 自定义属性
const cssVariables = computed(() => ({
  '--select-height': isMobile.value ? '48px' : '56px',
  '--select-padding': isMobile.value ? '0 12px' : '0 16px',
  '--color-size': isMobile.value ? '20px' : '24px',
  '--txt-font-size': isMobile.value ? '14px' : '16px',
  '--txt-line-height': isMobile.value ? '20px' : '24px',
  '--icon-size': isMobile.value ? '20px' : '24px',
  '--popover-width': isMobile.value ? '280px' : '300px',
  '--card-size': isMobile.value ? '28px' : '32px',
  '--card-gap': isMobile.value ? '8px' : '12px',
  '--cards-per-row': isMobile.value ? '4' : '6',
  '--label-font-size': isMobile.value ? '12px' : '14px',
  '--label-margin-bottom': isMobile.value ? '8px' : '10px',
  '--input-prefix-size': isMobile.value ? '16px' : '18px'
}))

watch(() => active.value, () => {
  emits('callback', active.value)
  emits('update:value', active.value)
})
watch(() => props.value, () => {
  active.value = props.value
  activeTxt.value = props.value.slice(1)
})

onMounted(async () => {
  emits('update:value', active.value)
  emits('callback', active.value)
  window.addEventListener('resize', updateWidth)
})
</script>

<template>
  <Popover :style="{width: '100%'}" placement="bottom" class="usericon-popover"
           :borderRadius="isMobile ? '12px' : '15px'">
    <div class="select" :style="cssVariables">
      <div class="color" :style="{background:active}"></div>
      <div class="txt">{{ active }}</div>
      <div class="icon">
        <DownIconSVG/>
      </div>
    </div>
    <template #content>
      <div class="color-body" :style="cssVariables">
        <div class="color-cards">
          <div
              v-for="color in props.colors"
              @click="handleSelectColor(color)"
              :class="['color-card', { 'color-card-active': color === active }]"
              :style="{background:color}"/>
        </div>
        <n-divider
            :style="{color: '#777', fontSize: isMobile ? '9px' : '10px', fontFamily: 'var(--font-family-btn),serif'}">OR
        </n-divider>
        <div class="color-edit">
          <div class="label">Custom color</div>
          <div class="input">
            <n-input
                v-model:value="activeTxt" @input="handleInputColor"
                :allow-input="onlyAllowNumberString"
                @blur="handleInputEvent"
                :maxlength="6" placeholder="FFFFFF"
                :size="isMobile ? 'small' : 'medium'">
              <template #prefix>
                <div class="color-card"
                     :style="{width: isMobile ? '16px' : '18px', height: isMobile ? '16px' : '18px', background: active}"></div>
              </template>
            </n-input>
          </div>
        </div>
      </div>
    </template>
  </Popover>
</template>

<style scoped>
.select {
  margin-top: 8px;
  height: var(--select-height, 56px);
  background: #FEFEFE;
  border-radius: 8px;
  border: 1px solid #C0C4CC;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: var(--select-padding, 0 16px);
  box-sizing: border-box;
  transition: all 0.2s ease;
}

.color {
  width: var(--color-size, 24px);
  height: var(--color-size, 24px);
  background: #895689;
  flex-shrink: 0;
  border-radius: 8px;
  border: 1px solid #CBCBCB;
  box-sizing: border-box;
}

.txt {
  flex: 1;
  text-align: left;
  font-family: var(--font-family-btn), serif;
  margin: 0 12px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-weight: bold;
  font-size: var(--txt-font-size, 16px);
  color: #1D2129;
  line-height: var(--txt-line-height, 24px);
  font-style: normal;
  text-transform: none;
  box-sizing: border-box;
}

.icon {
  width: var(--icon-size, 24px);
  height: var(--icon-size, 24px);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  box-sizing: border-box;
}

.color-body {
  width: var(--popover-width, 300px);
  box-sizing: border-box;
  padding: 16px;
}

.color-cards {
  width: 100%;
  display: grid;
  grid-template-columns: repeat(var(--cards-per-row, 8), 1fr);
  gap: var(--card-gap, 12px);
  box-sizing: border-box;
}

.color-card {
  width: var(--card-size, 32px);
  height: var(--card-size, 32px);
  border: 1px solid rgba(0, 0, 0, 0.1);
  border-radius: 8px;
  cursor: pointer;
  box-sizing: border-box;
  transition: all 0.2s ease;
  flex-shrink: 0;
}

.color-card-active {
  border: 1px solid #2EB6B6;
  box-shadow: 0 0 8px #2EB6B6;
}

.label {
  font-family: var(--font-family-btn), serif;
  font-weight: bold;
  font-size: var(--label-font-size, 14px);
  margin-bottom: var(--label-margin-bottom, 10px);
  box-sizing: border-box;
  color: #1D2129;
}

.input :deep(.n-input.n-input__focus) {
  border-color: inherit !important;
  box-shadow: none !important;
}

.input :deep(.n-input__state-border) {
  display: none !important;
}

/* 媒体查询 - 使用 CSS 变量控制 */
@media (max-width: 1000px) {
  .select {
    --select-height: 48px;
    --select-padding: 0 12px;
    --color-size: 20px;
    --txt-font-size: 14px;
    --txt-line-height: 20px;
    --icon-size: 20px;
  }

  .color-body {
    --popover-width: 280px;
    --card-size: 28px;
    --card-gap: 8px;
    --cards-per-row: 6;
    --label-font-size: 12px;
    --label-margin-bottom: 8px;
    --input-prefix-size: 16px;
  }
}

/* 超小屏幕适配 */
@media (max-width: 375px) {
  .select {
    --select-height: 44px;
    --select-padding: 0 10px;
    --color-size: 18px;
    --txt-font-size: 13px;
    --txt-line-height: 18px;
    --icon-size: 18px;
  }

  .color-body {
    --popover-width: 260px;
    --card-size: 24px;
    --card-gap: 6px;
    --cards-per-row: 6;
    --label-font-size: 11px;
    --label-margin-bottom: 6px;
    --input-prefix-size: 14px;
  }
}

/* 防止内容溢出 */
.select * {
  max-width: 100%;
  box-sizing: border-box;
}
</style>