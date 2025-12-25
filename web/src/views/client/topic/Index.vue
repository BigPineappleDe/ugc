<!--
User: xuqing
Date: 14:56
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, reactive, onMounted, watch} from "vue"
import Card from "./Card.vue"
import Button from "@/components/button/Button.vue"
import Tabs from "@/components/tab/Tabs.vue"
import Right from "@/components/article/Right.vue"
import UserIcon from "@/components/user/Icon.vue"
import {questionAPI} from "@/api/modules/question.js"
import {useRoute, useRouter} from "vue-router"
import {useMessage} from "naive-ui"
import {tagsAPI} from "@/api/modules/tags.js"
import {subscribeTagAPI, subscribeUserAPI} from "@/api/modules/subscribe.js";
import {useUserStoreHook} from "@/stores/modules/user.js"
import defaultBannerImage from "@/assets/images/banner.png"
import OtherButton from "@/components/button/OtherButton.vue";
import Share from "@/components/share/Share.vue";
import {REPORT_TYPE} from "@/constants/report.js"


const userStore = useUserStoreHook()

const message = useMessage()
const route = useRoute()
const router = useRouter()

const lock = ref(false)
const isEnd = ref(false)
const list = ref([])

const searchForm = reactive({
  type: 'latest',
  page: 1,
  page_size: 10,
  tag_name: route.params.id
})

const onChangeTab = async (val) => {
  isEnd.value = false
  lock.value = false
  searchForm.type = val
  searchForm.page = 1
  list.value = await getTopicList()
}

const getTopicList = async () => {
  try {
    if (!tagInfo.value.tag_id) await init()
    let search = JSON.parse(JSON.stringify(searchForm))
    search.tag_id = tagInfo.value.tag_id
    const {data} = await questionAPI.getTopicList(search)
    return data
  } catch (e) {
    message.error(e.errMsg)
    return []
  }
}

const handleLoad = async () => {
  if (isEnd.value) return
  if (lock.value) return
  lock.value = true
  searchForm.page += 1
  const data = await getTopicList()
  if (data && data.length > 0) {
    list.value.push(...data)
  } else {
    isEnd.value = true
  }
  lock.value = false
}

const topUserList = ref([])
const getTopUserList = async () => {
  const {data} = await tagsAPI.getTopUserList(tagInfo.value.tag_id)
  topUserList.value = data
}


const handleClickSubscribe = async (userId) => {
  try {
    const {code} = await subscribeUserAPI.event(userId)
    if (code === 200) {
      message.success('Subscribe Success')
      await getTopUserList()
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const tagList = ref([])
const getTagSameList = async () => {
  try {
    const {data} = await tagsAPI.getSameList(tagInfo.value.tag_id)
    tagList.value = data
  } catch (e) {
    message.error(e.errMsg)
  }
}

const subscribe = ref(false)
const getUserSubscribeTag = async () => {
  try {
    const {data} = await subscribeTagAPI.getUserSubscribeTag(tagInfo.value.tag_id)
    subscribe.value = !!data
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleClickTagSubscribe = async () => {
  await subscribeTagAPI.eventUserSubscribeTag(tagInfo.value.tag_id)
  await getUserSubscribeTag()
}

const tagInfo = ref({})
const init = async () => {
  try {
    const {data} = await tagsAPI.get(searchForm.tag_name)
    tagInfo.value = data
  } catch (e) {
    message.error(e.errMsg)
  }
}

const tagCount = ref({
  view_count: 0,
  comment_count: 0,
})
const getTagCount = async () => {
  try {
    const {data} = await tagsAPI.count(tagInfo.value.tag_id)
    tagCount.value = data
  } catch (e) {
    message.error(e.errMsg)
  }
}

const detail = ref({})
const geDetail = async () => {
  if (!route.params.qid) return
  const {data} = await questionAPI.get({question_id: parseInt(route.params.qid)})
  detail.value = data
}

onMounted(async () => {
  await init()
  await geDetail()
  await getTopUserList()
  await getTagSameList()
  await getUserSubscribeTag()
  await getTagCount()
})

watch(() => route.params.id, async (val) => {
  isEnd.value = false
  lock.value = false
  searchForm.page = 1
  searchForm.tag_name = val
  await init()
  list.value = await getTopicList()
  await geDetail()
  await getTopUserList()
  await getTagSameList()
  await getUserSubscribeTag()
  await getTagCount()
})



const getShareUrl = ()=>{
  return `${window.location.origin}${route.fullPath}`
}

const showShareModal = ref(false)

</script>

<template>
  <n-infinite-scroll :distance="10" @load="handleLoad">
    <div class="category-container">
      <div class="topic">
        <Card>
          <div class="top">
            <div class="top-bg" v-if="detail.banner">
              <img class="top-bg-img" :src="detail.banner"
                   width="100%" alt="">
            </div>
            <div class="top-content">
              <div class="top-title">{{ detail?.text_title }}</div>
              <div class="top-desc" v-html="detail?.text_content"/>
            </div>
          </div>
          <div class="top-btn">
            <n-flex justify="space-between">
              <n-flex :size="20">
                <div @click="handleClickTagSubscribe">
                  <Button v-if="!subscribe" background="#1AA3A3" color="#fff">Follow Topic</Button>
                  <Button background="#F3F3F3" color="#272848" v-else>Unsubscribe</Button>
                </div>
                <Button @click="showShareModal=true" background="#D3EA55" color="#272848">Share</Button>
              </n-flex>
              <OtherButton :business="REPORT_TYPE.TOPIC" :id="parseInt(route.params.id)" />
            </n-flex>
          </div>
        </Card>
        <Tabs
            :style="{marginTop: '24px',marginBottom: '24px'}"
            default-value="latest"
            :value="searchForm.type"
            @on-change-callback="onChangeTab"
            :list="[{key:'latest',value:'Latest'},{key:'popular',value:'Popular'}]"/>
        <div class="articles">
          <Right class="article-item" v-for="(item,index) in list" :item="item"/>
        </div>
      </div>
      <div class="sidebar">
        <Card>
          <n-flex justify="space-between">
            <div class="count">
              <div class="count-title">Views</div>
              <div class="count-value">{{ tagCount?.view_count }}</div>
            </div>
            <div class="sidebar-line"></div>
            <div class="count">
              <div class="count-title">Discuss</div>
              <div class="count-value">{{ tagCount?.comment_count }}</div>
            </div>
          </n-flex>
        </Card>
        <Card style="margin-top: 16px">
          <div class="related-title">Related articles</div>
          <div class="related-tags">
            <Button v-for="tag in tagList" height="35px" padding="0 10px" @click="router.push('/topic/'+tag.tag_name)">
              {{ tag.tag_name }}
            </Button>
          </div>
        </Card>
        <div class="contributor">
          <div class="contributor-title">Top contributor</div>
          <div class="contributor-list">
            <n-flex v-for="user in topUserList" justify="space-between" class="contributor-item">
              <n-flex :size="14">
                <UserIcon url="" :size="45"/>
                <div class="userinfo-body">
                  <div class="userinfo-username">{{ user.username }}</div>
                  <div class="userinfo-other">Certified Expert</div>
                </div>
              </n-flex>
              <div v-if="userStore.token" @click="handleClickSubscribe(user.user_id)">
                <Button
                    v-if="user.subscribe!==undefined &&user.subscribe===0"
                    height="35px"
                    background="#fff"
                    color="#1AA3A3"
                    border="1px solid #1AA3A3"
                    padding="0 10px"
                    font-size="14px">
                  Subscribe
                </Button>
                <Button
                    font-size="14px"
                    height="35px"
                    background="#F3F3F3"
                    color="#272848"
                    padding="0 10px"
                    v-else>Unsubscribe
                </Button>
              </div>
            </n-flex>
          </div>
        </div>
      </div>
    </div>
  </n-infinite-scroll>
  <n-modal
      v-model:show="showShareModal"
      title="Share"
      preset="card"
      :style="{width:'600px'}">
    <template #default>
      <Share :url="getShareUrl()" text="I found this fascinating, check it out!"></Share>
    </template>
  </n-modal>
</template>

<style scoped>
.category-container {
  width: 100%;
  height: auto;
  padding-top: 20px;
  padding-bottom: 40px;
  display: flex;
  margin: 0 auto;
  gap: 16px;
}

.topic {
  flex-basis: 800px;
  flex-grow: 1;
  max-width: 800px;
  width: 100%;
}

.sidebar {
  flex-basis: 356px;
  flex-grow: 0;
  max-width: 356px;
}

.top {
  width: 100%;
  height: auto;
  display: flex;
  gap: 16px;
}

.top-content {
  flex-basis: 537px;
  flex-grow: 1;
  max-width: 537px;
}

.top-bg {
  flex-basis: 195px;
  flex-grow: 0;
  max-width: 195px;
}

.top-bg-img {
  border-radius: 16px;
}

.top-title {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  width: 100%;
  font-weight: bold;
  font-size: 28px;
  color: #000000;
  line-height: 28px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  margin-bottom: 20px;
}

.top-desc {
  font-size: 16px;
  color: #717991;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.top-desc:deep(.top-more) {
  color: #1AA3A3;
  font-weight: bold;
  font-size: 16px;
  line-height: 24px;
  margin-left: 10px;
}

.top-btn {
  margin-top: 35px;
}

.sidebar-line {
  border-left: 1px dashed #D9D9D9;
}

.count {
  padding: 0 35px;
}

.count-title {
  font-weight: 400;
  font-size: 16px;
  color: #787878;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.count-value {
  font-weight: 400;
  font-size: 32px;
  color: #000000;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.related-title {
  font-weight: 400;
  font-size: 32px;
  color: #000000;
  text-align: left;
  font-style: normal;
  text-transform: none;
  margin-bottom: 30px;
}

.related-tags {
  display: flex;
  flex-wrap: wrap; /* 允许换行 */
  gap: 16px;
}

.related-tags:deep(.btn) {
  font-style: italic;
  background: rgba(26, 163, 163, 0.1) !important;
  color: #1AA3A3 !important;
}

.article-item {
  border-bottom: 1px solid #E5E6EA;
}

.contributor {
  margin-top: 45px;
}

.contributor-title {
  width: 100%;
  font-weight: 400;
  font-size: 32px;
  color: #000000;
  line-height: 40px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.contributor-item {
  width: 100%;
  height: auto;
  margin-top: 20px;
  margin-bottom: 20px;
}

.userinfo-username, .userinfo-other {
  font-family: var(--font-family-btn), serif;
}

.userinfo-username {
  font-weight: 400;
  font-size: 20px;
  color: #272848;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.userinfo-other {
  font-weight: 400;
  font-size: 14px;
  color: #717991;
  line-height: 20px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

@media (max-width: 1000px) {

  .category-container {
    width: 90%;
    flex-direction: column-reverse;
  }

  .topic {
    max-width: 100%;
  }
  .top {
    flex-direction: column;
  }

  .top-bg {
    flex-basis: auto;
    max-width: 100%;
    order: -1; /* 将图片移到上方 */
  }

  .top-content {
    flex-basis: auto;
    max-width: 100%;
  }


  .sidebar {
    max-width: 100%;
  }

  .top-btn:deep(.btn) {
    padding: 0 20px !important;
    height: 35px !important;
    font-size: 12px !important;
    line-height: 35px !important;
  }
}
</style>