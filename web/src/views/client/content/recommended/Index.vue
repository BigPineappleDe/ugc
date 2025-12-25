<!--
User: xuqing
Date: 15:58
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 推荐模块
 -->

<script setup>
import {ref, onMounted, watch} from "vue"
import {useRouter} from "vue-router"
import {questionAPI} from "@/api/modules/question.js"
import {useMessage} from "naive-ui"
import BannerImage from "@/assets/images/banner.png";
import {useDetailStoreHook} from "@/stores/modules/detail.js"

const detailStore = useDetailStoreHook()

const message = useMessage()

const router = useRouter()

const list = ref([])

const timer = ref(null)

const getList = async () => {
  try {
    const {data} = await questionAPI.list({
      page: 1,
      page_size: 10,
      category_id: detailStore.categoryId
    })
    if (data) {
      list.value = data
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const init = async () => {
  if (timer.value) clearTimeout(timer.value)
  timer.value = setTimeout(() => {
    getList()
  }, 500)
}


const getBannerImage = (url) => {
  if (url === "") return BannerImage
  return url
}

onMounted(() => {
  if (detailStore.categoryId) init()
})

watch(() => detailStore.categoryId, (val) => {
  init()
})


</script>

<template>
  <div class="recommended-container">
    <div class="content">
      <div class="title">Recommended Article</div>
      <div class="list">
        <n-grid cols="1 400:2" :x-gap="40" :y-gap="40">
          <n-grid-item v-for="item in list" class="recommended-target"
                       @click="router.push(`/detail/${item.question_id}/${item.title}`)">
            <div class="bg"
                 :style="{backgroundImage: `url(${getBannerImage(item.banner)})`}"/>
            <div class="bg-title">{{ item.title }}</div>
            <div class="bg-category">{{ item.category.category_name }}</div>
          </n-grid-item>
        </n-grid>
      </div>
    </div>
  </div>
</template>

<style scoped>
.recommended-container {
  width: 100%;
  height: auto;
  padding-top: 32px;
  padding-bottom: 40px;
  background: #f5f5f5;
}

.content {
  width: calc(100% - 10px);
  max-width: calc(800px - 10px);
  margin: 0 auto;
}

.title {
  height: 60px;
  font-size: 28px;
  font-weight: bold;
  border-bottom: 1px solid #E5E6EA;
}

.list {
  padding-top: 40px;
  padding-bottom: 40px;
}

.bg {
  width: 100%;
  height: 200px;
  background-position: center;
  background-size: cover;
  background-repeat: no-repeat;
}

.bg-title {
  font-weight: bold;
  font-size: 18px;
  line-height: 24px;
  color: #272848;
  margin-top: 16px;
  margin-bottom: 16px;
  /* 精确控制高度和文本溢出 */
  height: 48px; /* 2行 × 24px行高 */
  overflow: hidden;
  text-overflow: ellipsis;
  display: -webkit-box;
  -webkit-box-orient: vertical;
  -webkit-line-clamp: 2;
  word-wrap: break-word;
  word-break: break-word;
}

.bg-category {
  font-size: 14px;
  line-height: 20px;
  color: #717991;
}

.recommended-target {
  cursor: pointer;
}

@media (max-width: 1000px) {
  .recommended-container{
    padding-top: 12px;
  }
  .content{
    width: 90%;
  }
  .title {
    height: 40px;
    font-size: 18px;
    font-weight: bold;
    border-bottom: 1px solid #E5E6EA;
  }
  .list{
    padding-top: 20px;
    padding-bottom: 20px;
  }
}
</style>