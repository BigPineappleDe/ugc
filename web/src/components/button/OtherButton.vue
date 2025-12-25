<!--
User: xuqing
Date: 16:06
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: 
 -->

<script setup>
import {h, ref, reactive, defineProps, watch, onMounted} from "vue"
import OtherSVG from "@/assets/icons/other.svg";
import Button from "@/components/button/Button.vue";
import ShareSVG from "@/assets/icons/share-2.svg"
import EyeSVG from "@/assets/icons/eye-3.svg"
import MarkSVG from "@/assets/icons/mark-3.svg"
import {useMessage} from "naive-ui"
import {hiddenAPI} from "@/api/modules/hidden.js"
import {auditAPI} from "@/api/modules/audit.js";

import Share from "@/components/share/Share.vue"

const message = useMessage()

const props = defineProps({
  business: {
    type: String,
    default: null
  },
  id: {
    type: Number,
    default: null
  },
  shareUrl: {
    type: String,
    default: undefined
  }
})


const targetId = ref(props.id)

const options = ref([
  {
    label: renderText('Block', {color: '#D31F1F', fontSize: '14px', fontFamily: 'var(--font-family-btn), serif'}),
    key: 'block',
    icon: renderIcon(EyeSVG),
    props: {
      onClick: async () => {
        try {
          const {msg} = await hiddenAPI.add(props.business, props.id)
          if (msg === 'success') {
            message.success('Blocked successfully')
          }
        } catch (e) {
          message.error(e.errMsg)
        }
      }
    }
  },
  {
    label: renderText('Report', {color: '#D31F1F', fontSize: '14px', fontFamily: 'var(--font-family-btn), serif'}),
    key: 'report',
    icon: renderIcon(MarkSVG),
    props: {
      onClick: () => {
        showModal.value = true
      }
    }
  },
])

function renderIcon(icon) {
  return () => {
    return h(icon, null, {
      default: () => h(icon)
    });
  };
}

function renderText(txt, style = {}) {
  return () => {
    return h("span", {style: style}, {
      default: () => txt
    });
  };
}

const dropdownThemeOverrides = {
  peers: {
    Dropdown: {
      borderRadius: '8px',
      color: '#fff',
      textColor: '#333'
    }
  }
}

onMounted(() => {
  if (props.shareUrl) {
    //options 前加一个
    options.value.unshift({
      label: renderText('Share', {color: '#272848', fontSize: '14px', fontFamily: 'var(--font-family-btn), serif'}),
      key: 'share',
      icon: renderIcon(ShareSVG),
      props: {
        onClick: () => {
          showShareModal.value = true
        }
      }
    })
  }
})

watch(() => props.id, (val) => {
  targetId.value = val
})

const showModal = ref(false)

const reportForm = reactive({
  business_id: props.id, business_type: props.business, comment: undefined
})

const handleSubmit = async () => {
  try {
    const {msg} = await auditAPI.add(reportForm.business_id, reportForm.business_type, reportForm.comment)
    if (msg === 'success') {
      message.success('Submitted successfully')
      showModal.value = false
    }
  } catch (e) {
    message.error(e.errMsg)
  }
}

const showShareModal = ref(false)

</script>

<template>
  <n-dropdown :theme-overrides="dropdownThemeOverrides" :options="options">
    <slot name="share-btn">
      <div class="other-btn">
        <Button>
          <OtherSVG/>
        </Button>
      </div>

    </slot>
  </n-dropdown>
  <n-modal
      v-model:show="showModal"
      title="Report"
      preset="card"
      :style="{width:'600px'}"
      positive-text="Submit"
      negative-text="Cancel">
    <template #default>
      <n-input type="textarea" v-model:value="reportForm.comment"/>
    </template>
    <template #footer>
      <div class="edit-modal-footer">
        <Button @click="showModal=false" background="#fff" color="#000" border="1px solid #000">Cancel</Button>
        <Button @click="handleSubmit">Submit</Button>
      </div>
    </template>
  </n-modal>
  <n-modal
      v-model:show="showShareModal"
      title="Share"
      preset="card"
      :style="{width:'600px'}">
    <template #default>
      <Share :url="props.shareUrl" text="I found this fascinating, check it out!"></Share>
    </template>
  </n-modal>
</template>

<style scoped>


.edit-modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
.other-btn:deep(.btn){
  background-color: #F3F3F3!important;
}

@media (max-width: 1000px) {
  .other-btn:deep(.btn){
    padding: 0!important;
    background-color: transparent!important;
  }
}
</style>