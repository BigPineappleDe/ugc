<!--
User: xuqing
Date: 00:24
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import {h, onMounted, reactive, ref} from "vue"
import {feedbackAdminAPI} from "@/api/modules/feedback.js"
import {NButton,NTag, NSpace, useMessage} from "naive-ui"
import Card from "@/components/admin/card/Index.vue";

const message = useMessage()

const searchForm = reactive({
  status: 0,
  page: 1,
  page_size: 10,
})

const list = ref([])
const total = ref(0)
const columns = ref([
  {
    title: "ID",
    key: "id",
  },
  {
    title: "Content",
    key: "content",
  },
  {
    title: "Author",
    key: "author.username",
  },
  {
    title: "Submission time",
    key: "created_at",
  },
  {
    title: "Status",
    key: "status",
    render(row) {
      return h(
          NTag,
          {
            quaternary: true, type: row.status === 1?"success":'error', size: "small",
          },
          {default: () => row.status === 0 ? "Not processed" : "Processed"}
      )
    }
  },
  {
    title: "Operate",
    render(row) {
      if (row.status === 0) {
        let btns = []
        btns.push(h(NButton, {
          strong: true,
          tertiary: true,
          type: "info", size: "small", onClick: async () => {
            try {
              await feedbackAdminAPI.editStatus(row.id,1)
              message.success("Processed successfully")
              await getList()
            }catch (e){
              message.error(e.errMsg)
            }
          }
        }, {default: () => "Processed"}))
        return h(NSpace, btns)
      }
    }
  },
])

const paginationConfig = ref({
  page: searchForm.page,
  pageSize: searchForm.page_size,
  itemCount: total.value,
  onChange: async (page) => {
    searchForm.page = page
    await getList()
  },
})

const getList = async () => {
  try {
    const {data} = await feedbackAdminAPI.list(searchForm)
    list.value = data.list??[]
    total.value = data.total
    paginationConfig.value.itemCount = total.value
    paginationConfig.value.page = searchForm.page
    paginationConfig.value.pageSize = searchForm.page_size
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleSearch = async () => {
  searchForm.page = 1
  await getList()
}

onMounted(() => {
  getList()
})

</script>


<template>
  <Card @reload="getList()" :add="false">
    <template #search>
      <n-radio-group size="small" @change="handleSearch" v-model:value="searchForm.status">
        <n-radio-button :value="0" label="Not processed"/>
        <n-radio-button :value="1" label="Processed"/>
      </n-radio-group>
    </template>
    <template #content>
      <n-data-table
          :remote="true"
          :scroll-x="1000"
          :columns="columns"
          :data="list"
          :bordered="false"
          :single-line="false"
          :pagination="paginationConfig">
      </n-data-table>
    </template>
  </Card>
</template>

<style scoped>

</style>