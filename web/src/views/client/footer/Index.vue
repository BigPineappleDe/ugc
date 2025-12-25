<!--
User: xuqing
Date: 12:41
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {useSysStoreHook} from "@/stores/modules/sys.js"

const sysStore = useSysStoreHook()

</script>

<template>
  <footer class="footer-container">
    <div class="footer-body">
      <n-flex :size="8">
        <span class="phone">Contact us 400-919-0000</span>
        <div class="footer-links">
          <span v-if="!sysStore.isMobile" class="separator">/</span>
          <a href="/privacypolicy" class="link">Privacy Notice</a>
          <a href="/cookienotice" class="link">Cookie Notice</a>
          <a href="#" class="link">Copyright Policy</a>
          <a href="/termsofservice" class="link">Terms of Use</a>
        </div>
      </n-flex>
      <div class="footer-copyright">
        <p>Copyright 2025 The Origin of Mountains Seas Forests Ltd., All Rights Reserved.</p>
      </div>
    </div>
  </footer>
</template>

<style scoped>

.footer-container:deep(*) {
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 14px;
  color: rgba(14, 14, 14, 0.71);
  line-height: 24px;
  text-align: center;
  font-style: normal;
  text-transform: none;
}

.footer-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 140px;
  background-color: #f0f0f0;
  color: #666;
}

.footer-links {
  display: flex;
  align-items: center;
  gap: 35px;
  margin-bottom: 10px;
  flex-wrap: wrap; /* 允许换行 */
  justify-content: center; /* 居中对齐 */
}

.link,
.phone {
  text-decoration: none;
  color: #666;
  white-space: nowrap;
}

.separator {
  color: #a0a0a0;
  font-size: 16px;
  margin: 0 5px;
}

.footer-copyright {
  margin-top: 5px;
}

.footer-copyright p {
  margin: 0;
}

@media (max-width: 1000px) {
  .footer-container {
    font-size: 10px;
    text-align: center;
    height: auto;
    align-items: center;
    justify-content: center;
  }

  .footer-container:deep(*) {
    font-size: 10px;
    text-align: center;
  }

  .footer-body {
    width: 90%;
    margin: 0 auto;
    padding: 10px 0;
  }

  .phone {
    width: 100%;
  }

  .footer-links {
    gap: 5px;
    margin-bottom: 5px
  }
}
</style>