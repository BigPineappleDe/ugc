<!--
User: xuqing
Date: 00:24
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action: quill编辑器
 -->

<script setup>
import {defineProps, ref, shallowRef, onMounted, onBeforeUnmount, nextTick, defineEmits} from "vue"
import Quill from 'quill';
import 'quill/dist/quill.snow.css';
import QuillImageDropAndPaste from 'quill-image-drop-and-paste';
import QuillImageResize from "quill-blot-formatter"
// 假设 fileAPI 已经正确导入
import {fileAPI} from "@/api/modules/file.js"

const emits = defineEmits(['updateCallback'])

const props = defineProps({
  content: {
    type: String,
    default: "",
  },
  placeholder: {
    type: String,
    default: undefined,
  },
  maxLength: {
    type: Number,
    default: 10000,
  },
})

const contentLength = ref(0)

const editorRef = ref(null)
const quill = shallowRef(null);

const init = async () => {

  // 注册插件
  Quill.register('modules/imageDropAndPaste', QuillImageDropAndPaste)
  Quill.register("modules/imageResize",QuillImageResize)

  // 注册 Quill 视频 Blot，使其支持 <video> 标签 (可选，但推荐)
  const Video = Quill.import('formats/video');
  // 覆盖默认的 Quill 视频格式，以确保在编辑器内渲染
  class CustomVideo extends Video {
    static create(value) {
      // 创建基本的 <video> 元素
      const node = super.create(value)
      node.setAttribute('src', value);
      node.setAttribute('width', '100%');
      node.setAttribute("controls","controls");
      return node;
    }
    static value(node) {
      return node.getAttribute('src');
    }
  }
  CustomVideo.blotName = 'video';
  CustomVideo.tagName = 'VIDEO';
  Quill.register(CustomVideo, true);

  // 实例化 Quill
  quill.value = new Quill(editorRef.value, {
    theme: 'snow',
    placeholder: props.placeholder,
    modules: {
      toolbar: {
        container: [
          ['bold', 'italic', 'underline', 'strike'],
          ['link', 'image', 'video'],
          [{'list': 'ordered'}, {'list': 'bullet'}],
          [{'indent': '-1'}, {'indent': '+1'}],
          ['clean']
        ],
        handlers: {
          'image': handleImageClick,
          'video': handleVideoClick, // 视频按钮处理
        }
      },
      imageDropAndPaste: {
        handler: handleImageUpload,
      },
      imageResize: {// 调整图片大小
        displayStyles: {
          backgroundColor: 'black',
          border: 'none',
          color: 'white'
        },
        modules: ['Resize', 'DisplaySize', 'Toolbar']
      },
      history: {
        delay: 1000,
        maxStack: 100,
        userOnly: true
      }
    }
  });

  // 初始化内容
  if (props.content) {
    quill.value.root.innerHTML = props.content
    contentLength.value = quill.value.getText().trim().length;
  }

  // 监听内容变化，同步到父组件
  quill.value.on('text-change', handleTextChange);
}

const enableImageDrag = () => {
  const editor = quill.value.root

}

// 内容改变
const handleTextChange = (delta, oldDelta, source) => {
  // 获取纯文本内容
  const text = quill.value.getText();
  // 减去末尾的空行
  const textLength = text.trim().length;
  contentLength.value = textLength;
  if (source === 'user' && textLength >= props.maxLength) {
    // 修正：限制输入长度应该在获取长度之后
    quill.value.deleteText(props.maxLength, text.length - 1); // text.length - 1 是纯文本长度（包含换行符）
    contentLength.value = props.maxLength;
  } else {
    // 正常更新长度
    contentLength.value = textLength;
  }

  // 正常更新
  const html = quill.value.root.innerHTML;
  emits('updateCallback', html)
}

// 监听图片上传 (逻辑保持不变)
const handleImageUpload = async (imageDataUrl, type, imageData) => {
  try {
    await nextTick()
    const file = imageData.toFile()
    await uploadAndInsertImage(file)
  } catch (e) {
    console.error("Image drop/paste failed:", e)
  }
}

// 监听图片按钮点击 (逻辑保持不变)
const handleImageClick = () => {
  // 创建文件选择输入框
  const input = document.createElement('input');
  input.type = 'file';
  input.accept = 'image/*';
  input.style.display = 'none';

  // 文件选择后的处理
  input.onchange = async (e) => {
    const file = e.target.files[0];
    if (file) {
      await uploadAndInsertImage(file);
    }
    // 移除 input 元素以保持 DOM 整洁
    document.body.removeChild(input);
  };

  // 触发文件选择对话框
  document.body.appendChild(input);
  input.click();
}

// 上传并插入图片的通用函数 (逻辑保持不变)
const uploadAndInsertImage = async (file) => {
  if (!quill.value) return;

  try {
    let insertIndex = 0;
    try {
      const selection = quill.value.getSelection(true);
      insertIndex = selection ? selection.index : quill.value.getLength();
    } catch {
      insertIndex = quill.value.getLength();
    }

    // 上传文件
    const result = await fileAPI.upload(file);
    const imageUrl = fileAPI.getURL(result.file_id, result.file_hash);

    // 插入图片
    quill.value.insertEmbed(insertIndex, 'image', imageUrl);
    quill.value.insertText(insertIndex + 1, ' ');
    quill.value.setSelection(insertIndex + 2);

  } catch (error) {
    console.error('Image upload failed:', error);
    // 使用 console.error 替代 alert
    console.error('图片上传失败，请重试');
  }
}


// 监听视频按钮点击 (逻辑保持不变)
const handleVideoClick = () => {
  // 创建文件选择输入框
  const input = document.createElement('input');
  input.type = 'file';
  input.accept = 'video/*';
  input.style.display = 'none';

  // 文件选择后的处理
  input.onchange = async (e) => {
    const file = e.target.files[0];
    if (file) {
      await uploadAndInsertVideo(file);
    }
    // 移除 input 元素以保持 DOM 整洁
    document.body.removeChild(input);
  };

  // 触发文件选择对话框
  document.body.appendChild(input);
  input.click();
}

// 上传并插入视频的函数
const uploadAndInsertVideo = async (file) => {
  if (!quill.value) return;

  try {
    let insertIndex = 0;
    try {
      const selection = quill.value.getSelection(true);
      insertIndex = selection ? selection.index : quill.value.getLength();
    } catch {
      insertIndex = quill.value.getLength();
    }

    // 上传文件
    const result = await fileAPI.upload(file);
    const videoUrl = fileAPI.getURL(result.file_id, result.file_hash);

    // 使用 Quill 的 insertEmbed 方法插入视频 URL
    quill.value.insertEmbed(insertIndex, 'video', videoUrl);

    // 移动光标到嵌入元素之后
    quill.value.insertText(insertIndex + 1, ' ');
    quill.value.setSelection(insertIndex + 2);

  } catch (error) {
    console.error('Video upload failed:', error);
    // 使用 console.error 替代 alert
    console.error('视频上传失败，请重试');
  }
}
onMounted(async () => {
  if (!editorRef.value) return
  //先初始化
  await init()
  enableImageDrag()
});

onBeforeUnmount(() => {
  // 在组件卸载前销毁 Quill 实例，防止内存泄漏
  if (quill.value) {
    quill.value = null;
  }
});
</script>

<template>
  <div class="quill-container">
    <div class="quill-editor" ref="editorRef"></div>
    <div class="quill-editor-count">
      <span :style="{color: contentLength > props.maxLength ? 'red':''}">
        {{ contentLength }}
      </span> / <span>{{ props.maxLength }}</span>
    </div>
  </div>
</template>

<style scoped>
.quill-container {
  width: 100%;
  height: auto;
  min-height: 200px;
}

.quill-editor {
  min-height: 200px;
}

/* 确保视频在编辑器内能正确显示宽度 */
:deep(.ql-editor video) {
  display: block!important;
  max-width: 100%;
  height: auto;
  margin: 10px 0;
}

:deep(.ql-toolbar.ql-snow) {
  border-color: rgb(224, 224, 230);
  border-radius: 3px 3px 0 0;
}

:deep(.ql-container.ql-snow) {
  border-color: rgb(224, 224, 230);
  border-bottom: none;
}

.quill-editor-count {
  border: 1px solid rgb(224, 224, 230);
  border-top: none;
  border-radius: 0 0 3px 3px;
  text-align: right;
  padding: 0 16px 8px 16px;
  font-size: 14px;
  line-height: 24px;
  color: var(--font-color-black3);
}

</style>
