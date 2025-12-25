<!--
User: xuqing
Date: 23:31
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {defineEmits} from "vue"
import bulbImage from "@/assets/images/bulb.png"
import editSVG from "@/assets/icons/edit-2.svg"
import Button from "@/components/button/Button.vue"

const emits = defineEmits(["handleButton"])

</script>

<template>
  <div class="ad-bulb-container">
    <div class="content">
      <p class="title">New thoughts or story?</p>
      <p class="tips">Tell our your thoughts or story</p>
      <Button padding="0 18px 0 0" width="160px" font-size="18px" @click="emits('handleButton')" class="btn" background="#0C0C0C">
        <editSVG class="edit-svg"/>
        Write Now
      </Button>
    </div>
    <div class="icon">
      <img :src="bulbImage" alt="">
    </div>
  </div>
</template>

<style scoped>
.ad-bulb-container {
  width: 100%;
  height: 208px;
  margin: 20px 0;
  background: rgba(26, 163, 163, 0.28);
  border-radius: 15px;
  overflow: hidden;
  position: relative;
}

.content, .icon {
  position: absolute;
}

.content {
  left: 27px;
  top: 30px;
  z-index: 1;
}

.icon {
  right: 47px;
  z-index: 0;
}

.title {
  font-size: 28px;
  line-height: 58px;
  font-weight: bold;
}

.tips {
  font-size: 16px;
  line-height: 24px;
}

.btn {
  margin-top: 20px;
  height: 45px;
  line-height: 45px;
}

.edit-svg {
  transform: scale(0.5) !important;
  transform-origin: center !important;
  width: 45px !important;
  height: 45px !important;
}

@media (max-width: 1000px) {
  .icon{
    right: 2px;
  }
  .ad-bulb-container{
    height: 198px;
  }
  .title{
    font-size: 18px;
    line-height: 48px;
  }

  .tips {
    font-size: 12px;
    line-height: 14px;
  }
}
</style>