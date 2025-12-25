<!--
User: xuqing
Date: 22:43
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>

</script>

<template>
  <div class="round-button">
    <div class="round-icon"><slot name="icon"/></div>
    <div class="round-label"><slot/></div>
  </div>
</template>

<style scoped>
.round-button {
  width: 100%;
  height: 68px;
  border-radius: 68px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(31, 38, 135, 0.1),
  inset 0 1px 0 1px rgba(255, 255, 255, 0.4),
  inset 0 -1px 0 1px rgba(255, 255, 255, 0.2);
  background: rgb(255,255,255, 0.4);
  font-family: var(--font-family-btn), serif;
  font-weight: 400;
  font-size: 20px;
  color: #FFFFFF;
  text-align: center;
  font-style: normal;
  text-transform: none;

  display: grid;
  grid-template-columns: 64px 1fr 64px; /* 左中右三列布局 */
  align-items: center;
  padding: 0 10px; /* 调整内边距 */
  box-sizing: border-box;

  cursor: pointer;
}

.round-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  grid-column: 1;
}

.round-label{
  display: flex;
  align-items: center;
  justify-content: center;
  grid-column: 2;
  font-family: var(--font-family-btn), serif;
}

@media (max-width: 1000px) {
  .round-button {
    grid-template-columns: 32px 1fr 32px;
    height: 48px;
    border-radius: 48px;
    font-size: 16px;
  }
}
</style>