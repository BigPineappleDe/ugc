<!--
User: xuqing
Date: 23:56
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action:  内容编辑页
 -->

<script setup>
import {ref, onMounted, nextTick} from "vue"
import {useRouter, useRoute} from "vue-router"
import Button from "@/components/button/Button.vue"
import QuillEditor from "@/components/editor/Quill.vue";
import TiptapEditor from "@/components/editor/Tiptap.vue"
import RemoveSVG from "@/assets/icons/remove.svg"
import {categoryAPI} from "@/api/modules/category.js"
import {ArrowNarrowLeft} from "@vicons/tabler"
import {questionAPI} from "@/api/modules/question.js"
import {useMessage} from "naive-ui";
import {hexToRgba, sleep} from "@/utils/base.js";
import {useDetailStoreHook} from "@/stores/modules/detail.js"
import {useUserStoreHook} from "@/stores/modules/user.js"

const detailStore = useDetailStoreHook()
const message = useMessage()
const router = useRouter()
const route = useRoute()
const userStore = useUserStoreHook()

const quillRef = ref(true)

const form = ref({
  category_id: undefined,
  title: undefined,
  content: undefined,
  tags: [],
})

const options = ref([
  {
    label: "Drive My Car",
    value: "song1"
  }
])

const rules = {
  /*title: [
    {
      required: true,
      message: "请输入标题",
      trigger: "blur"
    }
  ]*/
}

const bgColor = ref("#FFFFFF")
const btnColor = ref("#2EB6B6")

const categoryList = ref([])

const getCategoryList = async () => {
  try {
    const {data} = await categoryAPI.get({is_client: 1})
    categoryList.value = data
  } catch (e) {
    console.log(e)
  }
}

const handleUpdateCallback = (value) => {
  form.value.content = value
}

const handleSubmit = async (isDraft = 0) => {
  try {
    if (isDraft === 1) form.value.is_draft = 1
    const result = await questionAPI.add(form.value)
    message.success(result.msg)
    await sleep(1)
    router.push(`/detail/${result.data}`)
  } catch (e) {
    message.error(e.errMsg)
  }
}

const inputRefs = ref([])

const setInputRef = (el, index) => {
  if (el) {
    inputRefs.value[index] = el
  }
}

const adjustInputWidth = (event) => {
  const input = event.target
  // 创建一个临时的span来测量文本宽度
  const span = document.createElement('span')
  span.style.visibility = 'hidden'
  span.style.position = 'absolute'
  span.style.fontSize = getComputedStyle(input).fontSize
  span.style.fontFamily = getComputedStyle(input).fontFamily
  span.textContent = input.value || input.placeholder
  document.body.appendChild(span)
  // 设置输入框宽度
  let widthStr = span.offsetWidth + 10 + 'px'
  if (span.textContent === "") widthStr = ""
  input.style.width = widthStr

  document.body.removeChild(span)
}

const handlePreview = async () => {
  for (let i in form.value) {
    const target = form.value[i]
    if (target === undefined) {
      message.error("Please fill in the article information completely.")
      return;
    }
    if (target instanceof Array && target.length === 0) {
      message.error("Please fill in the article information completely.")
      return;
    }
  }
  detailStore.setPreview(form.value)
  await nextTick()
  window.open("/detail/preview")
}

const getDaftDetail = async () => {
  const {data} = await questionAPI.list({page: 1, page_size: 1, is_draft: 1})
  if (!data) return;
  const target = data[0]
  const result = await questionAPI.get({question_id: target.question_id})
  form.value = {
    question_id: target.question_id,
    category_id: result.data.category.category_id,
    title: result.data.detail.title,
    content: result.data.detail.content,
    tags: [],
  }
  if (result.data.tags){
    result.data.tags.forEach(tag => {
      form.value.tags.push(tag.tag_name)
    })
  }
  quillRef.value = false
  await nextTick()
  quillRef.value = true
}

// 在 onMounted 中初始化宽度
onMounted(async () => {
  await getCategoryList()
  await getDaftDetail()
  // 延迟执行以确保DOM已渲染
  setTimeout(() => {
    inputRefs.value.forEach(input => {
      if (input) {
        const event = {target: input}
        adjustInputWidth(event)
      }
    })
  }, 0)

  if (!!userStore.user.templ) {
    const templ = JSON.parse(userStore.user.templ)
    bgColor.value = templ.bgColor
    btnColor.value = templ.btnColor
    console.log(bgColor.value, btnColor.value)
  }
})
</script>

<template>
  <div :style="{backgroundColor: bgColor}">
    <div class="edit-container">
      <div class="header">
        <div class="back" @click="router.back()">
          <n-icon size="22px">
            <ArrowNarrowLeft/>
          </n-icon>
          <div>Return</div>
        </div>
        <div class="action-btn">
          <Button background="#F3F3F3" color="#000" font-size="18px" @click="handlePreview">Preview</Button>
          <Button background="#1C1C1E" font-size="18px" @click="handleSubmit(1)">Save the draft</Button>
        </div>
      </div>
      <n-form :model="form" :rules="rules" ref="formRef">
        <div class="content">
          <n-form-item label="Select the category" path="category">
            <n-select
                label-field="category_name"
                value-field="category_id"
                size="large"
                v-model:value="form.category_id"
                placeholder="Please choose a topic"
                :options="categoryList"/>
          </n-form-item>
          <n-form-item label="Title" path="title">
            <n-input
                v-model:value="form.title"
                type="textarea"
                maxlength="200"
                show-count
                placeholder="Enter your title (up to 20 characters)"
            />
          </n-form-item>
          <n-form-item label="Content" path="content">
            <template #label>
              <div class="content-label">
                <div>Content</div>
                <div class="content-tips-body"><span class="content-tips">ⓘ</span> You could directly @who</div>
              </div>
            </template>
            <TiptapEditor
                v-if="quillRef"
                v-model:content="form.content"
                placeholder="Enter your content"
                :max-length="200000"
            />
            <QuillEditor
                v-if="false"
                :content="form.content"
                placeholder="Enter your content"
                :max-length="10000"
                @updateCallback="handleUpdateCallback"/>
          </n-form-item>
          <n-form-item label="Add tags" path="tags">
            <n-flex>
              <div v-for="(tag,idx) in form.tags" class="tags" :style="{backgroundColor: hexToRgba(btnColor,0.1)}">
                <input
                    class="tag-input"
                    type="text"
                    :style="{color:btnColor}"
                    @input="adjustInputWidth($event)"
                    :ref="el => setInputRef(el, idx)"
                    v-model="form.tags[idx]">
                <RemoveSVG @click="form.tags.splice(idx,1)" class="remove-tag"/>
              </div>
              <Button
                  :background="hexToRgba(btnColor,0.1)"
                  :color="btnColor"
                  @click="form.tags.push('')">+ Add
              </Button>
            </n-flex>
          </n-form-item>
        </div>
        <div class="footer">
          <n-form-item>
            <Button :background="btnColor" @click="handleSubmit(0)">Publish Now</Button>
          </n-form-item>
        </div>
      </n-form>
    </div>
  </div>
</template>

<style scoped>
.edit-container {
  width: 100%;
  max-width: 1120px;
  margin: 0 auto;
  height: 100vh;
  display: flex;
  flex-direction: column;
}

.header {
  flex-shrink: 0;
  width: 100%;
  height: 120px;
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.back {
  cursor: pointer;
  font-size: 32px;
  color: #6d6d75;
  display: flex;
  gap: 10px;
  align-items: center; /* 添加这行来实现垂直居中 */
  line-height: normal; /* 重置行高以避免干扰 */
}

.action-btn {
  display: flex;
  gap: 14px;
}

.content {
  flex: 1; /* 占据剩余空间 */
  overflow-y: auto; /* 垂直滚动 */
  width: 100%;
  max-width: 800px;
  margin: 0 auto;
  height: calc(100vh - 120px - 200px);

  padding-bottom: 20px;
}

.footer {
  flex-shrink: 0;
  width: 100%;
  max-width: 800px;
  margin: 0 auto;
  height: auto;
  overflow: auto;
}

.content:deep(.n-form-item-label__text) {
  font-weight: bold;
  font-size: 18px;
  line-height: 24px;
  color: #272848;
}

.content-label {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 25px;
}

.content-tips-body {
  font-family: var(--font-family-btn), serif;
  font-size: 12px;
  color: #888888;
  line-height: 24px;
  text-align: left;
  font-style: normal;
  text-transform: none;
}

.content-tips {
  font-size: 9px;
  font-weight: bold;
}

.tags {
  font-family: var(--font-family-base), serif !important;
  font-weight: normal;
  font-style: italic;
  width: auto;
  height: 45px;
  border-radius: 25px;
  background-color: rgb(231, 231, 231);
  color: rgb(27, 27, 27);
  line-height: 45px;
  font-size: 16px;
  padding: 0 35px;
  display: flex;
  align-items: center;
}

.remove-tag {
  margin-left: 8px;
}

.tag-input {
  font-size: 16px;
  background: transparent;
  outline: none;
  font-family: var(--font-family-base), serif;
  box-sizing: border-box;
  border: none;
}

@media (max-width: 1000px) {
  .edit-container {
    width: 90%;
  }

  .back {
    font-size: 22px;
    gap: 5px;
  }

  .action-btn:deep(.btn) {
    line-height: 30px !important;
    font-size: 12px !important;
    height: 30px !important;
    padding: 0 5px !important;
    border-radius: 35px !important;
  }

  .content {
    padding: 0;
    height: calc(100vh - 120px - 100px);
  }
}
</style>