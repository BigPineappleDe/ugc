<!--
User: xuqing
Date: 09:52
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import { NThemeEditor } from 'naive-ui'
import Menu from "@/components/admin/Menu.vue"
import Header from "@/components/admin/Header.vue"

const themeOverrides = {
  common: {
    fontFamily: 'var(--font-family-btn), serif',
    primaryColor: '#2EB6B6'
  },
  Select: {
    peers: {
      InternalSelection: {
        textColor: '#2EB6B6'
      }
    }
  },
  DataTable: {
    thFontWeight: "600"
  },
  Card:{
    titleFontWeight: "600",
    titleFontSizeMedium:"28px",
  },
  Form:{
    labelFontSizeTopMedium:"18px",
    labelFontWeight:"600",
  },
}

</script>

<template>
  <n-theme-editor>
    <n-config-provider :theme-overrides="themeOverrides">
      <n-layout has-sider id="admin-body">
        <n-layout-sider
            bordered
            collapse-mode="width"
            :collapsed-width="64"
            :width="240"
            show-trigger>
          <Menu/>
        </n-layout-sider>
        <n-layout>
          <n-layout-header class="admin-header">
            <Header/>
          </n-layout-header>
          <n-layout-content class="admin-content">
            <n-modal-provider>
              <router-view/>
            </n-modal-provider>
          </n-layout-content>
        </n-layout>
      </n-layout>
    </n-config-provider>
  </n-theme-editor>
</template>

<style scoped>

:deep(*) {
  --primary-color: #2EB6B6;
  --primary-color-hover: #26a6a6;
  --primary-color-pressed: #229696;
  font-family: var(--font-family-btn), serif;
}

#admin-body {
  width: 100vw;
  height: 100vh;
  background: #f5f5f5; /* 添加背景色 */
}

.admin-content {
  height: calc(100vh - 60px);
  background: #f2f2f2; /* 改为白色背景 */
  padding: 20px; /* 增大内边距 */
  overflow: auto;
  border-radius: 8px; /* 添加圆角 */
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1); /* 添加阴影 */
}

.admin-header {
  height: 60px; /* 增加高度 */
  padding: 10px 20px; /* 调整内边距 */
  background: #ffffff; /* 添加背景色 */
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05); /* 添加阴影 */
  display: flex;
  align-items: center;
}

</style>