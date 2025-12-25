<!--
User: xuqing
Date: 13:39
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {h, ref, onMounted, watch} from "vue"
import {
  BookOutline as BookIcon,
} from "@vicons/ionicons5";
import {NIcon} from "naive-ui"
import {RouterLink, useRoute} from "vue-router";
import {useUserStoreHook} from "@/stores/modules/user.js"

const userStore = useUserStoreHook()

const menuInstRef = ref(null)

const selectedKey = ref("")

const route = useRoute()

function renderIcon(icon) {
  return () => h(NIcon, null, {default: () => h(icon)});
}

const menuOptions = ref([
  {
    label: () => h(
        "h4",
        {to: {name: "Index"},style: {color: "var(--font-color-black1)",fontSize:'26px'}},
        {default: () => "Origin Club"}
    ),
    disabled: true,
  },
  {
    key: "divider-1",
    type: "divider",
    props: {
      style: {
        marginLeft: "32px"
      }
    }
  },
]);

const getMenuList = (list = []) => {
  let menuList = []
  list.forEach(item => {
    let target = {
      label: undefined,
      //icon: renderIcon(BookIcon),
      key: item.name,
    }
    if (item.children) {
      target.label = item.meta.title
      target.children = [...getMenuList(item.children)]
    } else {
      target.label = () => h(
          RouterLink,
          {to: {name: item.name}},
          {default: () => item.meta.title}
      )
    }
    menuList.push(target)
  })
  return menuList
}

onMounted(() => {
  getMenuList(userStore.adminRouterList).forEach(val => {
    menuOptions.value.push(val)
  })
  selectedKey.value = route.name.toString()
  menuInstRef.value?.showOption(selectedKey.value);
})

watch(() => route.name, (r) => {
  selectedKey.value = route.name.toString()
  menuInstRef.value?.showOption(selectedKey.value);
})


</script>

<template>
  <n-menu
      class="admin-menu"
      ref="menuInstRef"
      v-model:value="selectedKey"
      :collapsed-width="64"
      :collapsed-icon-size="22"
      :options="menuOptions"
  />
</template>

<style scoped>
.admin-menu:deep(.n-menu-item-content.n-menu-item-content--disabled) {
  opacity: 1 !important;
}
</style>