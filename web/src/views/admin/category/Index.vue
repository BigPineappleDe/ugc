<!--
User: xuqing
Date: 15:11
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {onMounted, ref, h} from "vue"
import {useMessage, NButton, NSpace} from "naive-ui"
import Card from "@/components/admin/card/Index.vue"
import {categoryAdminAPI} from "@/api/modules/category.js"
import ConfirmModal from "@/components/admin/card/ConfirmModal.vue";

const showModal = ref(false)

const message = useMessage()

const data = ref([])

const columns = ref([
  {
    title: "ID",
    key: "category_id"
  },
  {
    title: "Name",
    key: "category_name"
  },
  {
    title: "Desc",
    key: "category_desc"
  },
  {
    title: "Action",
    key: "actions",
    render(row) {
      return h(NSpace, [
        h(
            NButton,
            {
              strong: true,
              tertiary: true,
              type: "info",
              size: "small",
              onClick: () => addCallback(row)
            },
            {default: () => "Edit"}
        ),
        h(
            NButton,
            {
              strong: true,
              tertiary: true,
              type: "error",
              size: "small",
              onClick: () => delCategory(row)
            },
            {default: () => "Del"}
        )
      ]);
    }
  }
])

const editCategory = ref({
  category_name: undefined,
  category_desc: undefined,
  is_display: 1
})

const rules = {
  category_name: [
    {
      required: true,
    }
  ],
  category_desc: [
    {
      required: true,
    }
  ],
  is_display: [
    {
      required: true,
    }
  ],
};

const init = async () => {
  try {
    const result = await categoryAdminAPI.get()
    data.value = result.data
  } catch (e) {
    message.error(e.errMsg)
  }
}

const addCallback = async (row = undefined) => {
  if (row === undefined) {
    row = {
      category_name: undefined,
      category_desc: undefined,
      is_display: 1
    }
  }
  showModal.value = true
  editCategory.value = row
}

const editModalCallback = async (status = false) => {
  if (status === true) {
    try {
      let result
      if (editCategory.value.category_id) {
        result = await categoryAdminAPI.edit(editCategory.value)
      } else {
        result = await categoryAdminAPI.add(editCategory.value)
      }
      message.success(result.msg)
    } catch (e) {
      message.error(e.errMsg)
      return
    }
  }
  showModal.value = false
  await init()
}

const delCategory = async (row) => {
  try {
    const {code,msg} = await categoryAdminAPI.del(row.category_id)
    if (code === 200){
      message.success(msg)
      await init()
    }else{
      message.error(msg)
    }
  }catch (e){
    message.error(e.errMsg)
  }
}

onMounted(() => {
  init()
})

</script>

<template>
  <Card @reload="init()" @add="addCallback()">
    <template #content>
      <n-data-table
          :columns="columns"
          :data="data"
          :pagination="false"
          :bordered="false"
      />
    </template>
  </Card>

  <ConfirmModal
      title="Editorial Category"
      :status="showModal"
      @close="editModalCallback(false)"
      @confirm="editModalCallback(true)">
    <n-form ref="formRef" :model="editCategory" :rules="rules">
      <n-form-item path="category_name" label="Name">
        <n-input v-model:value="editCategory.category_name"/>
      </n-form-item>
      <n-form-item path="category_desc" label="Desc">
        <n-input v-model:value="editCategory.category_desc"/>
      </n-form-item>
      <n-form-item path="is_display" label="Hide">
        <n-switch
            :checked-value="0"
            :unchecked-value="1"
            v-model:value="editCategory.is_display"
        />
      </n-form-item>
    </n-form>
  </ConfirmModal>
</template>

<style scoped>

</style>