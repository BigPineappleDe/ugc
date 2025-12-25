<!--
User: xuqing
Date: 14:56
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, reactive, onMounted, h} from "vue"
import {NButton, NFlex, NPopover, NSpace, useMessage} from "naive-ui"
import {questionAPI, questionAdminAPI} from "@/api/modules/question.js"
import Card from "@/components/admin/card/Index.vue";
import {formatTimestampWithTime} from "@/utils/base.js"
import UserIcon from "@/components/user/Icon.vue"
import UserCard from "@/components/user/Card.vue"

const message = useMessage()

const searchForm = reactive({
  page: 1,
  page_size: 50,
  is_admin: 1,
  status: 0,
  type: 'default', //latest
})

const list = ref([])
const total = ref(0)

const getList = async () => {
  try {
    const {data} = await questionAPI.list(searchForm)
    list.value = data.list
    total.value = data.count
    paginationConfig.value.itemCount = total.value
    paginationConfig.value.page = searchForm.page
    paginationConfig.value.pageSize = searchForm.page_size
  } catch (e) {
    message.error(e.errMsg)
  }
}

const columns = ref([
  {
    title: "Article ID",
    key: "question_id",
    width: 100
  },
  {
    title: "Title",
    key: "title",
    render(row) {
      return h(
          "div",
          {
            style: "text-decoration: underline;cursor: pointer;",
            onClick: () => {
              window.open("/detail/" + row.question_id + "/" + row.title)
            }
          },
          {default: () => row.title,},
      )
    },
  },
  {
    title: "Categories",
    key: "categories",
    render(row) {
      return row.category.category_name
    },
    width: 100
  },
  {
    title: "Author",
    key: "author_username",
    render(row) {
      return h(
          NPopover,
          {
            trigger: "hover",
            placement: "bottom-start",
          },
          {
            trigger: () => h(NFlex, {align: "center",}, [[
              h(
                  UserIcon,
                  {
                    url: row.author_avatar_url,
                    size: 30
                  }
              ),
              h(
                  "div",
                  {},
                  {default: () => row.author_username}
              ),
            ]]),
            default: () => h(UserCard, {userId: row.author_id})
          },
      )
    },
    width: 200
  },
  {
    title: "Published At",
    key: "created_at",
    sorter: true,  // 启用排序
    defaultSortOrder: "ascend",
    render(row) {
      return formatTimestampWithTime(row.created_at)
    },
    width: 150
  },
  {
    title: "Status",
    key: "status",
    render(row) {
      return h(
          'div',
          {
            style: {color: row.status === 1 ? '#67c23a' : '#f56c6c'}
          },
          {default: () => row.status === 1 ? 'Pass' : 'Overruled'}
      )
    },
    width: 100
  },
  {
    title: "Review",
    width: 158,
    fixed: 'right',
    render(row) {
      let childVNodes = [
        h(
            NButton,
            {
              strong: true,
              tertiary: true,
              type: "info",
              size: "small",
              onClick: () => handleChangeReview(row, 1)
            },
            {default: () => "Pass"}
        ),
        h(
            NButton,
            {
              strong: true,
              tertiary: true,
              type: "error",
              size: "small",
              onClick: () => handleChangeReview(row, 2)
            },
            {default: () => "Overruled"}
        )
      ]

      if (row.status === 1) {
        // 去掉Pass 也就是第一个
        childVNodes.shift()
      }
      if (row.status === 2) {
        // 去掉Overruled 也就是第二个
        childVNodes.pop()
      }

      return h(NSpace, childVNodes);
    }
  },
])

const handleChangeStatus = async () => {
  searchForm.page = 1
  await getList()
}

const paginationConfig = ref({
  page: searchForm.page,
  pageSize: searchForm.page_size,
  itemCount: 0,
  onChange: async (page) => {
    searchForm.page = page
    await getList()
  },
})

const handleChangeReview = async (row, status) => {
  try {
    const {code} = await questionAdminAPI.reviewArticle({question_id: row.question_id, status: status})
    if (code === 200) {
      message.success("Success")
    }
    await getList()
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleSorterChange = async (sorter) => {
  if (!sorter.order) return
  if (sorter.order === 'descend') {
    searchForm.type = 'latest'
  } else {
    searchForm.type = 'default'
  }
  await getList()
}

onMounted(() => {
  getList()
})

</script>

<template>
  <Card @reload="init()" :add="false">
    <template #search>
      <n-form-item>
        <n-radio-group v-model:value="searchForm.status" @change="handleChangeStatus">
          <n-radio-button :value="0">Pending Review</n-radio-button>
          <n-radio-button :value="1">Pass</n-radio-button>
          <n-radio-button :value="2">Overruled</n-radio-button>
        </n-radio-group>
      </n-form-item>
    </template>
    <template #content>
      <n-data-table
          :remote="true"
          v-if="total>0"
          @update:sorter="handleSorterChange"
          :scroll-x="1000"
          :columns="columns"
          :data="list"
          :bordered="false"
          :single-line="false"
          :pagination="paginationConfig"
      />
      <n-empty v-else description="Nothing..."/>
    </template>
  </Card>
</template>

<style scoped>

</style>