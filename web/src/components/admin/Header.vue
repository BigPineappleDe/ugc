<!--
User: xuqing
Date: 17:51
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import { ref } from 'vue'
import {
  NLayoutHeader,
  NAvatar,
  NDropdown,
  NIcon,
  NModal,
  NCard,
  NForm,
  NFormItem,
  NInput,
  NButton,
  useMessage
} from 'naive-ui'
import {
  PersonCircleOutline,
  LogOutOutline
} from '@vicons/ionicons5'

import {useUserStoreHook} from "@/stores/modules/user.js"

import {userAdminAPI} from "@/api/modules/user.js"

import {md5} from "js-md5"

const userStore = useUserStoreHook()

// 用户信息
const userInfo = ref({
  username: 'Admin',
  avatar: '' // 可以设置头像URL
})

const message = useMessage()

// 密码修改弹窗相关
const showPasswordModal = ref(false)
const passwordFormRef = ref(null)
const passwordLoading = ref(false)

// 密码表单数据
const passwordForm = ref({
  newPassword: '',
  confirmPassword: ''
})

// 密码表单验证规则
const passwordRules = {
  newPassword: [
    { required: true, message: 'Please enter new password', trigger: 'blur' },
    { min: 6, message: 'Password length must be at least 6 characters', trigger: 'blur' }
  ],
  confirmPassword: [
    { required: true, message: 'Please confirm new password', trigger: 'blur' },
    {
      validator: (rule, value) => {
        if (value !== passwordForm.value.newPassword) {
          return new Error('The passwords entered twice are inconsistent')
        }
        return true
      },
      trigger: 'blur'
    }
  ]
}

// 下拉菜单选项
const dropdownOptions = [
  {
    label: 'Change password',
    key: 'changePassword'
  },
  {
    label: 'logout',
    key: 'logout'
  }
]

// 处理下拉菜单选择
const handleSelect = (key) => {
  switch (key) {
    case 'changePassword':
      showPasswordModal.value = true
      break
    case 'logout':
      // 执行退出登录逻辑
      userStore.logout()
      break
  }
}

// 关闭密码修改弹窗
const closePasswordModal = () => {
  showPasswordModal.value = false
  // 重置表单
  passwordForm.value = {
    newPassword: '',
    confirmPassword: ''
  }
  passwordFormRef.value?.restoreValidation()
}

// 提交密码修改
const submitPasswordChange = (e) => {
  e.preventDefault()
  passwordFormRef.value?.validate(async (errors) => {
    if (!errors) {
      passwordLoading.value = true
      // 模拟密码修改请求
      try {
        const {code} = await userAdminAPI.changePassword(md5(passwordForm.value.newPassword).toString())
        if (code===200) {
          message.success('success')
          closePasswordModal()
        }
      }catch (e){
        message.error('Failed to change password')
      }finally {
        passwordLoading.value = false
      }
    }
  })
}
</script>

<template>
  <n-layout-header class="admin-header" bordered>
    <div class="header-left">
    </div>
    <div class="header-right">
      <n-dropdown
        trigger="hover"
        :options="dropdownOptions"
        @select="handleSelect"
      >
        <div class="user-info">
          <n-avatar
            v-if="userInfo.avatar"
            :src="userInfo.avatar"
            round
            size="small"
          />
          <n-avatar v-else round size="small">
            <n-icon>
              <PersonCircleOutline />
            </n-icon>
          </n-avatar>
          <span class="username">{{ userInfo.username }}</span>
        </div>
      </n-dropdown>
    </div>
  </n-layout-header>

  <!-- 修改密码弹窗 -->
  <n-modal v-model:show="showPasswordModal" preset="card" style="width: 500px">
    <n-card
      title="Change Password"
      :bordered="false"
      size="huge"
      role="dialog"
      aria-modal="true"
    >
      <n-form
        ref="passwordFormRef"
        :model="passwordForm"
        :rules="passwordRules"
        label-placement="left"
        label-width="100"
      >
        <n-form-item label="New Password" path="newPassword">
          <n-input
            v-model:value="passwordForm.newPassword"
            type="password"
            placeholder="Please enter new password"
            show-password-on="click"
          />
        </n-form-item>
        <n-form-item label="Confirm Password" path="confirmPassword">
          <n-input
            v-model:value="passwordForm.confirmPassword"
            type="password"
            placeholder="Please enter new password again"
            show-password-on="click"
          />
        </n-form-item>
      </n-form>

      <template #footer>
        <n-space justify="end">
          <n-button @click="closePasswordModal">Cancel</n-button>
          <n-button
            type="primary"
            :loading="passwordLoading"
            @click="submitPasswordChange"
          >
            Confirm
          </n-button>
        </n-space>
      </template>
    </n-card>
  </n-modal>
</template>

<style scoped>
.admin-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  height: 64px;
  padding: 0 20px;
  background-color: #fff;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.collapse-btn {
  font-size: 16px;
}

.header-title {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: #333;
}

.header-right {
  display: flex;
  align-items: center;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.user-info:hover {
  background-color: #f5f5f5;
}

.username {
  font-size: 14px;
  color: #333;
}
</style>
