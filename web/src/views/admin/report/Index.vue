<!--
User: xuqing
Date: 23:04
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {h, onMounted, reactive, ref} from "vue"
import {auditAPI} from "@/api/modules/audit.js"
import {NButton, NTag, NSpace, useMessage, NFormItem, NModal, NInput, NForm, NCard} from "naive-ui"
import Card from "@/components/admin/card/Index.vue";

const message = useMessage()

const searchForm = reactive({
  status: 0,
  page: 1,
  page_size: 10,
  order_by: {
    submit_at: 1,
  },
  business_type: "report_user",
})

const list = ref([])
const total = ref(0)
const columns = ref([
  {
    title: "ID",
    key: "audit_id",
  },
  {
    title: "Content",
    key: "extra_data.content",
  },
  {
    title: "Submitter",
    key: "submitter.username",
  },
  {
    title: "Respondent",
    key: "respondent.username",
  },
  {
    title: "Status",
    key: "status",
    render(row) {
      let type, label
      if (row.status === 1) {
        type = "warning"
        label = "Warn"
      } else if (row.status === 2) {
        type = "error"
        label = "Ban"
      } else {
        type = "info"
        label = "Observe"
      }
      return h(
          NTag,
          {
            quaternary: true, type: type, size: "small",
          },
          {default: () => label}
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
          type: "warning", size: "small", onClick: async () => {
            editForm.value = row
            editForm.value.oper_type = "warn"
            showEditUserStatusModal.value = true
          }
        }, {default: () => "Warn"}))
        btns.push(h(NButton, {
          strong: true,
          tertiary: true,
          type: "error", size: "small", onClick: async () => {
            editForm.value = row
            editForm.value.oper_type = "ban"
            showEditUserStatusModal.value = true
          }
        }, {default: () => "Ban"}))
        btns.push(h(NButton, {
          strong: true,
          tertiary: true,
          type: "info", size: "small", onClick: async () => {
            editForm.value = row
            editForm.value.oper_type = "observe"
            showEditUserStatusModal.value = true
          }
        }, {default: () => "Observe"}))
        return h(NSpace, btns)
      }
    }
  },
])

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
    const {data} = await auditAPI.getList(searchForm)
    list.value = data.list ?? []
    total.value = data.count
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

const editForm = ref({})

const showEditUserStatusModal = ref(false)

const handleClose = async () => {
  showEditUserStatusModal.value = false
  await getList()
}

const handleSubmit = async () => {
  // 警告 = 1；封禁 = 2；观察 = 3
  let action = 1
  if (editForm.value.oper_type === "ban") {
    action = 2
  }
  if (editForm.value.oper_type === "observe") {
    action = 3
  }
  const submitForm = {
    audit_id: editForm.value.audit_id,
    action: action,
    comment: editForm.value.desc
  }
  try {
    await auditAPI.submit(submitForm)
  } catch (e) {
    message.error(e.errMsg)
  } finally {
    await handleClose()
  }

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
  <n-modal
      :title="editForm.oper_type"
      v-model:show="showEditUserStatusModal"
      @afterLeave="handleClose"
      preset="card" style="width: 500px">
    <template #default>
      <n-input type="textarea" v-model:value="editForm.desc"/>
    </template>
    <template #action>
      <n-space>
        <n-button type="info" @click="handleSubmit">Confirm</n-button>
      </n-space>
    </template>
  </n-modal>
</template>

<style scoped>

</style>