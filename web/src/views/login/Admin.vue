<!--
User: xuqing
Date: 01:17
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref} from 'vue'
import {useRouter} from 'vue-router'
import {NForm, NFormItem, NInput, NButton, NCheckbox, NCard, NSpace, NIcon, useMessage} from 'naive-ui'
import {UserOutlined, LockOutlined} from '@vicons/antd'
import {userAdminAPI} from "@/api/modules/user.js"
import {md5} from "js-md5"
import {adminLoginService} from "./login.js"

const message = useMessage()

// Form data
const loginForm = ref({
  account: '',
  password: ''
})

// Form validation rules
const rules = {
  account: [
    {required: true, message: 'Please enter username/account/email', trigger: 'blur'}
  ],
  password: [
    {required: true, message: 'Please enter password', trigger: 'blur'},
    {min: 6, message: 'Password must be at least 6 characters', trigger: 'blur'}
  ]
}

// State management
const loading = ref(false)
const router = useRouter()

// Login method
const handleLogin = async () => {
  loading.value = true
  try {
    const form = JSON.parse(JSON.stringify(loginForm.value))
    form.password = md5(form.password).toString()
    const {data} = await userAdminAPI.login(form)
    await adminLoginService(data)
  } catch (e) {
    message.error("Login failed")
  }finally {
    loading.value = false
  }
}

// Reset form
const resetForm = () => {
  loginForm.value = {
    account: '',
    password: ''
  }
}
</script>

<template>
  <div class="login-container">
    <n-card class="login-card">
      <div class="login-header">
        <h2>Admin Login</h2>
        <p>Welcome to Admin Management System</p>
      </div>

      <n-form
          :model="loginForm"
          :rules="rules"
          ref="loginFormRef"
          class="form-content"
      >
        <n-form-item path="account" label="Account">
          <n-input
              v-model:value="loginForm.account"
              placeholder="Please enter Account/Username/Email"
              size="large"
              clearable
          >
            <template #prefix>
              <n-icon>
                <UserOutlined/>
              </n-icon>
            </template>
          </n-input>
        </n-form-item>

        <n-form-item path="password" label="Password">
          <n-input
              v-model:value="loginForm.password"
              type="password"
              placeholder="Please enter password"
              size="large"
              show-password-on="click"
          >
            <template #prefix>
              <n-icon>
                <LockOutlined/>
              </n-icon>
            </template>
          </n-input>
        </n-form-item>
        <n-form-item>
          <n-button
              type="primary"
              size="large"
              :loading="loading"
              @click="handleLogin"
              block
              class="login-button"
          >
            {{ loading ? 'Logging in...' : 'Login' }}
          </n-button>
        </n-form-item>
      </n-form>

      <div class="login-footer">
        <p>© 2023 Admin System. All rights reserved.</p>
      </div>
    </n-card>
  </div>
</template>

<style scoped>
.login-container {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  background-size: cover;
}

.login-card {
  width: 100%;
  max-width: 400px;
  border-radius: 10px;
  box-shadow: 0 15px 35px rgba(0, 0, 0, 0.1);
}

.login-header {
  text-align: center;
  margin-bottom: 30px;
}

.login-header h2 {
  color: #333;
  margin-bottom: 10px;
  font-size: 24px;
}

.login-header p {
  color: #666;
  font-size: 14px;
}

.form-content {
  margin-bottom: 20px;
}

.login-button {
  margin-top: 10px;
}

.login-footer {
  text-align: center;
  color: #999;
  font-size: 12px;
}
</style>
