<!--
User: xuqing
Date: 17:48
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, onMounted} from "vue"
import Button from "@/components/button/Button.vue"

const eventTag = ref("account")

const loadSettingComponent = async (tabName) => {
  switch (tabName) {
    case 'account':
      return await import('./components/Account.vue')
    case 'theme':
      return await import('./components/Theme.vue')
    default:
      return null
  }
}

const comp = ref(null)
const compRef = ref(null)

const handleChangeTags = async () => {
  const component = await loadSettingComponent(eventTag.value)
  if (component===null) return
  comp.value = component.default

}

onMounted(() => {
  handleChangeTags()
})

</script>

<template>
  <div class="container">
    <div class="title">Settings</div>
    <n-tabs
        class="tags" type="line"
        v-model:value="eventTag"
        @update:value="handleChangeTags"
        animated>
      <n-tab-pane name="account" tab="Account"/>
      <n-tab-pane name="theme" tab="Theme settings"/>
    </n-tabs>
    <div class="content">
      <component :is="comp" ref="compRef"/>
    </div>
    <div class="footer">
      <Button
          @click="compRef.handleSubmit()"
          width="108px" height="56px"
          background="#2EB6B6" color="#fff">
        Save
      </Button>
    </div>
  </div>
</template>

<style scoped>
.container {
  width: 100%;
  height: calc(100vh - 140px - 35px);
  display: flex;
  flex-direction: column;
  margin-top: 35px;
}

.title {
  font-weight: bold;
  font-size: 32px;
  color: #272848;
  line-height: 32px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.tags {
  margin-top: 26px;
}

.tags:deep(.n-tabs-tab) {
  font-size: 18px;
  line-height: 24px;
}

.tags:deep(.n-tabs-nav-scroll-content) {
  border-color: #ECECEC !important;
}

.tags:deep(.n-tabs-tab) {
  color: #272848;
}

.tags:deep(.n-tabs-tab:hover) {
  color: #272848;
}

.tags:deep(.n-tabs-tab.n-tabs-tab--active) {
  color: #272848;
  font-weight: bold;
}

.tags:deep(.n-tabs-bar) {
  background-color: #272848;
}


.content {
  flex: 1;
  overflow-y: auto;
}

.footer {
  width: 100%;
  padding-top: 20px;
  padding-bottom: 20px;
  flex-shrink: 0;
}


@media (max-width: 1000px) {
  .container {
    width: 95%;
    margin: 0 auto;
    padding-top: 40px;
    height: 100vh; /* 简化高度计算 */
    display: flex;
    flex-direction: column;
  }

  .title {
    font-size: 24px;
    line-height: 24px;
  }

  .tags {
    margin-top: 16px;
  }


  .tags:deep(.n-tabs-tab) {
    font-size: 14px;
    line-height: 16px;
  }

  .content {
    flex: 1;
    overflow-y: auto;
    /* 移除固定高度，让flex布局自动分配空间 */
  }

  .footer {
    padding-top: 15px;
    padding-bottom: 15px;
  }

  .footer:deep(.btn) {
    height: 32px !important;
    border-radius: 32px !important;
    width: 50px !important;
    font-size: 14px !important;
  }
}
</style>