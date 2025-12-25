<!--
User: xuqing
Date: 02:06
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import FormCard from "./components/FormCard.vue"
import {nextTick, onMounted, ref} from "vue";
import {categoryAPI} from "@/api/modules/category.js";
import {userAPI} from "@/api/modules/user.js";
import {useUserStoreHook} from "@/stores/modules/user.js";
import Button from "@/components/button/Button.vue";

const userStore = useUserStoreHook()
const categoryList = ref([])

const userCategories = ref([])

const getCategoryList = async () => {
  try {
    const {data} = await categoryAPI.get({is_client: 1})
    categoryList.value = data
  } catch (e) {
    console.log(e)
  }
}
const loading = ref(false)

const handleCheckbox = (item) => {
  const findIndex = userCategories.value.findIndex(item1 => item1 === item.category_id)
  if (findIndex === -1) {
    userCategories.value.push(item.category_id)
  } else {
    userCategories.value.splice(findIndex, 1)
  }
}

const handleSubmit = async () => {
  if (userCategories.value.length <= 0) return
  try {
    loading.value = true
    await userAPI.bindCategories({
      category_ids: userCategories.value
    })
    const u = userStore.user
    u.categories = userCategories.value.join(",")
    userStore.setUser(u)
    await nextTick()
    window.location.href = '/'
  } catch (e) {
    console.log(e)
  }
}

onMounted(() => {
  getCategoryList()
  if (!userStore.user.categories || userStore.user.categories === "") return
  userCategories.value = userStore.user.categories.split(",")
})
</script>

<template>
  <FormCard>
    <template #tips>Dive into your interests, We'll recommend top publications based on the topics you select.
    </template>
    <template #body>
        <n-flex class="flex" :size="32">
          <div @click="handleCheckbox(item)"
               :class="'tags'+(userCategories.includes(item.category_id)?' tag-active':'')"
               v-for="item in categoryList">{{ item.category_name }}
          </div>
        </n-flex>
      <div class="btn"  @click="handleSubmit">Explore now</div>
    </template>
  </FormCard>
</template>

<style scoped>

.btn {
  font-family: var(--font-family-btn), serif;
  font-size: 20px;
  color: #404040;
  background: #fff;
  text-align: center;
  font-style: normal;
  text-transform: none;
  padding: 0 24px;
  border-radius: 68px;
  height: 68px;
  line-height: 68px;
  font-weight: bold;
  cursor: pointer;
  width: 280px;
  margin: 0 auto;
  margin-top: 50px;
}

.tags{
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: #FFFFFF;
  text-align: left;
  font-style: normal;
  text-transform: none;
  line-height: 38px;
  border-radius: 16px;
  border: 1px solid rgba(255,255,255,0.6);
  padding: 0 16px;
  cursor: pointer;
}

.tag-active{
  background: #fff;
  color: #000;
}

@media (max-width: 1000px) {
  .btn {
    font-size: 16px;
    height: 50px;
    line-height: 50px;
    width: 100px;
  }

  .flex{
    gap: 10px!important;
  }

  .tags{
    font-size: 12px;
    line-height: 28px;
    border-radius: 8px;
    border: 1px solid rgba(255,255,255,0.6);
    padding: 0 8px;
  }
}



</style>