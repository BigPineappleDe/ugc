<!--
User: xuqing
Date: 22:59
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, onMounted, ref} from "vue"

import HeartSVG from "@/assets/icons/heart.svg"
import Heart2SVG from "@/assets/icons/heart-2.svg"
import Commit1SVG from "@/assets/icons/comment-1.svg"
import CommitSVG from "@/assets/icons/comment.svg"
import SendSVG from "@/assets/icons/send.svg"
import StartSVG from "@/assets/icons/start.svg"
import Start1SVG from "@/assets/icons/start-1.svg"
import {useRouter} from "vue-router";
import BannerImage from "@/assets/images/banner.png";
import {questionAPI} from "@/api/modules/question.js"
import Share from "@/components/share/Share.vue";
import {formatYearMonthDay} from "@/utils/base.js";


const router = useRouter()

const props = defineProps({
  item: {
    type: Object,
    default: () => {
      return {
        banner: "",
        title: "",
        content: "",
        is_comment: 0,
        is_collect: 0,
        answer_count: 112,
      }
    }
  }
})

const like = ref({
  is: props.item.is_like,
  count: props.item.like_count
})

const collection = ref({
  is: props.item.is_collect,
  //count: props.item.collect_count
})

const likeArticle = async () => {
  try {
    const {code} = await questionAPI.like({
      question_id: props.item.question_id
    })
    if (code === 200) {
      like.value.is = like.value.is === 1 ? 0 : 1
      like.value.count = like.value.is ? like.value.count + 1 : like.value.count - 1
    }
  } catch (e) {
    console.log(e)
  }
}

const collectionArticle = async () => {
  try {
    const {code} = await questionAPI.collection({
      question_id: props.item.question_id
    })
    if (code === 200) {
      collection.value.is = collection.value.is === 1 ? 0 : 1
      //collection.value.count = collection.value.is ? collection.value.count + 1 : collection.value.count - 1
    }
  } catch (e) {
    console.log(e)
  }
}


const getBannerImage = () => {
  if (props.item.banner === "") return BannerImage
  return props.item.banner
}

onMounted(() => {

})

const showShareModal = ref(false)

const getShareUrl = () => {
  return window.location.origin + '/detail/' + props.item.question_id + "/" + props.item.title
}

</script>

<template>
  <div class="article-container">
    <div class="article-wrapper" @click="router.push('/detail/' + props.item.question_id+'/'+props.item.title)">
      <div class="cover" v-if="props.item.banner !== ''" style="background: #f2f2f2">
        <img
            style="border-radius: 15px"
            width="100%"
            :src="getBannerImage()" alt="">
      </div>
      <div class="title">{{ props.item.title }}</div>
      <div class="content-wrapper">
        <div class="content" v-html="props.item.text_content"></div>
      </div>
      <div class="reading-time">{{ formatYearMonthDay(props.item.created_at) }}</div>
    </div>
    <div class="icon">
      <n-flex :size="18" justify="left" align="center">
        <div class="btn-icon" @click="likeArticle()">
          <Heart2SVG class="icon-svg" v-if="like.is===0"/>
          <HeartSVG class="icon-svg" v-else/>
          <p v-if="like.count >0">{{ like.count }}</p>
        </div>
        <div class="btn-icon" @click="router.push(`/detail/${props.item.question_id}#reply`)">
          <CommitSVG class="icon-svg"/>
          <Commit1SVG class="icon-svg" v-if="false"/>
          <p v-if="props.item.answer_count>0">{{ props.item.answer_count }}</p>
        </div>
        <div class="btn-icon" @click="showShareModal=true">
          <SendSVG class="icon-svg"/>
        </div>
        <div class="btn-icon" @click="collectionArticle()">
          <StartSVG class="icon-svg" v-if="collection.is===0"/>
          <Start1SVG class="icon-svg" v-else/>
        </div>
      </n-flex>
    </div>
  </div>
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
.article-container {
  width: 100%;
  height: auto;
  padding: 20px 0;
  /*background: #ececec;*/
}

.article-wrapper {
  cursor: pointer;
}

.cover > img {
  width: 100%;
  aspect-ratio: 16 / 9;
  object-fit: cover;
}

.title {
  padding-top: 33px;
  padding-bottom: 16px;
  font-weight: 700;
  font-size: 28px;
  line-height: 40px;
}

.content-wrapper {
  max-height: 48px;
  overflow: hidden;
}

.content {
  font-size: 20px;
  line-height: 24px;
  font-weight: normal;
  font-style: normal;
  /* 移除固定高度，使用包装器控制 */
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
  text-overflow: ellipsis;
  color: #272848 !important;
}

.reading-time {
  color: #717991;
  font-size: 14px;
  line-height: 20px;
  padding-top: 24px;
  padding-bottom: 24px;
}

.icon {
  color: #5C5C66;
  font-size: 14px;
}

.icon-svg {
  width: 20px;
  height: 20px;
  flex-shrink: 0;
  /* 确保图标垂直居中 */
  align-self: center;
}

.btn-icon {
  display: flex;
  align-items: center;
  line-height: 20px;
  cursor: pointer;
  min-width: 40px;
  text-align: left;
  vertical-align: middle;
}

.btn-icon:deep(p) {
  margin-left: 10px;
  align-self: center;
}

@media (max-width: 1000px) {

  .title {
    font-size: 16px;
    padding-top: 0;
    line-height: 1.5;
    padding-bottom: 0;
    /* 超过两行缩略 */
    display: -webkit-box;
    -webkit-line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    margin-bottom: 16px;
  }

  .content {
    font-size: 14px;
  }

  .reading-time {
    padding-top: 10px;
    padding-bottom: 10px;
  }
}
</style>