<!--
User: xuqing
Date: 20:25
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineProps} from "vue"
import {useSysStoreHook} from "@/stores/modules/sys.js"

const sysStore = useSysStoreHook()

const props = defineProps({
  title: {
    type: String,
    default: ""
  }
})

</script>

<template>
  <div class="form-card-container">
    <div class="header-title">Welcome to<br v-if="sysStore.isMobile"> Origin Club</div>
    <div class="form-card-body">
      <div class="card-box">
        <div class="card-box-title">
          <slot name="title"/>
        </div>
        <div class="card-box-tips">
          <slot name="tips"/>
        </div>
        <div class="card-box-body">
          <slot name="body"/>
        </div>
        <div class="card-box-footer">
          <slot name="footer"/>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.form-card-container {
  width: 100%;
  height: auto;

  display: grid;
  place-items: center;
}

.header-title {
  height: 126px;
  font-family: var(--font-family-btn), serif;
  font-weight: bold;
  font-size: 61px;
  color: #FFFFFF;
  line-height: 126px;
  text-shadow: 0px 4px 4px rgba(17, 22, 32, 0.16);
  text-align: center;
  font-style: normal;
  text-transform: none;
  margin-bottom: 24px;
}

.form-card-body {
  width: 580px;
  height: auto;
  border-radius: 32px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(31, 38, 135, 0.1),
  inset 0 1px 0 1px rgba(255, 255, 255, 0.4),
  inset 0 -1px 0 1px rgba(255, 255, 255, 0.2);
  background: rgb(43, 43, 43, 0.1);
}

.card-box {
  padding: 16px 45px 25px 45px;
}

.card-box-title {
  font-family: var(--font-family-btn), serif;
  font-weight: bold;
  font-size: 38px;
  color: #FFFFFF;
  line-height: 64px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.card-box-tips {
  font-family: var(--font-family-btn), serif;
  font-size: 14px;
  color: #FFFFFF;
  line-height: 22px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.card-box-tips:deep(span,p) {
  font-family: var(--font-family-btn), serif;
}

.card-box-body {
  margin-top: 30px;
}

.card-box-footer {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 12px;
  color: rgba(255, 255, 255, 0.7);
  line-height: 22px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.card-box-footer:deep(span,p) {
  font-family: var(--font-family-btn), serif;
}

@media (max-width: 1000px) {
  .form-card-body {
    width: 90%;
    height: auto;
    border-radius: 20px;
  }

  .header-title {
    height: 80px;
    line-height: 1.5;
    font-size: 30px;
  }


  .card-box {
    padding: 15px 25px 15px 25px;
  }

  .card-box-title {
    font-size: 24px;
    line-height: 32px;
  }

  .card-box-tips{
    font-size: 12px;
    line-height: 16px;
  }

  .card-box-body{
    margin-top: 20px;
  }

  .card-box-footer{
    font-size: 10px;
    line-height: 16px;
  }
}
</style>