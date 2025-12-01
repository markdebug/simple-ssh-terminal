<template>
  <div
    class="file-manager"
    :class="{ compact: compact }"
    @contextmenu.prevent="showContextMenu($event, null)"
  >
    <div class="toolbar">
      <div class="path-bar">
        <button @click="loadFiles('/')" class="nav-btn" title="Root Directory">
          /
        </button>
        <button @click="goUp" class="nav-btn" title="Up">⬆</button>
        <input
          v-model="inputPath"
          @keyup.enter="loadFiles(inputPath)"
          class="path-input"
          placeholder="/path/to/dir"
        />
        <button @click="loadFiles(inputPath)" class="nav-btn" title="Go">
          ➜
        </button>

        <!-- Upload Button -->
        <button
          @click="triggerUpload"
          class="nav-btn action-btn"
          title="Upload File"
        >
          ⬆ Upload
        </button>
        <input
          type="file"
          ref="fileInput"
          style="display: none"
          @change="handleUpload"
        />
      </div>
    </div>
    <div class="file-list-container">
      <div class="file-header" v-if="!compact">
        <span>Name</span>
        <span>Size</span>
        <span>Modified</span>
      </div>
      <div v-if="loading" class="loading">
        <div class="spinner"></div>
        Loading...
      </div>
      <div v-else class="file-list">
        <div
          v-for="f in files"
          :key="f.name"
          class="file-row"
          @dblclick="handleDblClick(f)"
          @contextmenu.stop.prevent="showContextMenu($event, f)"
          :class="{ selected: selectedFile?.name === f.name }"
          @click="selectedFile = f"
          :title="f.name"
        >
          <span class="name">
            <span class="icon">{{ f.is_dir ? "📁" : "📄" }}</span>
            <span class="text">{{ f.name }}</span>
          </span>
          <span class="size" v-if="!compact">
            {{ f.is_dir ? "" : formatSize(f.size) }}
          </span>
          <span class="date" v-if="!compact">{{ f.mod_time }}</span>
        </div>
      </div>
    </div>

    <!-- Context Menu -->
    <div
      v-if="contextMenu.visible"
      class="context-menu"
      :style="{ top: contextMenu.y + 'px', left: contextMenu.x + 'px' }"
    >
      <div
        v-if="!contextMenu.file"
        class="menu-item"
        @click="promptCreate('folder')"
      >
        New Folder
      </div>
      <div
        v-if="!contextMenu.file"
        class="menu-item"
        @click="promptCreate('file')"
      >
        New File
      </div>
      <div
        v-if="!contextMenu.file"
        class="menu-item"
        @click="loadFiles(currentPath)"
      >
        Refresh
      </div>

      <div
        v-if="contextMenu.file"
        class="menu-item"
        @click="downloadFile(contextMenu.file)"
      >
        Download
      </div>
      <div
        v-if="contextMenu.file && !contextMenu.file.is_dir"
        class="menu-item"
        @click="editFile(contextMenu.file)"
      >
        Edit
      </div>
      <div
        v-if="contextMenu.file"
        class="menu-item delete"
        @click="deleteItem(contextMenu.file)"
      >
        Delete
      </div>
    </div>

    <!-- Editor Modal -->
    <div v-if="showEditor" class="modal-overlay">
      <div class="modal editor-modal">
        <div class="editor-header">
          <h3>Editing: {{ editorFile.name }}</h3>
          <span class="lang-badge">{{ currentLanguage }}</span>
        </div>
        <div class="editor-container">
          <VueMonacoEditor
            v-model:value="editorContent"
            :language="currentLanguage"
            theme="vs-dark"
            :options="{
              automaticLayout: true,
              minimap: { enabled: false },
              fontSize: 14,
              scrollBeyondLastLine: false,
            }"
          />
        </div>
        <div class="actions">
          <button @click="saveFileContent">Save</button>
          <button @click="showEditor = false">Cancel</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount, computed } from "vue";
import { VueMonacoEditor } from "@guolao/vue-monaco-editor";

const props = defineProps({
  sessionId: String,
  compact: { type: Boolean, default: false },
});

const files = ref([]);
const currentPath = ref(".");
const inputPath = ref("."); // New state for input field
const loading = ref(false);
const fileInput = ref(null);
const selectedFile = ref(null);
const contextMenu = ref({ visible: false, x: 0, y: 0, file: null });
const showEditor = ref(false);
const editorFile = ref(null);
const editorContent = ref("");

const currentLanguage = computed(() => {
  if (!editorFile.value) return "plaintext";
  const ext = editorFile.value.name.split(".").pop().toLowerCase();
  const map = {
    js: "javascript",
    ts: "typescript",
    py: "python",
    go: "go",
    html: "html",
    css: "css",
    json: "json",
    md: "markdown",
    vue: "html",
    sh: "shell",
    yaml: "yaml",
    yml: "yaml",
    xml: "xml",
    sql: "sql",
    java: "java",
    c: "c",
    cpp: "cpp",
    dockerfile: "dockerfile",
    ini: "ini",
    conf: "ini",
    txt: "plaintext",
    log: "plaintext",
  };
  return map[ext] || "plaintext";
});

const loadFiles = async (path) => {
  loading.value = true;
  try {
    const res = await fetch(
      `http://localhost:8080/api/sessions/${
        props.sessionId
      }/files?path=${encodeURIComponent(path)}`
    );
    const data = await res.json();
    files.value = data.files.sort((a, b) => {
      if (a.is_dir === b.is_dir) return a.name.localeCompare(b.name);
      return a.is_dir ? -1 : 1;
    });
    currentPath.value = data.current_path;
    inputPath.value = data.current_path; // Sync input with actual path
  } catch (e) {
    console.error(e);
  } finally {
    loading.value = false;
  }
};

const goUp = () => {
  const parent = files.value.find((f) => f.name === "..");
  if (parent) loadFiles(parent.path);
  else {
    // Fallback if ".." is not in list (e.g. root)
    const parts = currentPath.value.split("/").filter((p) => p);
    parts.pop();
    loadFiles("/" + parts.join("/"));
  }
};

const handleDblClick = (f) => {
  if (f.is_dir) {
    loadFiles(f.path);
  }
};

const formatSize = (bytes) => {
  if (bytes === 0) return "0 B";
  const k = 1024;
  const sizes = ["B", "KB", "MB", "GB"];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + " " + sizes[i];
};

const showContextMenu = (event, file) => {
  contextMenu.value = {
    visible: true,
    x: event.clientX,
    y: event.clientY,
    file: file,
  };
};

const hideContextMenu = () => {
  contextMenu.value.visible = false;
};

const promptCreate = async (type) => {
  const name = prompt(`Enter name for new ${type}:`);
  if (!name) return;

  const endpoint = type === "folder" ? "mkdir" : "create";
  const path =
    currentPath.value === "/" ? "/" + name : currentPath.value + "/" + name;

  try {
    await fetch(
      `http://localhost:8080/api/sessions/${
        props.sessionId
      }/${endpoint}?path=${encodeURIComponent(path)}`,
      { method: "POST" }
    );
    loadFiles(currentPath.value);
  } catch (e) {
    alert("Error: " + e);
  }
  hideContextMenu();
};

const deleteItem = async (f) => {
  if (!confirm(`Delete ${f.name}?`)) return;
  try {
    await fetch(
      `http://localhost:8080/api/sessions/${
        props.sessionId
      }/delete?path=${encodeURIComponent(f.path)}`,
      { method: "DELETE" }
    );
    loadFiles(currentPath.value);
  } catch (e) {
    alert("Error: " + e);
  }
  hideContextMenu();
};

const editFile = async (f) => {
  hideContextMenu();
  try {
    const res = await fetch(
      `http://localhost:8080/api/sessions/${
        props.sessionId
      }/content?path=${encodeURIComponent(f.path)}`
    );
    const data = await res.json();
    editorContent.value = data.content;
    editorFile.value = f;
    showEditor.value = true;
  } catch (e) {
    alert("Error reading file: " + e);
  }
};

const saveFileContent = async () => {
  try {
    await fetch(
      `http://localhost:8080/api/sessions/${
        props.sessionId
      }/content?path=${encodeURIComponent(editorFile.value.path)}`,
      {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ content: editorContent.value }),
      }
    );
    showEditor.value = false;
  } catch (e) {
    alert("Error saving file: " + e);
  }
};

const triggerUpload = () => {
  fileInput.value.click();
};

const handleUpload = async (event) => {
  const file = event.target.files[0];
  if (!file) return;

  const formData = new FormData();
  formData.append("file", file);

  loading.value = true;
  try {
    const res = await fetch(
      `http://localhost:8080/api/sessions/${
        props.sessionId
      }/upload?path=${encodeURIComponent(currentPath.value)}`,
      {
        method: "POST",
        body: formData,
      }
    );
    if (!res.ok) throw new Error("Upload failed");
    await loadFiles(currentPath.value); // Refresh list
  } catch (e) {
    alert("Upload error: " + e.message);
  } finally {
    loading.value = false;
    event.target.value = ""; // Reset input
  }
};

const downloadFile = (f) => {
  hideContextMenu();
  const url = `http://localhost:8080/api/sessions/${
    props.sessionId
  }/download?path=${encodeURIComponent(f.path)}`;
  // Create a temporary link to trigger download
  const link = document.createElement("a");
  link.href = url;
  link.download = f.name;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
};

onMounted(() => {
  loadFiles(".");
  window.addEventListener("click", hideContextMenu);
});

onBeforeUnmount(() => {
  window.removeEventListener("click", hideContextMenu);
});
</script>

<style scoped>
.file-manager {
  display: flex;
  flex-direction: column;
  height: 100%;
  color: #ccc;
  font-size: 13px;
}
.toolbar {
  padding: 5px;
  background: #333;
  border-bottom: 1px solid #444;
}
.path-bar {
  display: flex;
  gap: 5px;
}
.path-input {
  flex: 1;
  background: #1e1e1e;
  border: 1px solid #444;
  color: #ddd;
  padding: 2px 5px;
  border-radius: 2px;
  font-size: 12px;
}
.path-input:focus {
  border-color: #007acc;
  outline: none;
}
.nav-btn {
  background: #444;
  border: none;
  color: #fff;
  cursor: pointer;
  border-radius: 2px;
  width: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
}
.nav-btn:hover {
  background: #555;
}

.file-list-container {
  flex: 1;
  overflow-y: auto;
  background: #252526;
}
.file-header {
  display: grid;
  grid-template-columns: 3fr 1fr 1.5fr;
  padding: 5px 10px;
  background: #2d2d2d;
  font-weight: bold;
  border-bottom: 1px solid #333;
}
.file-list {
  display: flex;
  flex-direction: column;
}
.file-row {
  display: flex;
  padding: 4px 10px;
  cursor: pointer;
  border-bottom: 1px solid transparent;
  align-items: center;
}
.file-row:hover {
  background: #094771;
  color: #fff;
}

.name {
  flex: 1;
  display: flex;
  align-items: center;
  overflow: hidden;
  white-space: nowrap;
  text-overflow: ellipsis;
}
.icon {
  margin-right: 6px;
  font-size: 14px;
}
.text {
  overflow: hidden;
  text-overflow: ellipsis;
}

.action-btn {
  background: #007acc;
  width: auto;
  padding: 0 8px;
  margin-left: 5px;
}
.action-btn:hover {
  background: #0098ff;
}

.file-manager:not(.compact) .file-row {
  display: grid;
  grid-template-columns: 3fr 1fr 1.5fr;
}
.file-header {
  display: grid;
  grid-template-columns: 3fr 1fr 1.5fr;
  padding: 5px 10px;
  background: #2d2d2d;
  font-weight: bold;
  border-bottom: 1px solid #333;
}

.file-row.selected {
  background: #094771;
  color: #fff;
}

/* Context Menu */
.context-menu {
  position: fixed;
  background: #252526;
  border: 1px solid #454545;
  box-shadow: 2px 2px 5px rgba(0, 0, 0, 0.5);
  z-index: 1000;
  min-width: 150px;
}
.menu-item {
  padding: 8px 15px;
  cursor: pointer;
  color: #ccc;
}
.menu-item:hover {
  background: #094771;
  color: #fff;
}
.menu-item.delete:hover {
  background: #800000;
}

/* Editor Modal */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 2000;
}
.modal {
  background: #252526;
  padding: 20px;
  border-radius: 4px;
  border: 1px solid #444;
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.editor-modal {
  width: 80vw;
  height: 80vh;
  display: flex;
  flex-direction: column;
}
.editor-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
  border-bottom: 1px solid #333;
  padding-bottom: 10px;
}
.editor-header h3 {
  margin: 0;
}
.editor-container {
  flex: 1;
  border: 1px solid #333;
  overflow: hidden;
  margin-bottom: 10px;
}
.lang-badge {
  background: #007acc;
  padding: 2px 8px;
  border-radius: 3px;
  font-size: 12px;
  color: white;
  text-transform: uppercase;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
.actions button {
  padding: 6px 15px;
  cursor: pointer;
}
</style>
