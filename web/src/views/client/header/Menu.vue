<!--
User: xuqing
Date: 22:29
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {ref, onMounted, watch} from "vue"
import {categoryAPI} from "@/api/modules/category.js"
import {useRoute, useRouter} from "vue-router"


const router = useRouter()
const route = useRoute()

const headback = ref(route.meta.headback)

const categoryList = ref([])

const getCategoryList = async () => {
  try {
    const {data} = await categoryAPI.get({is_client: 1})
    categoryList.value = data
  } catch (e) {
    console.log(e)
  }
}

onMounted(() => {
  getCategoryList();
})

watch(() => route.meta.headback, (back) => {
  headback.value = back
})

</script>

<template>
  <div :class="'menu-wrapper'+(headback?' black':'')">
    <div class="menu-container">
      <nav class="menu-list">
        <a href="javascript:void(0)" :class="route.name==='Home'?'active':''" @click="router.push('/')">Home</a>
        <a
            :class="route.name==='Category' && route.params.name===item.category_name?'active':''"
            v-for="item in categoryList"
            href="javascript:void(0)"
            @click="router.push('/category/'+item.category_name)">
          {{ item.category_name }}
        </a>
      </nav>
    </div>
  </div>
</template>

<style scoped>
.menu-wrapper {
  width: 100vw;
  background: #fff;
}

.black {
  background: #000;
  color: #fff;
}

.menu-container {
  width: 100vw;
  height: 85px;
  line-height: 85px;
  /*margin-bottom: 30px;*/
}


.black > .menu-container {
  border-bottom: 1px solid rgba(236, 236, 236, 0.3);
}

.menu-list {
  padding-top: 30px;
  display: flex;
  justify-content: center;
  gap: 30px;
  border-bottom: 1px solid #ECECEC;
}

.menu-list > a {
  flex: 0 0 auto;
  color: #000000;
  text-decoration: none;
  font-size: 20px;
  line-height: 28px;
  padding-bottom: 24px;
  box-sizing: border-box;
  border-bottom: 1px solid transparent;
}

.black > .menu-container > .menu-list > a {
  color: #fff;
}

.active {
  flex: 0 0 auto;
  font-weight: bold;
  border-bottom: 1px solid #000!important;
}

a:hover {
  border-bottom: 1px solid #000;
}

.black > .menu-container > .menu-list > .active {
  font-weight: bold;
  border-bottom: 1px solid #fff;
}

.black > .menu-container > .menu-list > a:hover {
  border-bottom: 1px solid #fff;
}
</style>