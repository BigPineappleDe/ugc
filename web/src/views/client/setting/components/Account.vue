<!--
User: xuqing
Date: 14:09
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {reactive, onMounted, ref, defineExpose} from "vue"
import {useMessage} from "naive-ui"
import {fileAPI} from "@/api/modules/file.js";
import {CloudUpload} from "@vicons/ionicons5";
import {userAPI} from "@/api/modules/user.js";
import {useUserStoreHook} from "@/stores/modules/user.js"
import {categoryAPI} from "@/api/modules/category.js";
import DefaultUserPNG from "@/assets/images/default-user.png"
import DefaultUserBGPNG from "@/assets/images/default-user-bg2.png"

const message = useMessage()

const userStore = useUserStoreHook()

const editUserInfo = reactive({})


const categoryList = ref([])

const getCategoryList = async () => {
  try {
    const {data} = await categoryAPI.get({is_client: 1})
    categoryList.value = data
  } catch (e) {
    console.log(e.errMsg)
  }
}


const handleBeforeUploadUserAvatar = async ({file}) => {
  // 判断是否是图片
  if (!file.file?.type.startsWith('image/')) {
    message.error('Please upload an image file.')
    return false
  }
  // 限制文件大小在1M内
  if (file.file?.size > 1024 * 1024) {
    message.error('File size exceeds 1MB.')
    return false
  }
  return true;
}

const bgUploadRef = ref(null)
const iconUploadRef = ref(null)
const handleUploadUserAvatar = async (result) => {
  const {file} = result
  const item = await fileAPI.upload(file.file);
  editUserInfo.avatar_url = item.file_hash
  if (iconUploadRef.value) iconUploadRef.value.clear()
}
const handleUploadUserBackground = async (result) => {
  const {file} = result
  const item = await fileAPI.upload(file.file);
  editUserInfo.bg_url = item.file_hash
  if (bgUploadRef.value) bgUploadRef.value.clear()
}

const getUserInfo = async () => {
  try {
    const {data} = await userAPI.getUserInfo(parseInt(userStore.user.user_id))

    editUserInfo.username = data.user.nickname
    editUserInfo.biography = data.user.biography
    editUserInfo.avatar_url = data.user.avatar_url
    editUserInfo.bg_url = data.user.bg_url
    editUserInfo.categories = (data.user.categories && data.user.categories !== '') ? data.user.categories.split(",").map(Number) : []
  } catch (e) {
    console.log(e)
    message.error(e.errMsg)
  }
}

const handleSubmit = async () => {
  try {
    const {code} = await userAPI.editUserInfo(editUserInfo)
    if (code === 200) {
      for (let key in editUserInfo) {
        userStore.user[key] = editUserInfo[key]
      }
      userStore.setUser(userStore.user)
      message.success('Update successful')
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const getImage = (url, url2) => {
  if (url) return fileAPI.getURL(undefined, url)
  return url2
}

onMounted(() => {
  getCategoryList()
  getUserInfo()
})

defineExpose({
  handleSubmit
})

</script>

<template>
  <div class="edit-user-modal">
    <n-form-item>
      <n-upload
          :max="1"
          ref="iconUploadRef"
          :disabled="false"
          :showFileList="false"
          @before-upload="handleBeforeUploadUserAvatar"
          :custom-request="handleUploadUserAvatar"
      >
        <div class="edit-user-icon"
             :style="{backgroundImage: `url(${getImage(editUserInfo?.avatar_url,DefaultUserPNG)})`}">
          <n-icon size="24px" class="upload-node">
            <CloudUpload/>
          </n-icon>
        </div>
      </n-upload>
    </n-form-item>
    <n-form-item label="Cover image">
      <n-upload
          class="edit-user-bg-upload"
          :max="1"
          ref="bgUploadRef"
          :disabled="false"
          :showFileList="false"
          @before-upload="handleBeforeUploadUserAvatar"
          :custom-request="handleUploadUserBackground"
      >
        <div class="edit-user-bg"
             :style="{backgroundImage: `url(${getImage(editUserInfo?.bg_url,DefaultUserBGPNG)})`}">
          <div class="edit-user-bg-container">
            <div class="upload-bg-select">Select Image</div>
            <div class="upload-bg-tips">3:1 aspect ratio ∙ At least 1200px wide</div>
          </div>
        </div>
      </n-upload>
    </n-form-item>
    <n-form-item label="Nickname" required>
      <n-input v-model:value="editUserInfo.username"/>
    </n-form-item>
    <n-form-item label="Categories">
      <n-select
          label-field="category_name"
          value-field="category_id"
          multiple
          v-model:value="editUserInfo.categories"
          placeholder="Please choose a topic"
          :options="categoryList"/>
    </n-form-item>
    <n-form-item label="Bio">
      <n-input type="textarea" v-model:value="editUserInfo.biography"/>
    </n-form-item>
  </div>
</template>

<style scoped>

.edit-user-modal {
  width: 100%;
  height: auto;
}

.edit-user-icon {
  width: 160px;
  height: 160px;
  color: #999;
  border: 1px solid #eee;
  cursor: pointer;
  text-align: center;
  background-size: cover;
  background-repeat: no-repeat;
  background-position: center;
  border-radius: 50%;

  /* 添加以下居中对齐的样式 */
  display: flex;
  align-items: center;
  justify-content: center;
}

.edit-user-bg {
  width: 100%; /* 改为100% */
  max-width: 100%; /* 防止溢出 */
  height: 168px;
  background-size: cover;
  background-position: center;
  background-repeat: no-repeat;
  display: flex;
  align-items: center;
  justify-content: center;
}

.upload-node {
  opacity: 0;
}

.edit-user-icon:hover > .upload-node {
  opacity: 1;
}

.edit-user-modal:deep(.n-form-item-label__text) {
  font-size: 18px !important;
}

/* 确保表单元素占满宽度 */
.edit-user-modal:deep(.n-form-item) {
  width: 100%;
}

.edit-user-bg-upload:deep(.n-upload-trigger) {
  width: 100%;
}

.edit-user-bg-container {
  width: auto;
  height: 168px;
  margin: 0 auto;
  text-align: center;
}

.upload-bg-select {
  width: 200px;
  height: 46px;
  border-radius: 100px 100px 100px 100px;
  border: 1px solid #22303B;
  line-height: 46px;
  font-family: var(--font-family-btn), serif;
  font-weight: 500;
  font-size: 18px;
  color: #1E1E1E;
  font-style: normal;
  text-transform: none;
  margin: 54px auto 0;

}

.upload-bg-tips {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 16px;
  color: #757575;
  line-height: 24px;
  font-style: normal;
  text-transform: none;
  margin-top: 10px;
}

@media (max-width: 1000px) {
  .edit-user-icon {
    width: 120px;
    height: 120px;
  }

  .edit-user-bg {
    height: 120px; /* 移动端适当减小高度 */
  }

  .upload-bg-select {
    width: 150px;
    height: 36px;
    line-height: 36px;
    font-size: 16px;
    margin: 40px auto 0;
  }

  .upload-bg-tips {
    font-size: 12px;
  }

}
</style>