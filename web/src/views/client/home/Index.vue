<!--
User: xuqing
Date: 23:00
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, reactive, onMounted, watch} from "vue"
import Big from "@/components/article/Big.vue"
import Right from "@/components/article/Right.vue";
import AdBulb from "@/components/ad/write/Bulb.vue"
import Tabs from "@/components/tab/Tabs.vue"
import {questionAPI} from "@/api/modules/question.js"
import {feedbackAPI} from "@/api/modules/feedback.js"
import {categoryAPI} from "@/api/modules/category.js"
import Button from "@/components/button/Button.vue";
import {useMessage} from "naive-ui"
import {useRouter, useRoute} from "vue-router"

const router = useRouter()

const route = useRoute()

const message = useMessage()

const banner = ref({})

const searchListForm = ref({
  //category_id: route.name === 'Home' ? 0 : parseInt(route.params.id),
  category_name: route.name === 'Home' ? undefined : route.params.name,
  page: 1,
  page_size: 5,
  type: "latest"
})

const getList = async (recommend = undefined, recommend_cat = undefined) => {
  try {
    if ((recommend && recommend >= 0) || (recommend_cat && recommend_cat >= 0)) {
      searchListForm.value.recommend = recommend
      searchListForm.value.recommend_cat = recommend_cat
      searchListForm.value.page_size = 1
      searchListForm.value.page = 1
    } else {
      searchListForm.value.recommend = undefined
      searchListForm.value.recommend_cat = undefined
      searchListForm.value.page_size = 5
    }
    if (category.value) {
      searchListForm.value.category_id = category.value.category_id
      searchListForm.value.category_name = undefined
    } else {
      searchListForm.value.category_id = undefined
    }
    let searchForm = JSON.parse(JSON.stringify(searchListForm.value))
    if (route.name === "Search") {
      for (let key in route.query) {
        searchForm[key] = route.query[key]
        if (key === 'category_id') {
          searchForm.category_id = parseInt(route.query[key])
        }
      }

    }
    const {data} = await questionAPI.list(searchForm)
    return data
  } catch (e) {
    message.error(e.errMsg)
    return []
  }
}

const list = ref([])

const lock = ref(false)
const is_end = ref(false)

const handleLoad = async () => {
  if (is_end.value) return
  if (lock.value) return
  lock.value = true
  searchListForm.value.page += 1
  const data = await getList()
  if (data && data.length > 0) {
    list.value.push(...data)
  } else {
    is_end.value = true
  }
  lock.value = false
}

const onChangeTab = async (val) => {
  is_end.value = false
  lock.value = false
  searchListForm.value.type = val
  searchListForm.value.page = 1
  list.value = await getList()
}

const getRecommendArticle = async () => {
  let data
  if (route.name === "Home") {
    data = await getList(1, undefined)
  } else {
    data = await getList(undefined, 1)
  }
  if (data) {
    banner.value = data[0]
  } else {
    banner.value = {}
  }
}

const feedBackForm = reactive({
  content: undefined
})

const handleSubmitFeedBack = async () => {
  try {
    const {code} = await feedbackAPI.add(feedBackForm)
    if (code === 200) {
      message.success('Thanks for your feedback')
      feedBackForm.content = ''
    } else {
      message.error(e.msg)
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const category = ref(undefined)
const getCategory = async () => {
  if (route.name === 'Home' || route.name === 'Search') {
    category.value = undefined
    return
  }
  try {
    const {data} = await categoryAPI.get({is_client: 1, category_name: searchListForm.value.category_name})
    category.value = data[0]
  } catch (e) {
    // 不存在，跳回首页
    router.push('/')
  }
}

onMounted(async () => {
  await getCategory()
  await getRecommendArticle()
})

watch(() => route.params.name, async (val) => {
  if (route.name === 'Home' || route.name === 'Search') {
    searchListForm.value.category_name = undefined
  } else {
    searchListForm.value.category_name = val
  }
  await getCategory()
  await getRecommendArticle()
  searchListForm.value.type = 'latest'
  await onChangeTab(searchListForm.value.type)
})

watch(() => route.query.time, async (val) => {
  if (route.name !== 'Search') return
  searchListForm.value = route.query
  searchListForm.value.page = 1
  searchListForm.value.type = "latest"
  delete searchListForm.value.time
  await onChangeTab(searchListForm.value.type)
})

</script>

<template>
  <div class="category-title" v-if="category">{{ category.category_name }}</div>
  <n-infinite-scroll :distance="100" @load="handleLoad">
    <Big v-if="Object.keys(banner).length>0 && route.name !== 'Search'" :item="banner"/>
    <AdBulb v-if="route.name !== 'Search'"
            @handleButton="router.push('/detail/edit'+(route.params.id?`/${route.params.id}`:''))"/>
    <Tabs
        default-value="latest"
        :value="searchListForm.type"
        @on-change-callback="onChangeTab"
        :list="[{key:'latest',value:'Latest'},{key:'popular',value:'Popular'}]"/>
    <Right v-for="(item,index) in list" :class="index!==list.length?'hr':''" :item="item"/>
    <div class="text" v-if="lock">Loading...</div>
  </n-infinite-scroll>
  <n-divider style="margin-top: 30px;margin-bottom: 40px"/>
  <div class="feedback" v-if="route.name==='Home'">
    <div class="feedback-title">Feedback</div>
    <n-input
        v-model:value="feedBackForm.content"
        class="feedback-textarea"
        :rows="5"
        type="textarea"
        placeholder="Dear users, thank you for using! In order to create a better platform, we look forward to receiving your valuable comments and suggestions:"
    />
    <Button @click="handleSubmitFeedBack" class="feedback-submit" width="50px">Submit
    </Button>
  </div>
</template>

<style scoped>
.hr {
  border-bottom: 1px solid #E5E6EA;
}

.text {
  text-align: center;
  margin: 20px;
  font-size: 12px;
  color: #717991;
}

.feedback {
  height: auto;
  border-radius: 15px;
  border: 1px solid #ECECEC;
  margin-bottom: 70px;
  padding: 15px;
}

.feedback-title {
  width: 100%;
  font-family: var(--font-family-btn), serif;
  font-weight: bold;
  font-size: 16px;
  color: #000000;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.feedback-textarea {
  margin-top: 15px;
  margin-bottom: 10px;
}

.feedback-submit {
  margin-bottom: 5px;
}

.category-title {
  width: 100%;
  font-size: 56px;
  color: #000000;
  line-height: 56px;
  font-style: normal;
  text-transform: none;
  padding-bottom: 30px;
  padding-top: 20px;
  text-align: center;
  border-bottom: 1px solid #ececec;
  margin-bottom: 30px;
}

@media (max-width: 1000px) {
  .category-title {
    font-size: 30px;
    line-height: 30px;
    padding-bottom: 10px;
    margin-bottom: 0;
    padding-top: 40px;
  }
}
</style>