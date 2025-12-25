<!--
User: xuqing
Date: 14:09
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->
<script setup>
import {computed, defineExpose, onMounted, ref} from "vue"
import ThemeSelect from "./ThemeSelect.vue"
import {useUserStoreHook} from "@/stores/modules/user.js"
import {ComputerOutlined, SmartphoneFilled} from "@vicons/material"
import {userAPI} from "@/api/modules/user.js"
import {useMessage} from "naive-ui"

const message = useMessage()

const userStore = useUserStoreHook()

const comp = ref(null)
const active = ref("homepage")
const view = ref('computer')

const form = ref({
  bgColor: "#FFFFFF",
  btnColor: "#2EB6B6"
})

const bgColors = ref([
  "#FFFFFF", "#FAFAFA", "#FFF4F4", "#FDF4FB",
  "#F6F4FF", "#FCF4FF", "#EBE3FF", "#E5EBFD",
  "#EAF2F6", "#EAF6F6", "#F1FEFE", "#F2FEFF",
  "#F2FFF4", "#F7FFF4", "#FFFFF3", "#FFFFF4",
  "#FFFFFC", "#FFFDFE", "#2C2A29", "#1C1C1C",
  "#1E1F2A", "#1B1F34", "#1D1F38", "#1D2124"
])
const btnColor = ref([
  "#FF6600", "#E51A4C", "#F54291", "#A820F2",
  "#6B20F2", "#4A20F2", "#3A45FF", "#1A5BFF",
  "#1A9CFF", "#1AAEC5", "#1A9C91", "#1A8068",
  "#28AA42", "#68AA1A", "#80681A", "#C5801A",
  "#E5661A", "#424242", "#4A1D23", "#1E1F30",
  "#1D2E2E", "#282A1D", "#402E1B", "#1C1E20"
])

const mockDetailData = {
  detail: {
    title: "Exploring the Future of Web Development",
    content: "In today's rapidly evolving digital landscape, web development continues to push boundaries with innovative technologies and frameworks.",
    created_at: Date.now() / 1000
  },
  user: {
    user_id: 1,
    username: "TechEnthusiast",
    avatar_url: undefined
  },
  tags: [
    {tag_id: 1, tag_name: "Tag1"},
    {tag_id: 2, tag_name: "Tag2"}
  ],
  answer_count: 10,
  like_count: 25
}

const handleChangeActive = async () => {
  let component = null
  switch (active.value) {
    case 'homepage':
      component = await import("/src/views/client/user/info/Index.vue")
      break;
    case 'post':
      component = await import("/src/views/client/content/detail/Index.vue")
      break;
    default:
      break;
  }
  if (component) {
    comp.value = component.default
  }
}

// 响应式控制
const windowWidth = ref(window.innerWidth)
const isMobile = computed(() => windowWidth.value <= 1000)

const updateWidth = () => {
  windowWidth.value = window.innerWidth
}


const handleSubmit = async () => {
  const jsonStr = JSON.stringify(form.value)
  try {
    const {code, msg} = await userAPI.editTheme(jsonStr)
    if (code !== 200) {
      message.error(msg)
      return
    }
    message.success(msg)
    userStore.user.templ = jsonStr
    userStore.setUser(userStore.user)
  } catch (e) {
    message.error(e.errMsg)
  }
}


// CSS 自定义属性
const cssVariables = computed(() => ({
  '--container-width': isMobile.value ? '100%' : 'calc(100% - 32px - 16px)',
  '--container-padding': isMobile.value ? '0 16px' : '0',
  '--label-font-size': isMobile.value ? '20px' : '26px',
  '--label-line-height': isMobile.value ? '28px' : '40px',
  '--grid-columns': isMobile.value ? '1' : '2',
  '--grid-gap': isMobile.value ? '20px' : '40px',
  '--iframe-width': view.value === 'phone' ? '320px' : '100%',
  '--iframe-height': isMobile.value ? '320px' : '450px',
  '--iframe-margin': isMobile.value ? '16px 0' : '20px auto',
  '--iframe-padding': isMobile.value ? '0 12px' : '0 16px',
  '--select-height': isMobile.value ? '36px' : '40px',
  '--select-tag-height': isMobile.value ? '28px' : '32px',
  '--select-tag-font-size': isMobile.value ? '12px' : '14px',
  '--select-tag-padding': isMobile.value ? '0 8px' : '0 12px',
  '--flex-direction': isMobile.value ? 'column' : 'row',
  '--flex-gap': isMobile.value ? '12px' : '0'
}))

onMounted(() => {
  if (!!userStore.user.templ){
    form.value = JSON.parse(userStore.user.templ)
    console.log(form.value)
  }

  handleChangeActive()
  window.addEventListener('resize', updateWidth)
})

defineExpose({
  handleSubmit
})

watch(() => active.value, handleChangeActive)
</script>

<template>
  <div class="container" :style="cssVariables">
    <n-grid :x-gap="isMobile ? 20 : 40" :cols="isMobile ? 1 : 2">
      <n-gi>
        <div class="label">Web background</div>
        <ThemeSelect
            v-model:value="form.bgColor"
            :colors="bgColors" :compact="isMobile"/>
      </n-gi>
      <n-gi>
        <div class="label">Accent Color</div>
        <ThemeSelect
            v-model:value="form.btnColor"
            :colors="btnColor" :compact="isMobile"/>
      </n-gi>
    </n-grid>
    <div class="iframe" :style="{background:form.bgColor}">
      <component
          :is="comp"
          :mockUserId="userStore.user.user_id"
          :mockMobile="view==='phone'"
          :mockDetail="mockDetailData"
          :mockBgColor="form.bgColor"
          :mockBtnColor="form.btnColor"/>
    </div>
    <n-flex align="center" justify="space-between" :vertical="isMobile" :wrap="false">
      <div class="iframe-select">
        <div
            v-for="item in [{key:'homepage',label:'Homepage'},{key:'post',label:'Post'}]"
            @click="active = item.key"
            :class="['iframe-select-tag', { 'iframe-select-tag-active': item.key === active }]">
          {{ item.label }}
        </div>
      </div>
      <div class="iframe-select" v-if="!isMobile">
        <div
            @click="view = 'computer'"
            :class="['iframe-select-tag',{ 'iframe-select-tag-active': view === 'computer' }]">
          <n-icon :size="isMobile ? 16 : 20">
            <ComputerOutlined/>
          </n-icon>
        </div>
        <div
            @click="view = 'phone'"
            :class="['iframe-select-tag',{ 'iframe-select-tag-active': view === 'phone' }]">
          <n-icon :size="isMobile ? 16 : 20">
            <SmartphoneFilled/>
          </n-icon>
        </div>
      </div>
    </n-flex>
  </div>
</template>

<style scoped>
.container {
  width: var(--container-width, calc(100% - 32px - 16px));
  height: auto;
  padding: var(--container-padding, 0);
  box-sizing: border-box;
}

.label {
  font-family: var(--font-family-btn), serif;
  font-weight: bold;
  font-size: var(--label-font-size, 26px);
  color: #000000;
  line-height: var(--label-line-height, 40px);
  text-align: left;
  font-style: normal;
  text-transform: none;
  box-sizing: border-box;
}

.iframe {
  width: var(--iframe-width, calc(100% - 32px));
  height: var(--iframe-height, 320px);
  margin: var(--iframe-margin, 20px auto);
  border: 1px solid #CBCBCB;
  border-radius: 8px;
  padding: var(--iframe-padding, 0 16px);
  box-sizing: border-box;
  overflow: auto;
}

.iframe-select-tag-active {
  color: #363737 !important;
  background: #eee !important;
}

.iframe-select {
  width: max-content;
  height: var(--select-height, 40px);
  border: 1px solid #CBCBCB;
  border-radius: 8px;
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 0 4px;
  box-sizing: border-box;
}

.iframe-select-tag:hover {
  color: #363737;
  cursor: pointer;
}

.iframe-select-tag {
  font-family: var(--font-family-btn), serif;
  color: #777;
  height: var(--select-tag-height, 32px);
  line-height: var(--select-tag-height, 32px);
  font-size: var(--select-tag-font-size, 14px);
  padding: var(--select-tag-padding, 0 12px);
  border-radius: 8px;
  font-weight: bold;
  width: max-content;
  display: flex;
  align-items: center;
  justify-content: center;
  box-sizing: border-box;
  transition: all 0.2s ease;
}

/* 媒体查询 - 使用 CSS 变量控制 */
@media (max-width: 1000px) {
  .container {
    --container-width: 100%;
    --container-padding: 0 16px;
    --label-font-size: 20px;
    --label-line-height: 28px;
    --grid-columns: 1;
    --grid-gap: 20px;
    --iframe-width: 100%;
    --iframe-height: 280px;
    --iframe-margin: 16px 0;
    --iframe-padding: 0 12px;
    --select-height: 36px;
    --select-tag-height: 28px;
    --select-tag-font-size: 12px;
    --select-tag-padding: 0 8px;
    --flex-direction: column;
    --flex-gap: 12px;
  }
}

/* 超小屏幕适配 */
@media (max-width: 375px) {
  .container {
    --container-padding: 0 12px;
    --label-font-size: 18px;
    --label-line-height: 24px;
    --iframe-height: 240px;
    --iframe-padding: 0 8px;
    --select-height: 32px;
    --select-tag-height: 24px;
    --select-tag-font-size: 11px;
    --select-tag-padding: 0 6px;
    --flex-gap: 8px;
  }
}

/* 防止内容溢出 */
.container * {
  max-width: 100%;
  box-sizing: border-box;
}
</style>