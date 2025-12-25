<!--
User: xuqing
Date: 20:48
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {h, onMounted, reactive, ref} from "vue"
import {operLoggerAPI} from "@/api/modules/operLogger.js"
import {NButton, NTag, NSpace, useMessage} from "naive-ui"
import Card from "@/components/admin/card/Index.vue";

const message = useMessage()

const searchForm = reactive({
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
    title: "Operator",
    key: "operator.username",
  },
  {
    title: "Business",
    key: "business",
  },
  {
    title: "Description",
    key: "description",
  },
  {
    title: "Action Time",
    key: "action_time",
  }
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
    const {data} = await operLoggerAPI.list(searchForm.page, searchForm.page_size)
    list.value = data?.list ?? []
    total.value = data?.total ?? 0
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