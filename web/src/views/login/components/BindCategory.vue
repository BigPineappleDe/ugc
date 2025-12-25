<!--
User: xuqing
Date: 21:29
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, onMounted, nextTick} from 'vue'
import Button from "@/components/button/Button.vue";
import {categoryAPI} from "@/api/modules/category.js"
import {useUserStoreHook} from "@/stores/modules/user.js"
import {userAPI} from "@/api/modules/user.js"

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
  <div class="login-main">
    <n-spin :show="loading">
      <div class="content-wrapper">
        <div class="login-title">Dive into your interests <br> We'll recommend top publications based <br> on the topics
          you select.
        </div>
        <div class="login-form">
          <div class="login-form-body">
            <div @click="handleCheckbox(item)"
                 :class="'tags'+(userCategories.includes(item.category_id)?' tag-active':'')"
                 v-for="item in categoryList">{{ item.category_name }}
            </div>
          </div>
          <div class="login-form-footer">
            <Button
                @click="handleSubmit"
                class="login-form-footer-btn"
                background="#1AA3A3" color="#fff"
                font-size="20px" height="80px">
              Confirm
            </Button>
          </div>
        </div>
      </div>
    </n-spin>
  </div>
</template>

<style scoped>
.login-main {
  display: flex;
  width: 100%;
  height: 100vh;
  justify-content: center;
  align-items: center;
}

.content-wrapper {
  display: flex;
  flex-direction: column;
  align-items: center;
}

/* 确保标题和表单可以自适应内容 */
.login-title,
.login-form {
  flex-shrink: 0;
}

.login-title {
  font-family: var(--font-family-btn), serif;
  font-weight: 600;
  font-size: 40px;
  color: #FFFFFF;
  line-height: 50px;
  text-align: center;
  font-style: normal;
  margin-bottom: 40px;
}

.login-form-body {
  width: 100%;
  height: 380px;
  display: flex;
  gap: 20px;
}

.tags {
  border: 1px solid #DDDDDD;
  border-radius: 8px;
  padding-left: 24px;
  padding-right: 24px;
  height: 40px;
  line-height: 40px;
  font-weight: 600;
  font-size: 16px;
  color: #272848;
  text-align: center;
  font-style: normal;
  cursor: pointer;
}

.tags:not(.tag-active):hover {
  background: #E7EAEC;
  color: #272848;
}

.tag-active {
  background: #000;
  color: #fff;
}

.login-form {
  position: relative;
  overflow: hidden;
  width: 490px;
  padding: 50px 45px 40px 45px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  border-radius: 32px;
  background: #fff;
}

.login-form::after {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  z-index: 1;
  pointer-events: none;
  border-radius: 32px;
}

.login-form-footer {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: rgba(255, 255, 255, 0.83);
  line-height: 22px;
  text-align: left;
  font-style: normal;
  text-transform: none;
  width: 100%;
}

@media (max-width: 1000px) {
  .login-title {
    font-size: 30px;
    line-height: 63px;
  }

  .login-form {
    margin: 0 10px;
    padding: 25px 15px 30px 15px;
    border-radius: 16px;
  }

  .login-form::after {
    border-radius: 16px;
  }


  .login-form-footer {
    font-size: 12px;
    margin-top: 19px;
  }

  .login-form-footer-btn {
    height: 60px !important;
    line-height: 60px !important;
    font-size: 16px !important;
  }

}
</style>