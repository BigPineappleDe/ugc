<!--
User: xuqing
Date: 11:40
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>

import {ref, reactive, onMounted, h} from "vue"

import {auditAPI} from "@/api/modules/audit.js"
import FormCard from "@/components/admin/card/Index.vue";
import {NFlex, NPopover, NSpace, NButton, NInput, useMessage, useModal} from "naive-ui";
import UserIcon from "@/components/user/Icon.vue";
import UserCard from "@/components/user/Card.vue";
import {formatTimestampWithTime} from "@/utils/base.js";

const message = useMessage()
const modal = useModal()

const searchForm = reactive({
  page: 1,
  page_size: 50,
  order_by: {
    submit_at: 0
  },
  status: 0
})

const list = ref([])
const total = ref(0)

const columns = ref([
  {
    title: "Audit Id",
    key: "audit_id",
    width: 80
  },
  {
    title: "Comment",
    key: "comment",
    render(row) {
      return row.business_type === 'questions' ? row.extra_data.title : row.extra_data.content;
    }
  },
  {
    title: "Business Type",
    key: "business_type",
    width: 120,
    render(row) {
      return row.business_type === 'questions' ? 'article' : row.business_type;
    }
  },
  {
    title: "Submitter",
    key: "submitter",
    width: 180,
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
                    url: row.submitter.avatar_url,
                    size: 30
                  }
              ),
              h(
                  "div",
                  {},
                  {default: () => row.submitter.username}
              ),
            ]]),
            default: () => h(UserCard, {userId: row.submitter.user_id})
          },
      )
    },
  },
  {
    title: "Submit At",
    key: "submit_at",
    sorter: true,  // 启用排序
    defaultSortOrder: "ascend",
    render(row) {
      return formatTimestampWithTime(row.submit_at)
    },
    width: 150
  },
  {
    title: "Operate",
    fixed: "right",
    width: 220,
    render(row) {
      return renderButton(row)
    }
  }
])

function renderButton(row) {
  let btnNodes = []

  const show = h(NButton, {type: "info", quaternary: true, size: "small", onClick: () => handleShow(row)}, "Show")
  const handle = h(NButton, {
    type: "primary",
    quaternary: true,
    size: "small",
    onClick: () => handleAudit(row, 1)
  }, "Handle")
  const pass = h(NButton, {
    type: "primary",
    quaternary: true,
    size: "small",
    onClick: () => handleAudit(row, 1)
  }, "Pass")
  const overruled = h(NButton, {
    type: "error",
    quaternary: true,
    size: "small",
    onClick: () => handleAudit(row, 2)
  }, "Overruled")

  if (row.status!==0){
    btnNodes = [show]
  }else{
    if (row.business_type === 'questions') btnNodes = [show, pass, overruled]
    if (row.business_type === 'feedback') btnNodes = [show, handle]
    if (row.business_type === 'user') btnNodes = [pass, overruled]
    if (row.business_type === 'topic') btnNodes = [pass, overruled]
  }

  return h(NSpace, btnNodes)
}

const handleShow = async (row) => {
  switch (row.business_type) {
    case 'questions':
      window.open(`/detail/${row.business_id}`)
      break;
    default:
      modal.create({
        title: `[${row.business_type}] submitted by ${row.submitter.username} on ${formatTimestampWithTime(row.submit_at)}`,
        preset: 'dialog',
        style: {
          width: '70%'
        },
        content: () => h('div', null, {default: () => row.extra_data.content})
      })
      console.log(row)
      break
  }
}

const handleAudit = async (row, status) => {
  const form = reactive({
    audit_id: row.audit_id,
    action: status,
    comment: undefined,
  })
  // 创建响应式数据来存储输入值
  const inputValue = ref('')
  if (status === 1) {
    inputValue.value = "pass"
  }

  const m = modal.create({
    title: `${status === 1 ? 'Pass' : 'Overruled'}`,
    preset: 'dialog',
    style: {
      width: '50%'
    },
    content: () => {
      return h(NFlex, {vertical: true}, [
        h(NInput, {
          type: "textarea", value: inputValue, onUpdateValue: (val) => {
            inputValue.value = val  // 更新值
          }
        }),
        h(NButton, {
          type: 'primary',
          onClick: async () => {
            // 获取输入框的值
            if (!inputValue.value || inputValue.value===''){
              message.error("Please enter a comment")
              return
            }
            form.comment = inputValue.value
            try {
              await auditAPI.submit(form)
              message.success("Success")
              await getList()
              m.destroy()
            }catch (e){
              message.error(e.errMsg)
            }
          }
        }, () => "Submit")
      ])
    },
  })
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

const getList = async () => {
  try {
    const {data} = await auditAPI.getList(searchForm)
    list.value = data.list
    total.value = data.count
    paginationConfig.value.itemCount = total.value
    paginationConfig.value.page = searchForm.page
    paginationConfig.value.pageSize = searchForm.page_size
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleSorterChange = async (sorter) => {
  if (!sorter.order) return
  if (sorter.order === 'descend') {
    searchForm.order_by.submit_at = 1
  } else {
    searchForm.order_by.submit_at = 0
  }
  await getList()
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
  <FormCard :add="false" @reload="getList">
    <template #search>
      <n-radio-group @change="handleSearch" size="small" v-model:value="searchForm.status">
        <n-radio-button :value="0">Untreated</n-radio-button>
        <n-radio-button :value="1">Pass</n-radio-button>
        <n-radio-button :value="2">Overruled</n-radio-button>
      </n-radio-group>
    </template>
    <template #content>
      <n-data-table
          size="small"
          v-if="total>0"
          @update:sorter="handleSorterChange"
          :scroll-x="1000"
          :columns="columns"
          :data="list"
          :bordered="false"
          :single-line="false"
          :remote="true"
          :pagination="paginationConfig"
      />
      <n-empty v-else description="Nothing..."/>
    </template>
  </FormCard>
</template>

<style scoped>

</style>