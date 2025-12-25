<!--
User: xuqing
Date: 10:21
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import { ref, onMounted } from "vue"
import Card from "@/components/admin/card/Index.vue"
import { sysAPI } from "@/api/modules/sys.js"
import {
  DocumentTextOutline,
  PeopleOutline,
  PersonAddOutline,
  AddCircleOutline,
  TimeOutline
} from "@vicons/ionicons5"
import { NIcon, NGrid, NGi, NCard, NList, NListItem, NThing, NTag, NFlex } from "naive-ui"

const val = ref({})

const init = async () => {
  try {
    const { data } = await sysAPI.getDashboard()
    val.value = data
  } catch (e) {
    console.log(e)
  }
}

const getRankClass = (index) => {
  if (index === 0) return 'first'
  if (index === 1) return 'second'
  if (index === 2) return 'third'
  return 'normal'
}

onMounted(() => {
  init()
})
</script>

<template>
  <Card :add="false" @reload="init()">
    <template #content>
      <n-grid :cols="5" :x-gap="12" :y-gap="12">
        <n-gi>
          <div class="stat-card">
            <div class="stat-card-icon" style="background-color: #409eff">
              <n-icon size="24" color="#fff">
                <DocumentTextOutline />
              </n-icon>
            </div>
            <div class="stat-card-info">
              <div class="stat-card-title">Total Content</div>
              <div class="stat-card-value">{{ val.question_query_count }}</div>
            </div>
          </div>
        </n-gi>
        <n-gi>
          <div class="stat-card">
            <div class="stat-card-icon" style="background-color: #67c23a">
              <n-icon size="24" color="#fff">
                <PeopleOutline />
              </n-icon>
            </div>
            <div class="stat-card-info">
              <div class="stat-card-title">Total Users</div>
              <div class="stat-card-value">{{ val.user_query_count }}</div>
            </div>
          </div>
        </n-gi>
        <n-gi>
          <div class="stat-card">
            <div class="stat-card-icon" style="background-color: #e6a23c">
              <n-icon size="24" color="#fff">
                <PersonAddOutline />
              </n-icon>
            </div>
            <div class="stat-card-info">
              <div class="stat-card-title">New Users</div>
              <div class="stat-card-value">{{ val.new_user_query_count }}</div>
            </div>
          </div>
        </n-gi>
        <n-gi>
          <div class="stat-card">
            <div class="stat-card-icon" style="background-color: #f56c6c">
              <n-icon size="24" color="#fff">
                <AddCircleOutline />
              </n-icon>
            </div>
            <div class="stat-card-info">
              <div class="stat-card-title">New Content</div>
              <div class="stat-card-value">{{ val.new_question_query_count }}</div>
            </div>
          </div>
        </n-gi>
        <n-gi>
          <div class="stat-card">
            <div class="stat-card-icon" style="background: #909399">
              <n-icon size="24" color="#fff">
                <TimeOutline />
              </n-icon>
            </div>
            <div class="stat-card-info">
              <div class="stat-card-title">Pending Review</div>
              <div class="stat-card-value">{{ val.audit_question_query_count }}</div>
            </div>
          </div>
        </n-gi>
      </n-grid>

      <!-- 在现有模板中替换 ranking-card 部分 -->
      <n-card title="Review Ranking" class="ranking-card">
        <div class="ranking-container">
          <n-flex vertical>
            <div
                v-for="(item, index) in val.audit_question_member_count"
                :key="item.username"
                class="ranking-item"
                :class="getRankClass(index)"
            >
              <div class="rank-number">{{ index + 1 }}</div>
              <div class="user-info">
                <span class="username">{{ item.username }}</span>
              </div>
              <div class="review-count">
                <n-tag type="primary" size="small">
                  {{ item.total }} reviews
                </n-tag>
              </div>
            </div>
          </n-flex>
        </div>
      </n-card>
    </template>
  </Card>
</template>

<style scoped>
.stat-card {
  display: flex;
  align-items: center;
  padding: 20px;
  background: #ffffff;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
  transition: all 0.3s ease;
  height: 100px;
}

.stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.12);
}

.stat-card-icon {
  width: 50px;
  height: 50px;
  border-radius: 10px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 15px;
  flex-shrink: 0;
}

.stat-card-info {
  flex: 1;
  overflow: hidden;
}

.stat-card-title {
  font-size: 14px;
  color: #666;
  margin-bottom: 4px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.stat-card-value {
  font-size: 24px;
  font-weight: 600;
  color: #333;
}

.ranking-card {
  margin-top: 20px;
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}

.ranking-card :deep(.n-card__content) {
  padding: 0;
}

.rank-badge {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: bold;
  color: #fff;
}

.rank-badge.first {
  background: #ffd700;
  color: #000;
}

.rank-badge.second {
  background: #c0c0c0;
}

.rank-badge.third {
  background: #cd7f32;
}

.rank-badge.normal {
  background: #909399;
}

.username {
  font-size: 16px;
  font-weight: 500;
  color: #333;
}

.ranking-container {
  padding: 10px 30px;
}

.ranking-item {
  display: flex;
  align-items: center;
  padding: 12px 15px;
  border-radius: 8px;
  margin-bottom: 8px;
  transition: all 0.2s ease;
}

.ranking-item:hover {
  background-color: #f5f5f5;
}

.ranking-item.first {
  background-color: #fff8e1;
  border-left: 4px solid #ffd700;
}

.ranking-item.second {
  background-color: #f5f5f5;
  border-left: 4px solid #c0c0c0;
}

.ranking-item.third {
  background-color: #fdf5e6;
  border-left: 4px solid #cd7f32;
}

.rank-number {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background-color: #909399;
  color: white;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  font-weight: bold;
  margin-right: 15px;
}

.ranking-item.first .rank-number {
  background-color: #ffd700;
  color: #000;
}

.ranking-item.second .rank-number {
  background-color: #c0c0c0;
}

.ranking-item.third .rank-number {
  background-color: #cd7f32;
}

.user-info {
  flex: 1;
}

.username {
  font-size: 15px;
  font-weight: 500;
  color: #333;
}

.review-count {
  margin-left: 10px;
}
</style>
