<template>
  <div class="app-container">
    <div class="sidebar">
      <div class="header">
        <h3>Sessions</h3>
        <button
          @click="showAddModal = true"
          class="add-btn"
          title="New Session"
        >
          +
        </button>
      </div>
      <ul class="session-list">
        <li
          v-for="s in sessions"
          :key="s.id"
          @click="connect(s)"
          :class="{ active: currentSession?.id === s.id }"
        >
          <div class="session-icon">💻</div>
          <div class="session-info">
            <span class="name">{{ s.name }}</span>
            <span class="host">{{ s.username }}@{{ s.host }}</span>
          </div>
          <button
            @click.stop="deleteSession(s.id)"
            class="del-btn"
            title="Delete"
          >
            ×
          </button>
        </li>
      </ul>
    </div>

    <div class="main-content">
      <div v-if="!currentSession" class="placeholder">
        <div class="welcome-box">
          <h2>Welcome to TP-SSH</h2>
          <p>Select a session from the left sidebar to connect.</p>
        </div>
      </div>

      <div v-else class="session-workspace">
        <!-- MobaXterm-like Toolbar -->
        <div class="workspace-toolbar">
          <div class="tab-active">
            <span class="icon">⚡</span> {{ currentSession.name }} ({{
              currentSession.host
            }})
          </div>
          <div class="toolbar-actions">
            <button
              @click="showSftp = !showSftp"
              :class="{ active: showSftp }"
              title="Toggle SFTP Browser"
            >
              📂 SFTP
            </button>
            <button @click="showStatus = true" title="Server Status">
              📊 Status
            </button>
          </div>
        </div>

        <!-- Split View: SFTP + Terminal -->
        <div class="workspace-body">
          <div v-show="showSftp" class="sftp-panel">
            <FileManager :sessionId="currentSession.id" :compact="true" />
          </div>
          <div class="terminal-panel">
            <Terminal :key="currentSession.id" :sessionId="currentSession.id" />
          </div>
        </div>

        <!-- Status Modal -->
        <div
          v-if="showStatus"
          class="modal-overlay"
          @click.self="showStatus = false"
        >
          <div class="modal status-modal">
            <div class="modal-header">
              <h3>Server Status - {{ currentSession.name }}</h3>
              <button @click="showStatus = false" class="close-btn">×</button>
            </div>
            <div class="modal-body">
              <ServerStatus :sessionId="currentSession.id" />
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Add Session Modal -->
    <div v-if="showAddModal" class="modal-overlay">
      <div class="modal">
        <h3>New Connection</h3>
        <input v-model="newSession.name" placeholder="Name (e.g. Prod DB)" />
        <input v-model="newSession.host" placeholder="Host IP" />
        <input
          v-model.number="newSession.port"
          type="number"
          placeholder="Port"
        />
        <input v-model="newSession.username" placeholder="Username" />
        <input
          v-model="newSession.password"
          type="password"
          placeholder="Password"
        />
        <div class="actions">
          <button @click="saveSession">Save</button>
          <button @click="showAddModal = false">Cancel</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from "vue";
import Terminal from "./components/Terminal.vue";
import ServerStatus from "./components/ServerStatus.vue";
import FileManager from "./components/FileManager.vue";

const sessions = ref([]);
const currentSession = ref(null);
const showAddModal = ref(false);
const showSftp = ref(true); // Default open like MobaXterm
const showStatus = ref(false);
const newSession = ref({
  name: "",
  host: "",
  port: 22,
  username: "",
  password: "",
});

const API_URL = "http://localhost:8080/api/sessions";

const loadSessions = async () => {
  const res = await fetch(API_URL);
  sessions.value = await res.json();
};

const saveSession = async () => {
  await fetch(API_URL, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(newSession.value),
  });
  showAddModal.value = false;
  newSession.value = {
    name: "",
    host: "",
    port: 22,
    username: "",
    password: "",
  };
  loadSessions();
};

const deleteSession = async (id) => {
  if (!confirm("Delete this session?")) return;
  await fetch(`${API_URL}/${id}`, { method: "DELETE" });
  if (currentSession.value?.id === id) currentSession.value = null;
  loadSessions();
};

const connect = (s) => {
  if (currentSession.value?.id === s.id) {
    currentSession.value = null;
    setTimeout(() => {
      currentSession.value = s;
    }, 10);
    return;
  }
  currentSession.value = s;
  showSftp.value = true; // Reset SFTP view on new connection
};

onMounted(loadSessions);
</script>

<style scoped>
.app-container {
  display: flex;
  height: 100vh;
  font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
  background: #1e1e1e;
  color: #d4d4d4;
}

/* Sidebar */
.sidebar {
  width: 240px;
  background: #252526;
  border-right: 1px solid #333;
  display: flex;
  flex-direction: column;
}
.header {
  padding: 10px 15px;
  background: #333333;
  display: flex;
  justify-content: space-between;
  align-items: center;
  border-bottom: 1px solid #1e1e1e;
}
.header h3 {
  margin: 0;
  font-size: 14px;
  text-transform: uppercase;
  letter-spacing: 1px;
  color: #aaa;
}
.add-btn {
  background: #007acc;
  border: none;
  color: white;
  width: 24px;
  height: 24px;
  border-radius: 4px;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
}
.session-list {
  list-style: none;
  padding: 0;
  margin: 0;
  overflow-y: auto;
  flex: 1;
}
.session-list li {
  padding: 8px 15px;
  border-bottom: 1px solid #2d2d2d;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 10px;
  transition: background 0.2s;
}
.session-list li:hover {
  background: #2a2d2e;
}
.session-list li.active {
  background: #37373d;
  border-left: 3px solid #007acc;
}
.session-icon {
  font-size: 1.2em;
}
.session-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.name {
  font-weight: 600;
  font-size: 14px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.host {
  font-size: 11px;
  color: #888;
}
.del-btn {
  background: transparent;
  border: none;
  color: #666;
  cursor: pointer;
  font-size: 16px;
  padding: 0 5px;
}
.del-btn:hover {
  color: #ff5555;
}

/* Main Content */
.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: #1e1e1e;
  position: relative;
  overflow: hidden;
}
.placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 100%;
  color: #666;
}
.welcome-box {
  text-align: center;
}

/* Workspace */
.session-workspace {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.workspace-toolbar {
  height: 35px;
  background: #2d2d2d;
  border-bottom: 1px solid #333;
  display: flex;
  align-items: center;
  padding: 0 10px;
  justify-content: space-between;
}
.tab-active {
  background: #1e1e1e;
  padding: 5px 15px;
  border-radius: 5px 5px 0 0;
  border-top: 2px solid #007acc;
  font-size: 13px;
  display: flex;
  align-items: center;
  gap: 8px;
  height: 100%;
  margin-top: 4px;
}
.toolbar-actions {
  display: flex;
  gap: 10px;
}
.toolbar-actions button {
  background: transparent;
  border: 1px solid transparent;
  color: #ccc;
  cursor: pointer;
  padding: 4px 8px;
  border-radius: 3px;
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 5px;
}
.toolbar-actions button:hover {
  background: #3e3e42;
}
.toolbar-actions button.active {
  background: #3e3e42;
  border-color: #555;
  color: #fff;
}

.workspace-body {
  flex: 1;
  display: flex;
  overflow: hidden;
}
.sftp-panel {
  width: 280px;
  border-right: 1px solid #333;
  background: #252526;
  display: flex;
  flex-direction: column;
}
.terminal-panel {
  flex: 1;
  background: #000;
  position: relative;
}

/* Modals */
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.6);
  z-index: 1000;
  display: flex;
  justify-content: center;
  align-items: center;
}
.modal {
  background: #252526;
  padding: 20px;
  border-radius: 6px;
  width: 350px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.5);
  border: 1px solid #444;
  display: flex;
  flex-direction: column;
  gap: 15px;
}
.status-modal {
  width: 600px;
  max-width: 90vw;
  height: 500px;
  padding: 0;
}
.modal-header {
  padding: 15px;
  border-bottom: 1px solid #333;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: #2d2d2d;
  border-radius: 6px 6px 0 0;
}
.modal-header h3 {
  margin: 0;
  font-size: 16px;
}
.close-btn {
  background: none;
  border: none;
  color: #ccc;
  font-size: 20px;
  cursor: pointer;
}
.modal-body {
  flex: 1;
  overflow: hidden;
  padding: 0;
}
.modal input {
  background: #3c3c3c;
  border: 1px solid #555;
  color: white;
  padding: 8px;
  border-radius: 3px;
}
.modal input:focus {
  border-color: #007acc;
  outline: none;
}
.actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}
.actions button {
  padding: 6px 15px;
  border-radius: 3px;
  border: none;
  cursor: pointer;
}
.actions button:first-child {
  background: #007acc;
  color: white;
}
.actions button:last-child {
  background: #3c3c3c;
  color: white;
}
</style>
