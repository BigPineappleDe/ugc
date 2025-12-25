<script setup>
import {onMounted, onUnmounted, ref, watch, nextTick} from "vue"
import {useSysStoreHook} from "@/stores/modules/sys.js"
import {useRoute} from "vue-router"

const route = useRoute()

const sysStore = useSysStoreHook()

const themeOverrides = {
  common: {
    // 设置通用字体族
    fontFamily: 'Cardiff, sans-serif',
  },
  Message: {
    fontSize: '20px',
  },
}


// 响应式数据判断是否为手机设备
const isMobile = ref(false)

// 判断是否为手机设备
const checkIsMobile = () => {
  isMobile.value = window.innerWidth <= 1000
  sysStore.setIsMobile(isMobile.value)
}

// 初始化检查
onMounted(async () => {

  checkIntercom()
  checkIsMobile()
  // 监听窗口大小变化
  window.addEventListener('resize', checkIsMobile)

  await nextTick()
  await nextTick()
  init()
})

// 组件卸载时移除事件监听
onUnmounted(() => {
  window.removeEventListener('resize', checkIsMobile)
})

const init = () => {
  window.intercomSettings = {
    api_base: "https://api-iam.intercom.io",
    app_id: "z21dleyo",
    language_override: "en",
  };
  (function () {
    var w = window;
    var ic = w.Intercom;
    if (typeof ic === "function") {
      ic('reattach_activator');
      ic('update', w.intercomSettings);
    } else {
      var d = document;
      var i = function () {
        i.c(arguments);
      };
      i.q = [];
      i.c = function (args) {
        i.q.push(args);
      };
      w.Intercom = i;
      var l = function () {
        var s = d.createElement('script');
        s.type = 'text/javascript';
        s.async = true;
        s.src = 'https://widget.intercom.io/widget/z21dleyo';
        var x = d.getElementsByTagName('script')[0];
        x.parentNode.insertBefore(s, x);
      };
      if (document.readyState === 'complete') {
        l();
      } else if (w.attachEvent) {
        w.attachEvent('onload', l);
      } else {
        w.addEventListener('load', l, false);
      }
    }
  })();
}

const checkIntercom = async () => {
  await nextTick()
  if (typeof window.Intercom !== 'function') return
  if (route.name !== "Home") {
    Intercom('update', {hide_default_launcher: true});
  } else {
    Intercom('update', {hide_default_launcher: false});
  }
}

watch(() => route.name, async () => {
  await checkIntercom()
})


</script>

<template>
  <NConfigProvider :theme-overrides="themeOverrides">
    <n-spin :show="sysStore.init" description="Loading...">
      <NMessageProvider>
        <router-view/>
      </NMessageProvider>
    </n-spin>
  </NConfigProvider>
</template>

<style scoped>

</style>
