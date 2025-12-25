<!--
User: xuqing
Date: 22:27
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->


<script setup>
import BgImage from "@/assets/images/bg.jpg"
</script>

<template>
  <div class="login-container" :style="{backgroundImage: `url(${BgImage})`}">
    <div class="login-body">
      <router-view/>
    </div>
  </div>
</template>

<style scoped>
.login-container {
  width: 100%;
  min-height: 100vh;
  background-repeat: no-repeat;
  background-size: cover;
  background-position: center;
  display: flex;
  flex-direction: column;
}

.login-body {
  flex: 1;
  width: 100%;
  max-width: 800px;
  height: 100%;
  margin: 0 auto;
  display: grid;
  place-items: center;
}

@media (max-width: 1000px) {
  .login-container {
    height: auto;
    min-height: 100vh;
  }
}
</style>