<!--
User: xuqing
Date: 10:37
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {h, ref, reactive, onMounted} from "vue"
import FormCard from "@/components/admin/card/Index.vue";
import {userAPI} from "@/api/modules/user.js"
import {useMessage, NButton, NTag, NSpace} from "naive-ui"
import {auditAPI} from "@/api/modules/audit.js";
import {REPORT_TYPE} from "@/constants/report.js";

const message = useMessage()

const searchForm = reactive({
  page: 1,
  page_size: 10,
  is_admin: 1,
  username: undefined,
})

const list = ref([])
const total = ref(0)


const columns = ref([
  {
    title: "ID",
    key: "user_id",
  },
  {
    title: "Username",
    key: "username",
  },
  {
    title: "Nickname",
    key: "nickname",
  },
  {
    title: "School",
    key: "school",
  },
  {
    title: "Email",
    key: "email",
  },
  {
    title: "Sign-up Time",
    key: "created_at",
  },
  {
    title: "Status",
    key: "status",
    render(row) {
      let tags = []
      if (row.status === 1) tags.push(h(NTag, {type: 'success', size: 'small', round: true}, {default: () => "Normal"}))
      if (row.status === 0) tags.push(h(NTag, {type: 'error', size: 'small', round: true}, {default: () => "Ban"}))
      if (row.observer === 1) tags.push(h(NTag, {
        type: 'warning',
        size: 'small',
        round: true
      }, {default: () => "Observe"}))
      return h(NSpace, tags)
    }
  },
  {
    title: "Violation Count",
    key: "violation_count",
  },
  {
    title: "Operate",
    width: 235,
    fixed: "right",
    render(row) {
      let btns = [h(NButton, {
        strong: true,
        tertiary: true,
        type: "primary", size: "small", onClick: async () => {
          handleShowDetailModel(row)
        }
      }, {default: () => "Details"})]
      // 封禁
      if (row.status === 1) {
        btns.push(h(NButton, {
          strong: true,
          tertiary: true,
          type: "error",
          size: "small",
          onClick: () => editStatus(row.user_id, 'ban')
        }, {default: () => "Ban"}))
      }else{
        btns.push(h(NButton, {
          strong: true,
          tertiary: true,
          type: "success",
          size: "small",
          onClick: () => editStatus(row.user_id, 'normal')
        }, {default: () => "Normal"}))
      }
      // 观察
      if (row.observer === 0){
        btns.push(h(NButton, {
          strong: true,
          tertiary: true,
          type: "warning",
          size: "small",
          onClick: () => editStatus(row.user_id, 'observer')
        }, {default: () => "Observe"}))
      } else{
        btns.push(h(NButton, {
          strong: true,
          tertiary: true,
          type: "warning",
          size: "small",
          onClick: () => editStatus(row.user_id, 'cancel_observer')
        }, {default: () => "Cancel Observer"}))
      }

      return h(NSpace, btns)
    }
  },
])

const editStatus = async (user_id, type) => {
  try {
    let banTime = 0
    if (type === 'ban') {
      banTime = Math.floor(new Date().getTime() / 1000) + (365 * 100 * 24 * 60 * 60);
    }
    await userAPI.editStatus(user_id, type, banTime)
    message.success('Success')
    await getList()
  } catch (e) {
    message.error(e.errMsg)
  }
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
    const {data} = await userAPI.getUserList(searchForm)
    list.value = data.list ?? []
    total.value = data.count
    paginationConfig.value.itemCount = total.value
    paginationConfig.value.page = searchForm.page
    paginationConfig.value.pageSize = searchForm.page_size
  } catch (e) {
    message.error(e.errMsg)
  }
}

const handleSearch = () => {
  searchForm.page = 1
  getList()
}

const userDetail = ref({})
const showDetailModel = ref(false)
const handleShowDetailModel = async (row) => {
  showDetailModel.value = true
  userDetail.value = row
  const {data} = await auditAPI.getBusiness(row.user_id, REPORT_TYPE.USER)
  userDetail.value.business = data

}

onMounted(() => {
  getList()
})

</script>

<template>
  <FormCard :add="false" @reload="getList">
    <template #search>
      <n-input v-model:value="searchForm.username" @input="handleSearch"/>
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
  </FormCard>
  <n-modal
      v-model:show="showDetailModel"
      title="User Profile Details" preset="card"
      :style="{width:'600px',height:'100%'}">
    <template #default>
      <n-form
          label-placement="left">
        <n-form-item label="Username/Nickname" required>{{ userDetail.username }} / {{ userDetail.nickname ?? '-' }}
        </n-form-item>
        <n-form-item label="Email" required>{{ userDetail.email }}</n-form-item>
        <n-form-item label="Status" required>
          <n-tag v-if="userDetail.status === 1" type="success" size="small" round> Normal</n-tag>
          <n-tag v-if="userDetail.status === 0" type="error" size="small" round> Ban</n-tag>
          <n-tag v-if="userDetail.observe === 1" type="warning" size="small" round> Observe</n-tag>
        </n-form-item>
        <n-form-item label="Sign-up Time" required>
          {{ userDetail.created_at }}
        </n-form-item>
        <n-form-item label="Violation">
          <div class="report-body">
            <div class="report-body-item" v-for="i in userDetail.business">
              <div class="report-body-username">{{ i.submitter.username }}<span>({{ i.submit_at }})</span></div>
              <div>{{ i.extra_data.content }}</div>
            </div>
          </div>
        </n-form-item>
      </n-form>
    </template>
  </n-modal>
</template>

<style scoped>
.report-body {
  width: 100%;
}

.report-body-item {
  background: #eee;
  padding: 5px;
  border-radius: 10px;
  margin-bottom: 10px;
}

.report-body-username {
  font-weight: bold;
}

.report-body-username > span {
  font-size: 10px;
  color: #999;
  margin-left: 10px;
}
</style>