<!--
User: xuqing
Date: 01:27
Email: 544730126@qq.com
Blog: https://blog.fenglide.com.cn/
Project: web
Action:
 -->

<script setup>
import {ref, onMounted, onBeforeUnmount, watch, defineProps} from 'vue';
import {useEditor, EditorContent} from '@tiptap/vue-3';
import StarterKit from '@tiptap/starter-kit';
import Image from '@tiptap/extension-image';
import Gapcursor from '@tiptap/extension-gapcursor';
import TextAlign from '@tiptap/extension-text-align';
import Underline from '@tiptap/extension-underline'; // Added: Underline
import Link from '@tiptap/extension-link'; // Added: Link
import Heading from '@tiptap/extension-heading'; // Added: Heading
import {Node, mergeAttributes, Extension} from '@tiptap/core'; // Updated: Added Extension
import Placeholder from '@tiptap/extension-placeholder'; // Import Placeholder
import SearchUserModal from "@/components/user/SearchUserModal.vue"
import CharacterCount from '@tiptap/extension-character-count'

// Assuming fileAPI is correctly imported
import {fileAPI} from "@/api/modules/file.js";

// --- Custom Video Node Definition ---
const CustomVideo = Node.create({
  name: 'customVideo',
  group: 'block',
  content: '', // Explicitly specify that leaf nodes contain no content
  selectable: true,
  draggable: true, // Allow dragging
  atom: true, // Treat as an atom block

  addAttributes() {
    return {
      src: {
        default: null,
      },
      controls: {
        default: true,
      },
      class: {
        default: 'tiptap-draggable-video',
      },
    };
  },

  parseHTML() {
    return [
      {
        tag: 'video',
        getAttrs: (node) => {
          if (node.hasAttribute('src')) {
            return {
              src: node.getAttribute('src'),
            };
          }
          return false;
        },
      },
    ];
  },

  renderHTML({HTMLAttributes}) {
    return ['video', mergeAttributes(HTMLAttributes)]; // Removed content hole '0'
  },
});
// -------------------------------------

// --- At Key Handler Extension (Added) ---
const AtKeyHandler = Extension.create({
  name: 'atKeyHandler',

  // Use addKeyboardShortcuts to listen for key events
  addKeyboardShortcuts() {
    return {
      // Listen for the @ symbol input.
      '@': ({editor}) => {
        // 把用户的搜索框拿出来
        showSearchUserModal.value = true;
        console.log('Detected @ symbol input!');
        // Return false to allow the @ symbol to be inserted normally,
        // which is standard behavior when opening a mention menu.
        return false;
      },
    }
  },
});
// -------------------------------------

const props = defineProps({
  content: {
    type: String,
    default: '',
  },
  maxLength: {
    type: Number,
    default: 1000,
  }
});

// Fixed: Replaced incorrect emits function call with the correct defineEmits compiler macro
const emits = defineEmits(['update:content']);

// Added State: for custom link input
const linkUrl = ref('');
const showLinkInput = ref(false);

// 添加上传状态管理
const uploadingMedia = ref(new Map());


// --- Iframe (Video Embed) Node Definition ---
const Iframe = Node.create({
  name: 'iframe',
  group: 'block',
  selectable: true,
  draggable: true,
  atom: true, // 作为原子节点，不让用户在里面打字

  addAttributes() {
    return {
      src: {
        default: null,
      },
      frameborder: {
        default: 0,
      },
      allowfullscreen: {
        default: 'true',
      },
      // 可以根据需要添加 width, height
    };
  },

  parseHTML() {
    return [
      {
        tag: 'iframe',
        getAttrs: (node) => ({
          src: node.getAttribute('src'),
        }),
      },
    ];
  },

  renderHTML({HTMLAttributes}) {
    return [
      'div',
      {class: 'video-embed-wrapper'},
      ['iframe', mergeAttributes(HTMLAttributes, {width: '100%', height: '450px'})]
    ];
  },
});

// --- 嵌入视频代码的相关状态 ---
const embedCode = ref('');
const showEmbedInput = ref(false);

const handleEmbedClick = () => {
  showEmbedInput.value = !showEmbedInput.value;
  showLinkInput.value = false; // 关闭链接输入框
};

const setEmbedCode = () => {
  if (!editor.value || !embedCode.value) return;

  let url = embedCode.value.trim();

  // 🚀 核心逻辑：如果是复杂的 <iframe> 标签，提取其 src
  if (url.includes('<iframe')) {
    const match = url.match(/src=["']?([^"'\s>]+)["']?/);
    if (match && match[1]) {
      url = match[1];
    }
  }

  // 插入节点
  editor.value.chain().focus().insertContent({
    type: 'iframe',
    attrs: {
      src: url,
    },
  }).run();

  // 清空并关闭
  embedCode.value = '';
  showEmbedInput.value = false;
};

// Updated: Link click logic now toggles custom input field
const handleLinkClick = () => {
  if (!editor.value) return;

  const isActive = editor.value.isActive('link');

  // If active link, prefill URL and show input
  if (isActive) {
    linkUrl.value = editor.value.getAttributes('link').href || '';
  } else {
    // Otherwise clear URL
    linkUrl.value = '';
  }

  // Toggle input visibility
  showLinkInput.value = !showLinkInput.value;

  // Ensure input receives focus when displayed (Vue renders on next tick)
  if (showLinkInput.value) {
    // Can consider using nextTick to ensure element is rendered and focused
  }
};

// Added: Logic to set the link (used by custom input)
const setLink = () => {
  if (!editor.value) return;

  const href = linkUrl.value.trim();

  if (href === '') {
    // Clear link
    editor.value.chain().focus().extendMarkRange('link').unsetLink().run();
  } else {
    // Set link
    editor.value.chain().focus().extendMarkRange('link').setLink({href}).run();
  }

  // Hide input and clear value
  showLinkInput.value = false;
  linkUrl.value = '';
};

// Added: Logic to cancel link input
const cancelLinkInput = () => {
  showLinkInput.value = false;
  linkUrl.value = '';
};


// Use Tiptap's useEditor hook
const editor = useEditor({
  content: props.content,
  extensions: [
    StarterKit.configure({
      heading: false, // Disable default heading from StarterKit, use custom configuration
    }),
    Heading.configure({
      levels: [1, 2, 3], // Enable H1, H2, H3 tags
    }),
    Underline, // Register underline
    Link.configure({
      openOnClick: true,
      HTMLAttributes: {
        target: '_blank', // Default to opening link in new tab
        rel: 'noopener noreferrer',
      },
    }), // Register link
    Gapcursor,
    TextAlign.configure({
      types: ['heading', 'paragraph'],
      alignments: ['left', 'center', 'right', 'justify'], // Add alignment options
      defaultAlignment: 'left',
    }),
    // Configure Image extension to support dragging and resizing
    Image.configure({
      inline: false, // Make image a block element for easier dragging
      allowBase64: false,
      HTMLAttributes: {
        draggable: true,
        class: 'tiptap-draggable-image',
      },
    }),
    CustomVideo, // Register custom Video node
    Iframe,
    AtKeyHandler, // Register @ symbol listener extension
    // FIXED: Re-added the Placeholder configuration
    Placeholder.configure({
      placeholder: 'Pleases input...',
      emptyNodeClass: 'is-editor-empty',
    }),
    CharacterCount.configure({limit: props.maxLength})
  ],
  editorProps: {
    attributes: {
      'data-drag-handle': '',
    },
  },
  onUpdate: ({editor}) => {
    emits('update:content', editor.getHTML());
  },
});

// Image upload logic (unchanged)
const handleImageClick = () => {
  const input = document.createElement('input');
  input.type = 'file';
  input.accept = 'image/*,.webp';
  input.style.display = 'none';

  input.onchange = async (e) => {
    const file = e.target.files[0];
    if (file) {
      // 生成唯一ID用于跟踪上传状态
      const uploadId = Date.now() + Math.random();
      uploadingMedia.value.set(uploadId, {type: 'image', progress: 0});

      await uploadAndInsertImage(file, uploadId);
    }
    document.body.removeChild(input);
  };

  document.body.appendChild(input);
  input.click();
};

const uploadAndInsertImage = async (file, uploadId) => {
  if (!editor.value) {
    uploadingMedia.value.delete(uploadId);
    return;
  }

  try {

    // 模拟进度更新
    const interval = setInterval(() => {
      const current = uploadingMedia.value.get(uploadId);
      if (current && current.progress < 90) {
        uploadingMedia.value.set(uploadId, {
          ...current,
          progress: current.progress + 10
        });
      }
    }, 200);

    const result = await fileAPI.upload(file);
    clearInterval(interval);
    // 设置100%进度
    uploadingMedia.value.set(uploadId, {
      type: 'image',
      progress: 100
    });

    const imageUrl = fileAPI.getURL(result.file_id, result.file_hash);

    editor.value.chain().focus().setImage({src: imageUrl}).run();

    // 延迟移除加载状态
    console.log("Image inserted successfully, try clicking and dragging it now.");

  } catch (error) {
    console.error('Image upload failed:', error);
  } finally {
    uploadingMedia.value.delete(uploadId);
  }
};

// --- Video upload logic (unchanged) ---
const handleVideoClick = () => {
  const input = document.createElement('input');
  input.type = 'file';
  input.accept = 'video/*';
  input.style.display = 'none';

  input.onchange = async (e) => {
    const file = e.target.files[0];
    if (file) {
      // 生成唯一ID用于跟踪上传状态
      const uploadId = Date.now() + Math.random();
      uploadingMedia.value.set(uploadId, {type: 'video', progress: 0});

      await uploadAndInsertVideo(file, uploadId);
    }
    document.body.removeChild(input);
  };

  document.body.appendChild(input);
  input.click();
};

const uploadAndInsertVideo = async (file, uploadId) => {
  if (!editor.value) {
    uploadingMedia.value.delete(uploadId);
    return;
  }

  try {
    // 模拟进度更新
    const interval = setInterval(() => {
      const current = uploadingMedia.value.get(uploadId);
      if (current && current.progress < 90) {
        uploadingMedia.value.set(uploadId, {
          ...current,
          progress: current.progress + 10
        });
      }
    }, 200);

    const result = await fileAPI.upload(file);
    clearInterval(interval);

    // 设置100%进度
    uploadingMedia.value.set(uploadId, {
      type: 'video',
      progress: 100
    });

    const videoUrl = fileAPI.getURL(result.file_id, result.file_hash);

    // Insert custom Video node
    editor.value.chain().focus().insertContent({
      type: 'customVideo',
      attrs: {
        src: videoUrl,
      },
    }).run();
    console.log("Video inserted successfully, try clicking and dragging it now.");

  } catch (error) {
    console.error('Video upload failed:', error);
  } finally {
    uploadingMedia.value.delete(uploadId);
  }
};
// -------------------------------------


onBeforeUnmount(() => {
  if (editor.value) {
    editor.value.destroy();
  }
});

watch(() => props.content, (newContent) => {
  if (editor.value && editor.value.getHTML() !== newContent) {
    editor.value.commands.setContent(newContent, false);
  }
});

defineExpose({
  getHTML: () => editor.value?.getHTML(),
  getJSON: () => editor.value?.getJSON(),
});

const showSearchUserModal = ref(false);

const handleSelectUserCallback = (user) => {
  const str = `<a href="/info/${user.user_id}">@${user.username}</a>`
  //将str插入到光标处
  editor.value.chain().insertContent(str).run();
  showSearchUserModal.value = false; // Add this line to close the modal after selection
}

</script>

<template>
  <div class="tiptap-wrapper">
    <!-- Toolbar: Functionality closer to Quill -->
    <div v-if="editor" class="toolbar-container">
      <div class="toolbar">
        <!-- Block Formatting -->
        <button @click="editor.chain().focus().toggleHeading({ level: 2 }).run()"
                :class="{ 'is-active': editor.isActive('heading', { level: 2 }) }" title="Heading 2">
          H2
        </button>

        <!-- Text Styles -->
        <button @click="editor.chain().focus().toggleBold().run()" :class="{ 'is-active': editor.isActive('bold') }"
                title="Bold">
          <i class="fas fa-bold"></i>
        </button>
        <button @click="editor.chain().focus().toggleItalic().run()" :class="{ 'is-active': editor.isActive('italic') }"
                title="Italic">
          <i class="fas fa-italic"></i>
        </button>
        <button @click="editor.chain().focus().toggleUnderline().run()"
                :class="{ 'is-active': editor.isActive('underline') }" title="Underline">
          <i class="fas fa-underline"></i>
        </button>
        <button @click="editor.chain().focus().toggleStrike().run()" :class="{ 'is-active': editor.isActive('strike') }"
                title="Strikethrough">
          <i class="fas fa-strikethrough"></i>
        </button>

        <!-- Link -->
        <button @click="handleLinkClick" :class="{ 'is-active': editor.isActive('link') || showLinkInput }"
                title="Link">
          <i class="fas fa-link"></i>
        </button>

        <!-- Lists -->
        <button @click="editor.chain().focus().toggleBulletList().run()"
                :class="{ 'is-active': editor.isActive('bulletList') }" title="Bullet List">
          <i class="fas fa-list-ul"></i>
        </button>
        <button @click="editor.chain().focus().toggleOrderedList().run()"
                :class="{ 'is-active': editor.isActive('orderedList') }" title="Ordered List">
          <i class="fas fa-list-ol"></i>
        </button>

        <!-- Alignment -->
        <button @click="editor.chain().focus().setTextAlign('left').run()"
                :class="{ 'is-active': editor.isActive({ textAlign: 'left' }) }" title="Align Left">
          <i class="fas fa-align-left"></i>
        </button>
        <button @click="editor.chain().focus().setTextAlign('center').run()"
                :class="{ 'is-active': editor.isActive({ textAlign: 'center' }) }" title="Align Center">
          <i class="fas fa-align-center"></i>
        </button>
        <button @click="editor.chain().focus().setTextAlign('right').run()"
                :class="{ 'is-active': editor.isActive({ textAlign: 'right' }) }" title="Align Right">
          <i class="fas fa-align-right"></i>
        </button>

        <!-- Media -->
        <button @click="handleImageClick" title="Insert Image (Draggable)">
          <i class="fas fa-image"></i>
        </button>

        <!-- Added: Video Upload -->
        <button @click="handleVideoClick" title="Insert Video (Draggable)">
          <i class="fas fa-video"></i>
        </button>

        <!-- Clear Formatting -->
        <button @click="editor.chain().focus().clearNodes().unsetAllMarks().run()" title="Clear Format">
          <i class="fas fa-eraser"></i>
        </button>

        <!-- Undo/Redo -->
        <button @click="editor.chain().focus().undo().run()" :disabled="!editor.can().undo()" title="Undo">
          <i class="fas fa-undo"></i>
        </button>
        <button @click="editor.chain().focus().redo().run()" :disabled="!editor.can().redo()" title="Redo">
          <i class="fas fa-redo"></i>
        </button>

        <button @click="handleEmbedClick" :class="{ 'is-active': showEmbedInput }" title="Embed Video Code">
          <i class="fas fa-code"></i>
        </button>
      </div>

      <!-- Added: Custom Link Input Field -->
      <div v-if="showLinkInput" class="custom-link-input-bar">
        <div class="custom-link-input">
          <input
              v-model="linkUrl"
              placeholder="Enter URL"
              @keyup.enter="setLink"
              autofocus
          />
          <button @click="setLink" title="Apply Link">
            <i class="fas fa-check"></i>
          </button>
          <button @click="cancelLinkInput" title="Cancel">
            <i class="fas fa-times"></i>
          </button>
        </div>
      </div>
    </div>

    <div v-if="showEmbedInput" class="custom-link-input-bar">
      <div class="custom-link-input">
        <input
            v-model="embedCode"
            placeholder="Paste <iframe> code or URL here"
            @keyup.enter="setEmbedCode"
            autofocus
        />
        <button @click="setEmbedCode" title="Apply Embed">
          <i class="fas fa-check"></i>
        </button>
        <button @click="showEmbedInput = false" title="Cancel">
          <i class="fas fa-times"></i>
        </button>
      </div>
    </div>

    <!-- Editor Content Area -->
    <div class="editor-content-container">
      <!-- 上传中的媒体文件加载指示器 -->
      <div
          v-for="[id, media] in Array.from(uploadingMedia)"
          :key="id"
          class="media-upload-placeholder"
      >
        <div class="upload-loading-box">
          <div class="spinner"></div>
          <p>Loading... {{ media.progress }}%</p>
        </div>
      </div>
      <editor-content :editor="editor"/>
    </div>
    <!-- 显示字符数量 -->
    <div class="character-count" v-if="editor && editor.storage"> {{
        editor.storage.characterCount.characters()
      }}/{{ props.maxLength }}
    </div>
  </div>
  <!-- Import Font Awesome for icons -->
  <link rel="stylesheet" href="https://cdnjs.cloudflare.com/ajax/libs/font-awesome/5.15.4/css/all.min.css"/>

  <SearchUserModal :showModalStatus="showSearchUserModal" @close="showSearchUserModal=false"
                   @clickCallback="handleSelectUserCallback"/>
</template>

<style scoped>
.tiptap-wrapper {
  border: 1px solid #ccc;
  border-radius: 4px;
  display: flex;
  flex-direction: column;
  width: 100%;
  background: #fff;
}

.toolbar-container {
  border-top: 1px solid #ccc;
  border-bottom: 1px solid #ccc;
  position: sticky; /* 核心属性：粘性定位 */
  top: 0; /* 距离顶部为 0 时固定 */
  z-index: 100; /* 确保悬浮在编辑内容之上 */
  background: #fff; /* 必须设置背景色，否则滚动时下方文字会透出来 */
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.05); /* 可选：增加一点投影，更有浮动感 */
}

.toolbar {
  padding: 8px;
  display: flex;
  flex-wrap: wrap;
  gap: 4px;
}

.toolbar button {
  padding: 6px 10px;
  background: #fff;
  border: 1px solid #ddd;
  border-radius: 3px;
  cursor: pointer;
  transition: background-color 0.2s;
  line-height: 1;
}

.toolbar button:hover:not(:disabled) {
  background-color: #f0f0f0;
}

.toolbar button.is-active {
  background-color: #d1d1d1;
}

.toolbar button:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/* Added Style: Custom Link Input Bar */
.custom-link-input-bar {
  padding: 8px;
  background-color: #f5f5f5;
  border-top: 1px solid #e0e0e0;
  /* 如果希望输入框也一起悬浮，它已经在 toolbar-container 内部，会自动跟随 */
}

.custom-link-input {
  display: flex;
  gap: 4px;
  align-items: center;
  max-width: 400px;
  margin: 0 auto;
}

.custom-link-input input {
  padding: 6px 10px;
  border: 1px solid #ddd;
  border-radius: 4px;
  flex-grow: 1;
  font-size: 0.9em;
  outline: none;
  transition: border-color 0.2s;
}

.custom-link-input input:focus {
  border-color: #68CEF9;
}

.custom-link-input button {
  padding: 6px 10px;
  border: none;
  border-radius: 4px;
  background-color: #ddd;
  cursor: pointer;
}

/* ---------------------------------- */


.editor-content-container {
  min-height: 250px;
  padding: 16px;
  position: relative;
}


/* 媒体上传占位符 */
.media-upload-placeholder {
  position: relative;
  display: block;
  margin: 10px 0;
}

.media-upload-placeholder .upload-loading-box {
  background: #f5f5f5;
  border: 1px dashed #ddd;
  border-radius: 4px;
  padding: 20px;
  text-align: center;
  min-height: 100px;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
}

.spinner {
  border: 3px solid #f3f3f3;
  border-top: 3px solid #68CEF9;
  border-radius: 50%;
  width: 24px;
  height: 24px;
  animation: spin 1s linear infinite;
  margin-bottom: 10px;
}

@keyframes spin {
  0% {
    transform: rotate(0deg);
  }
  100% {
    transform: rotate(360deg);
  }
}

/* Tiptap Generated Editor Content */
:deep(.tiptap) {
  outline: none;
  min-height: 220px; /* Ensure minimum editing height */
}

/*
 * Placeholder Style
 * The Placeholder extension adds the 'is-editor-empty' class to the first empty paragraph when content is empty.
 */
:deep(.tiptap p.is-editor-empty:first-child::before) {
  content: attr(data-placeholder);
  float: left;
  color: #adb5bd; /* Light gray color */
  pointer-events: none;
  height: 0;
  font-style: italic;
}


/* Image Styles: Set as block, allow resizing, ensure selectable */
:deep(img.tiptap-draggable-image) {
  display: block;
  max-width: 100%;
  height: auto;
  cursor: pointer;
  margin: 10px 0;
}

/* **Added: Video Styles** */
:deep(video.tiptap-draggable-video) {
  display: block;
  max-width: 100%;
  height: auto;
  cursor: pointer;
  margin: 10px 0;
  border-radius: 4px; /* Add slight border radius */
}


/* **Core CSS for Drag Functionality** */
/* Ensure selected draggable blocks have a border hint */
:deep(.ProseMirror img.ProseMirror-selectednode),
:deep(.ProseMirror video.ProseMirror-selectednode) {
  outline: 3px solid #68CEF9;
}

/* Ensure alignment styles are effective */
:deep(.ProseMirror .text-align-left) {
  text-align: left;
}

:deep(.ProseMirror .text-align-center) {
  text-align: center;
}

:deep(.ProseMirror .text-align-right) {
  text-align: right;
}

:deep(.ProseMirror .text-align-justify) {
  text-align: justify;
}

/* Adjust heading style to be closer to Quill's default style */
:deep(.ProseMirror h2) {
  font-size: 1.5em;
  font-weight: bold;
  margin: 1em 0 0.5em 0;
}

:deep(.ProseMirror) p:first-child,
:deep(.ProseMirror) h2:first-child,
:deep(.ProseMirror) img:first-child,
:deep(.ProseMirror) video:first-child {
  margin-top: 0;
}

.character-count {
  font-family: var(--font-family-btn), serif;
  text-align: right;
  margin-right: 10px;
  color: #ECECEC;
}

/* 视频嵌入包装器 */
:deep(.video-embed-wrapper) {
  position: relative;
  width: 100%;
  margin: 20px 0;
  background: #000;
  border-radius: 8px;
  overflow: hidden;
}

:deep(.video-embed-wrapper iframe) {
  border: none;
  display: block;
}

/* 选中状态的边框 */
:deep(.ProseMirror .video-embed-wrapper.ProseMirror-selectednode) {
  outline: 3px solid #68CEF9;
}
</style>

