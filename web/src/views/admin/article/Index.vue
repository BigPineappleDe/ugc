<!--
User: xuqing
Date: 22:30
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, reactive, onMounted, watch} from "vue"
import {useMessage, NButton, NSpace, NSwitch} from "naive-ui"
import FormCard from "@/components/admin/card/Index.vue";
import {questionAdminAPI} from "@/api/modules/question.js"
import Content from "./Content.vue"
import Oper from "./Oper.vue"
import OperLogger from "./OperLogger.vue"
import UserCard from "./UserCard.vue"
import {userAPI} from "@/api/modules/user.js"

const message = useMessage()

const searchForm = reactive({
  search: "",
  status: "pending",
  time_sort: 1,
  is_admin: 1,
  report_count: 1,
  page: 1,
  page_size: 10,
})


const columns = ref([
  {
    title: "Title",
    key: "title",
    width: 320,
    ellipsis: true
  },
  {
    title: "Author",
    key: "author.username",
    width: 100
  },
  {
    title: "Submit At",
    key: "created_at",
    width: 120,
    sorter: 'default' // 启用排序
  },
  {
    title: "Report total",
    key: "report_count",
    width: 100,
    sorter: 'default' // 启用排序
  },
  {
    title: "Auditor",
    key: "auditor.username",
    width: 100
  },
  {
    title: "Hide",
    width: 100,
    render(row) {
      return h(NSwitch, {
        value: row.hidden,
        checkedValue: 1,
        uncheckedValue: 0,
        loading: !!row.loading,
        "on-update:value": async () => {
          row.loading = true
          try {
            await handleChangeHidden(row)
          }finally {
            row.loading = false
          }
        }
      })
    }
  },
  {
    title: "Recommend",
    width: 120,
    render(row) {
      return h(NSwitch, {
        value: row.recommend,
        checkedValue: 1,
        uncheckedValue: 0,
        loading: !!row.loading,
        "on-update:value": async () => {
          row.loading = true
          try {
            await handleChangeRecommend(row)
          }finally {
            row.loading = false
          }
        }
      })
    }
  },
  {
    title: "Feature",
    width: 120,
    render(row) {
      return h(NSwitch, {
        value: row.recommend_cat,
        checkedValue: 1,
        uncheckedValue: 0,
        loading: !!row.loading,
        "on-update:value": async () => {
          row.loading = true
          try {
            await handleChangeFeature(row)
          }finally {
            row.loading = false
          }
        }
      })
    }
  },
  {
    title: "Operate",
    fixed: "right",
    width: 180,
    render(row) {
      return h(NSpace, [
        h(
            NButton,
            {
              strong: true,
              tertiary: true,
              type: "primary",
              size: "small",
              onClick: async () => {
                handleShowModel(row)
              }
            },
            {default: () => "Review"}
        ),
        h(
            NButton,
            {
              strong: true,
              tertiary: true,
              type: "info",
              size: "small",
              onClick: async () => {
                handleChangeModel(row)
              }
            },
            {default: () => "Assign"}
        )
      ])
    }
  },
])

const showModal = ref(false)
const showChangeModal = ref(false)


const list = ref([])
const total = ref(0)

const paginationConfig = ref({
  page: searchForm.page,
  pageSize: searchForm.page_size,
  itemCount: 0,
  onChange: async (page) => {
    searchForm.page = page
    await getList()
  },
})

const getList = async () => {
  try {
    const {data} = await questionAdminAPI.get(searchForm)
    list.value = data.list ?? []
    total.value = data.count
    paginationConfig.value.itemCount = total.value
    paginationConfig.value.page = searchForm.page
    paginationConfig.value.pageSize = searchForm.page_size
  } catch (e) {
    message.error(e.message)
  }
}

const handleSearch = async () => {
  searchForm.page = 1
  await getList()
}

const showItem = ref({})
const handleShowModel = (row) => {
  showModal.value = true
  showItem.value = row
}

const handleChangeModel = async (row) => {
  showChangeModal.value = true
  showItem.value = row

  userPage.value = 1
  await getUserList()
}

const handleChangeRecommend = async (row) => {
  await questionAdminAPI.editStatus(row.question_id, "recommend")
  await getList()
}

const handleChangeHidden = async (row) => {
  await questionAdminAPI.editStatus(row.question_id, "hidden")
  await getList()
}
const handleChangeFeature = async (row) => {
  await questionAdminAPI.editStatus(row.question_id, "recommend_cat")
  await getList()
}

const userLoadingRef = ref(false)
const userPage = ref(1)
const userTotal = ref(0)
const userList = ref([])
const getUserList = async (query = undefined) => {
  try {
    const {data} = await userAPI.getUserList({
      username: query,
      page: userPage.value,
      page_size: 10,
      is_admin: 1,
    })
    userTotal.value = data.total
    userList.value = data.list
  } catch (e) {
    message.error(e.message)
  }
}

const handleUserSearch = async (query) => {
  if (!query.length) {
    userList.value = [];
    return;
  }
  userLoadingRef.value = true
  await getUserList(query)
  userLoadingRef.value = false
}

const handleChangeSubmit = async () => {
  if (showItem.value.auditor_id === 0) {
    message.error('Please select an auditor')
    return
  }
  try {
    await questionAdminAPI.editAuditor(showItem.value.question_id, showItem.value.auditor_id)
    message.success('Success')
    showChangeModal.value = false
    await getList()
  } catch (e) {
    message.error(e.errMsg)
  }
}
const handleSorterChange = async (sorter) => {
  if (sorter.columnKey === 'created_at') {
    // 时间排序:  ascend-升序 descend-降序
    searchForm.time_sort = sorter.order === 'descend' ? 1 : 0;
  } else if (sorter.columnKey === 'report_count') {
    // 举报数排序:  ascend-升序 descend-降序
    searchForm.report_count = sorter.order === 'descend' ? 1 : 0;
  }

  searchForm.page = 1; // 回到第一页
  await getList();
}


onMounted(() => {
  getList()
})

watch(() => showModal.value, async (val) => {
  if (!val) await getList()
})


</script>

<template>
  <FormCard :add="false" @reload="getList">
    <template #search>
      <n-flex>
        <n-radio-group style="width: 100%" size="small" @change="handleSearch" v-model:value="searchForm.status">
          <n-radio-button value="pending" label="Pending Review"/>
          <n-radio-button value="approved" label="Approved"/>
          <n-radio-button value="hidden" label="Hidden"/>
        </n-radio-group>
        <n-input @input="handleSearch" v-model:value="searchForm.search" placeholder="Search by title or content"/>
      </n-flex>
    </template>
    <template #content>
      <n-data-table
          :scroll-x="1000"
          :remote="true"
          :columns="columns"
          :data="list"
          :bordered="false"
          :single-line="false"
          :pagination="paginationConfig">
      </n-data-table>
    </template>
  </FormCard>
  <n-modal v-model:show="showModal" title="Content and Audit Details" preset="card"
           :style="{width:'90%',height:'100%'}">
    <n-row :gutter="16">
      <n-col :span="18">
        <n-flex>
          <Content :item="showItem"/>
          <OperLogger :item="showItem"/>
        </n-flex>
      </n-col>
      <n-col :span="6">
        <UserCard :item="showItem"/>
        <Oper :item="showItem" @callback="showModal=false"/>
      </n-col>
    </n-row>
  </n-modal>
  <n-modal v-model:show="showChangeModal" title="Assign reviewers" preset="card"
           :style="{width:'500px',height:'100%'}">
    <n-select
        v-model:value="showItem.auditor_id"
        filterable
        placeholder="搜索歌曲"
        :options="userList"
        :loading="userLoadingRef"
        label-field="username"
        value-field="user_id"
        clearable
        remote
        @search="handleUserSearch"
    />
    <br>
    <n-button type="primary" ghost @click="handleChangeSubmit">Confirm</n-button>
  </n-modal>

</template>

<style scoped>

</style>