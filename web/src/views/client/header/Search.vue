<!--
User: xuqing
Date: 12:46
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {NIcon, NInput} from "naive-ui";
import SearchOutline from "@/assets/icons/search.svg";
import Button from "@/components/button/Button.vue";
import {h, onMounted, onUnmounted, ref,defineEmits,defineProps} from "vue";
import {useRoute, useRouter} from "vue-router"
import {categoryAPI} from "@/api/modules/category.js";
import {tagsAPI} from "@/api/modules/tags.js";
import {useSysStoreHook} from "@/stores/modules/sys.js"
import {CloseOutlined} from "@vicons/antd"
const emits = defineEmits(['closeCallback'])

const router = useRouter()
const route = useRoute()
const sysStore = useSysStoreHook()

const props = defineProps({
  close: {
    type: Boolean,
    default: false
  }
})

const search = ref({
  category_id: route.query.category_id ? parseInt(route.query.category_id) : undefined,
  content: route.query.content,
  content_type: route.query.content_type,
  release_date: route.query.release_date,
})
const releaseDateOptions = ref([
  {
    label: "Any time",
    value: "any"
  },
  {
    label: "The past 24 hours",
    value: "24h"
  },
  {
    label: "The past 7 days",
    value: "7d"
  },
  {
    label: "The past 30 days",
    value: "30d"
  },
  {
    label: "The past 1 year",
    value: "1y"
  }
])

function renderIcon(icon) {
  return () => {
    return h(NIcon, null, {
      default: () => h(icon)
    });
  };
}

const showSearchPopover = ref(false)
const popoverTimer = ref(null)

const handlePopoverMouseEnter = () => {
  if (sysStore.isMobile) {
    return
  }
  // 清除可能存在的定时器
  if (popoverTimer.value) {
    clearTimeout(popoverTimer.value)
  }
  showSearchPopover.value = true
}

const handlePopoverMouseLeave = () => {
  if (sysStore.isMobile) {
    return
  }
  // 设置延迟关闭，避免鼠标在input和popover之间移动时立即关闭
  popoverTimer.value = setTimeout(() => {
    showSearchPopover.value = false
  }, 500)
}

const handleSearch = async () => {
  showSearchPopover.value = false
  if (popoverTimer.value) {
    clearTimeout(popoverTimer.value)
    popoverTimer.value = null
  }
  //加一个随机数
  search.value.time = Date.now()
  await router.push({
    path: '/search',
    query: search.value
  })
  emits('closeCallback')
}


const categoryList = ref([])

const getCategoryList = async () => {
  try {
    const {data} = await categoryAPI.get({is_client: 1})
    categoryList.value = data
  } catch (e) {
    console.log(e)
  }
}

const tagsList = ref([])
const getTagList = async () => {
  try {
    const {data} = await tagsAPI.getTagList({page: 1, page_size: 5})
    tagsList.value = data
  } catch (e) {
    console.log(e)
  }
}

const handleClickSearch = () => {
  if (sysStore.isMobile) {
    return
  }
  showSearchPopover.value = true
}

// 清理定时器
onUnmounted(() => {
  if (popoverTimer.value) {
    clearTimeout(popoverTimer.value)
  }
})


onMounted(() => {
  getCategoryList();
  getTagList()
})
</script>

<template>
  <n-popover
      :show="showSearchPopover"
      placement="bottom-start"
      trigger="click"
      @mouseenter="handlePopoverMouseEnter"
      @mouseleave="handlePopoverMouseLeave"
      @update:show="(value) => {if(sysStore.isMobile) {return;} showSearchPopover = value}"
  >
    <template #trigger>
      <n-input
          @click="handleClickSearch"
          class="search"
          v-model:value="search.content"
          @keydown.enter="handleSearch"
          @mouseleave="handlePopoverMouseLeave"
          placeholder="What are you looking for?">
        <template #prefix>
          <SearchOutline class="search-icon"/>
        </template>
        <template #suffix>
          <n-icon v-if="props.close" :size="24" @click="emits('closeCallback')">
            <CloseOutlined />
          </n-icon>
        </template>
      </n-input>
    </template>
    <div class="search-popover">
      <n-form>
        <n-form-item label="Suggested popular search terms">
          <n-flex :size="12">
            <div
                class="search-popover-tags"
                @click="search.content = item.tag_name"
                v-for="item in tagsList">
              {{ item.tag_name }}
            </div>
          </n-flex>
        </n-form-item>
        <n-form-item label="Category">
          <n-select
              clearable
              label-field="category_name"
              value-field="category_id"
              v-model:value="search.category_id"
              placeholder="Please choose a topic"
              :options="categoryList"/>
        </n-form-item>
        <n-form-item label="Content type">
          <n-radio-group v-model:value="search.content_type">
            <n-space item-style="display: flex;">
              <n-radio value="all" label="All"/>
              <n-radio value="article" label="Article"/>
              <n-radio value="user" label="User"/>
            </n-space>
          </n-radio-group>
        </n-form-item>
        <n-form-item label="Release date">
          <n-select v-model:value="search.release_date" :options="releaseDateOptions"/>
        </n-form-item>
        <n-form-item>
          <Button @click="handleSearch">Search</Button>
        </n-form-item>
      </n-form>
    </div>
  </n-popover>
</template>

<style scoped>

.search {
  max-width: 410px;
  min-width: 100px;
  height: 50px;
  line-height: 50px;
  background: #E9E9E9;
  border-radius: 36px;
  align-self: center;
}

/* 设置输入框字体大小 */
.search :deep(.n-input__input-el) {
  font-size: 16px !important;
  line-height: 24px !important;
  height: 50px;
  font-family: var(--font-family-btn), serif !important;
}

/* 更精确地设置 placeholder 样式 */
.search :deep(.n-input__placeholder>span) {
  font-size: 16px !important;
  line-height: 24px !important;
  font-family: var(--font-family-btn), serif !important;
}

.search :deep(.n-input__placeholder-inner) {
  font-size: 16px !important;
  line-height: 24px !important;
}

.search :deep(.n-input__prefix) {
  font-size: 16px !important;
  line-height: 24px !important;
  margin-right: 10px !important;
}


/* 移除边框 */
.search :deep(.n-input__border) {
  /*border: none;*/
}


.search :deep(.n-input__state-border) {
  display: none !important;
}

.search :deep(.n-input.n-input__focus) {
  border-color: inherit !important;
  box-shadow: none !important;
}


.search-popover {
  width: 410px;
  padding-top: 20px;
  padding-bottom: 20px;
}

.search-popover-tags {
  font-family: var(--font-family-btn), serif;
  font-size: 12px;
  padding: 0 10px;
  border: 1px solid #ececec;
  border-radius: 50px;
  cursor: pointer;
}

.search-popover:deep(.n-form-item-label__text) {
  font-size: 20px;
  line-height: 32px;
}

@media (max-width: 1000px) {

  .search{
    height: 35px;
    line-height: 35px;
  }
  /* 设置输入框字体大小 */
  .search :deep(.n-input__input-el) {
    height: 35px;
  }
  .search-popover {
    width: 100%;
    padding-top: 10px;
    padding-bottom: 10px;
  }

  .search-popover:deep(.n-form-item-label__text) {
    font-size: 16px;
    line-height: 28px;
  }

  .search-popover:deep(.n-form-item-feedback-wrapper) {
    display: none;
  }
}
</style>