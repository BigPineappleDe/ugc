<!--
User: xuqing
Date: 00:45
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps, ref, onMounted} from "vue"
import {useMessage} from "naive-ui"
import {auditAPI} from "@/api/modules/audit.js"
import {userAPI} from "@/api/modules/user.js"
import {REPORT_TYPE} from "@/constants/report.js"

const message = useMessage()

const props = defineProps({
  item: {
    type: Object,
    default: {}
  }
})

const banValue = ref(7)
const banOptions = ref([
  {
    label: '7 Days',
    value: 7
  },
  {
    label: '30 Days',
    value: 30
  },
  {
    label: '1 Year',
    value: 365
  },
  {
    label: 'Permanent',
    value: 365 * 100 // 100年也算永久封禁了
  }
])

const business = ref({})
const getBusiness = async () => {
  const {data} = await auditAPI.getBusiness(props.item.question_id, REPORT_TYPE.QUESTION)
  business.value = data
}

const editStatus = async (type) => {
  try {
    // 当前整型时间戳
    let banTime = 0
    if (type === 'ban') {
      banTime = Math.floor(new Date().getTime() / 1000) + (banValue.value * 24 * 60 * 60);
    }
    const {msg} = await userAPI.editStatus(props.item.author.user_id, type, banTime)
    if (msg === 'success') {
      message.success('Success')
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

onMounted(() => {
  getBusiness()
})

</script>

<template>
  <n-flex>
    <n-card title="User Information">
      <p>Username: {{ props.item.author.username }}</p>
      <p>Violation Count: {{ props.item.author.violation_count }}</p>
      <p>Observer: {{ props.item.author.observer === 0 ? 'No' : 'Yes' }}</p>
    </n-card>
    <n-card title="Report Records">
      <div class="report-body">
        <div class="report-body-item" v-for="i in business">
          <div class="report-body-username">{{ i.submitter.username }}<span>({{ i.submit_at }})</span></div>
          <div>{{ i.extra_data.content }}</div>
        </div>
      </div>
    </n-card>
    <n-card title="User Penalty">
      <n-flex>
        <!-- 警告按钮 -->
        <n-button strong secondary type="warning" style="width: 100%" @click="editStatus('warning')">Send Warning
        </n-button>
        <!-- 封禁按钮 -->
        <n-flex>
          <n-select v-model:value="banValue" :options="banOptions" style="width: 154px"/>
          <n-button strong secondary type="error" @click="editStatus('ban')">Ban User</n-button>
        </n-flex>
        <!-- 添加观察按钮 -->
        <n-button strong secondary style="width: 100%" type="default" @click="editStatus('observer')">Add to Watchlist
        </n-button>
      </n-flex>

    </n-card>
  </n-flex>

</template>

<style scoped>
.report-body {
  max-height: 100px;
  overflow-y: auto;
}

.report-body-item {
  background: #eee;
  padding: 5px;
  border-radius: 10px;
  margin-bottom: 10px;
}

.report-body-username {
  font-weight: bold;
}

.report-body-username > span {
  font-size: 10px;
  color: #999;
  margin-left: 10px;
}
</style>