<!--
User: xuqing
Date: 22:04
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, computed, ref, watch} from "vue"
import BannerImage from "@/assets/images/banner.png"
import {useRouter} from "vue-router"
import Send2SVG from "@/assets/icons/send-2.svg"
import Comment2SVG from "@/assets/icons/comment-small-2.svg"
import Start22SVG from "@/assets/icons/start-small-2.2.svg"
import {formatYearMonthDay} from "@/utils/base.js"

const router = useRouter()

const props = defineProps({
  item: {
    type: Object,
    default: () => {
      return {
        type: "",
        banner: "",
        title: "",
        content: "",
      }
    }
  },
  compact: {
    type: Boolean,
    default: false
  }
})

const getBannerImage = () => {
  if (props.item.banner === "") return BannerImage
  return props.item.banner
}

// 响应式控制
const windowWidth = ref(window.innerWidth)
const isMobileView = computed(() => windowWidth.value <= 1000)
const isCompact = computed(() => props.compact || isMobileView.value)

// CSS 自定义属性
const cssVariables = computed(() => {
  const compact = isCompact.value

  return {
    '--container-padding': compact ? '12px 0' : '20px 0',
    '--wrapper-gap': compact ? '12px' : '30px',
    '--wrapper-padding-bottom': compact ? '20px' : '40px',
    '--wrapper-direction': compact ? 'column' : 'row',
    '--banner-width': compact ? '100%' : '275px',
    '--banner-height': compact ? '150px' : 'auto',
    '--banner-order': compact ? '-1' : '0',
    '--title-font-size': compact ? '18px' : '28px',
    '--title-line-height': compact ? '20px' : '40px',
    '--title-wrapper-height': compact ? 'auto' : '40px',
    '--title-wrapper-padding-bottom': compact ? '8px' : '15px',
    '--content-font-size': compact ? '12px' : '16px',
    '--content-line-height': compact ? '18px' : '24px',
    '--content-max-height': compact ? '36px' : '48px',
    '--time-font-size': compact ? '12px' : '14px',
    '--time-line-height': compact ? '18px' : '20px',
    '--time-padding-top': compact ? '12px' : '24px',
    '--type-margin-bottom': compact ? '8px' : '15px'
  }
})

const updateWidth = () => {
  windowWidth.value = window.innerWidth
}

onMounted(() => {
  window.addEventListener('resize', updateWidth)
})
</script>

<template>
  <div class="article-container" :style="cssVariables" :class="{ 'compact-mode': isCompact }">
    <div class="article-wrapper" @click="router.push('/detail/' + props.item.question_id+'/'+props.item.title)">
      <div class="article-content">
        <div class="event-type">
          <n-flex v-if="props.item.type==='post'" align-items="center">
            <Send2SVG/>
            <div>Published a post</div>
          </n-flex>
          <n-flex v-if="props.item.type==='answers'" align-items="center">
            <Comment2SVG/>
            <div>Commented on the post</div>
          </n-flex>
          <n-flex v-if="props.item.type==='collection'" align-items="center">
            <Start22SVG/>
            <div>Collected the post</div>
          </n-flex>
        </div>
        <div class="title-wrapper">
          <div class="title">{{ props.item.title }}</div>
        </div>
        <div class="content-wrapper">
          <div class="content" v-html="props.item.text_content"></div>
        </div>
        <div class="reading-time">{{formatYearMonthDay(props.item.created_at)}}</div>
      </div>
      <div class="article-banner" :style="{backgroundImage: `url(${getBannerImage()})`}"></div>
    </div>
  </div>
</template>

<style scoped>
.article-container {
  width: 100%;
  height: auto;
  padding: var(--container-padding, 20px 0);
  box-sizing: border-box;
}

.article-wrapper {
  width: 100%;
  height: auto;
  display: flex;
  gap: var(--wrapper-gap, 30px);
  cursor: pointer;
  padding-bottom: var(--wrapper-padding-bottom, 40px);
  border-bottom: 1px solid #ECECEC;
  box-sizing: border-box;
  flex-direction: var(--wrapper-direction, row);
}

.article-content {
  height: auto;
  flex: 1;
  min-width: 0;
  box-sizing: border-box;
}
.article-banner {
  flex: 0 0 auto;
  border-radius: 15px;
  max-width: var(--banner-width, 275px);
  width: var(--banner-width, 275px);
  aspect-ratio: 16 / 9; /* 设置宽高比为 16:9 */
  background-color: #f2f2f2;
  background-size: cover;
  background-repeat: no-repeat;
  background-position: center;
  order: var(--banner-order, 0);
  box-sizing: border-box;
}

.title-wrapper {
  height: var(--title-wrapper-height, 40px);
  padding-bottom: var(--title-wrapper-padding-bottom, 15px);
  overflow: hidden;
  box-sizing: border-box;
}

.title {
  font-weight: 700;
  font-size: var(--title-font-size, 28px);
  line-height: var(--title-line-height, 40px);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  color: #000;
  box-sizing: border-box;
}

.content-wrapper {
  max-height: var(--content-max-height, 48px);
  overflow: hidden;
  box-sizing: border-box;
}

.content {
  font-size: var(--content-font-size, 16px);
  line-height: var(--content-line-height, 24px);
  font-weight: 400;
  font-style: normal;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
  color: #272848 !important;
  box-sizing: border-box;
}

.reading-time {
  color: #717991;
  font-size: var(--time-font-size, 14px);
  line-height: var(--time-line-height, 20px);
  padding-top: var(--time-padding-top, 24px);
  box-sizing: border-box;
}

.event-type {
  color: #717991;
  font-size: var(--time-font-size, 14px);
  line-height: var(--time-line-height, 20px);
  margin-bottom: var(--type-margin-bottom, 15px);
  box-sizing: border-box;
}

/* 移除媒体查询，完全通过 CSS 变量控制 */
/* 防止内容溢出 */
.article-container * {
  max-width: 100%;
  box-sizing: border-box;
}
</style>