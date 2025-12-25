<!--
User: xuqing
Date: 21:38
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import FormCard from "@/components/admin/card/Index.vue";
import {h, ref, reactive, onMounted, watch} from "vue";
import {roleApi} from "@/api/modules/role.js"
import {useUserStoreHook} from "@/stores/modules/user.js"
import {NButton, useMessage} from "naive-ui";
import {userAPI} from "@/api/modules/user.js"

const userStore = useUserStoreHook()

const message = useMessage()

const adminRouters = ref([])


const columns = ref([
  {
    title: "Role ID",
    key: "role_id",
    width: 100
  },
  {
    title: "Role Name",
    key: "role_name",
    width: 100
  },
  {
    title: "Role Desc",
    key: "role_desc",
    width: 320
  },
  {
    title: "Operate",
    width: 100,
    render(row) {
      if (row.role_id === 1) return
      return h(
          NButton,
          {
            type: "info",
            size: "small",
            strong: true,
            tertiary: true,
            onClick: () => {
              handleShowModal(row)
            }
          },
          {default: () => "Edit"}
      )
    }
  },
])

const list = ref([])
const getList = async () => {
  try {
    const {data} = await roleApi.getList()
    list.value = data
  } catch (e) {
    message.error(e.message)
    console.log(e)
  }
}

const editForm = reactive({
  role_name: "",
  role_desc: "",
  auth_menu: [],
  user_ids: [],
})

const showModal = ref(false)

const handleShowModal = (row = undefined) => {
  if (row) {
    editForm.role_id = row.role_id
    editForm.role_name = row.role_name
    editForm.role_desc = row.role_desc
    editForm.auth_menu = row.auth_menu.split(",")
    editForm.user_ids = []
    userList.value = []
    if (row.users) {
      row.users.forEach(item => {
        editForm.user_ids.push(item.user_id)
        userList.value.push(item)
      })
    }
  } else {
    delete editForm.role_id
    editForm.role_name = ""
    editForm.role_desc = ""
    editForm.auth_menu = []
    editForm.user_ids = []
  }
  showModal.value = true
}

const handleSubmit = async () => {
  try {
    const form = {
      role_name: editForm.role_name,
      role_desc: editForm.role_desc,
      auth_menu: editForm.auth_menu.join(","),
      user_ids: editForm.user_ids,
    }
    if (editForm.role_id) {
      form.role_id = editForm.role_id
      await roleApi.edit(form)
    } else {
      await roleApi.add(form)
    }
    message.success("Success")
    await getList()
    showModal.value = false
  } catch (e) {
    message.error(e.message)
  }
}

const searchLoadingRef = ref(false)
const page = ref(1)
const userList = ref([])

const handleUserSearch = async (query) => {
  if (!query.length) {
    userList.value = [];
    return;
  }
  searchLoadingRef.value = true;
  try {
    const {data} = await userAPI.getUserList({
      username: query,
      page: page.value,
      page_size: 999,
    })
    let list = []
    if (data.list){
      data.list.forEach(item => {
        if (item.role_id > 0 && item.role_id !== editForm.role_id) {
          item.disabled = true
        }
        list.push(item)
      })
    }
    userList.value = list
  } catch (e) {
    message.error(e.errMsg)
  } finally {
    searchLoadingRef.value = false
  }
}

onMounted(async () => {
  await getList()

  const data = import.meta.glob('@/router/admin/model/*.js', {eager: true})
  for (const path in data) {
    // 取path的最后一个
    const key = path.split('/').pop().replace('.js', '')
    const item = {
      key: key,
      label: data[path].default.meta.title,
      id: data[path].default.meta.id
    }
    adminRouters.value.push(item)
  }
  // 根据id排序
  adminRouters.value.sort((a, b) => {
    return a.id - b.id
  })
})

watch(() => showModal.value, (val) => {
  if (!val) getList()
})

</script>

<template>
  <FormCard @add="handleShowModal()" @reload="getList">
    <template #search>

    </template>
    <template #content>
      <n-data-table
          :columns="columns"
          :data="list"
          :pagination="false"
          :bordered="false"
      />
    </template>
  </FormCard>
  <n-modal v-model:show="showModal" title="Edit Role" preset="card" :style="{width:'600px'}">
    <template #default>
      <n-form
          label-placement="top"
          :model="editForm"
          :rules="{
        role_name: [
          {required: true, message: 'Role Name is required'}
        ],
        role_desc: [
          {required: true, message: 'Role Desc is required'}
        ],
        auth_menu: [
          {required: true, message: 'Auth Menu is required'}
        ]
      }"
      >
        <n-form-item label="Role Name" path="role_name">
          <n-input v-model:value="editForm.role_name" placeholder="Role Name"/>
        </n-form-item>
        <n-form-item label="Role Desc" path="role_desc">
          <n-input v-model:value="editForm.role_desc" placeholder="Role Desc"/>
        </n-form-item>
        <n-form-item label="Auth Menu" path="auth_menu">
          <n-checkbox-group v-model:value="editForm.auth_menu">
            <n-checkbox v-for="item in adminRouters" :key="item.key" :value="item.key">
              {{ item.label }}
            </n-checkbox>
          </n-checkbox-group>
        </n-form-item>
        <n-form-item label="Bind Users">
          <n-select
              label-field="username"
              value-field="user_id"
              v-model:value="editForm.user_ids"
              multiple
              filterable
              placeholder="Search user"
              :options="userList"
              :loading="searchLoadingRef"
              clearable
              remote
              :clear-filter-after-select="false"
              @search="handleUserSearch"
          />
        </n-form-item>
      </n-form>
    </template>
    <template #footer>
      <n-button type="info" @click="handleSubmit">Submit</n-button>
    </template>
  </n-modal>
</template>

<style scoped>

</style>