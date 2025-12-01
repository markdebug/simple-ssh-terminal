<template>
  <div class="status-container">
    <div v-if="loading && !stats" class="loading">
      <div class="spinner"></div>
      Gathering server metrics...
    </div>
    <div v-else-if="error" class="error">
      <p>⚠️ {{ error }}</p>
      <button @click="fetchStats">Retry</button>
    </div>
    <div v-else-if="stats" class="stats-content">
      <div class="info-section">
        <div class="info-row">
          <span class="label">Hostname:</span>
          <span class="value">{{ stats.hostname }}</span>
        </div>
        <div class="info-row">
          <span class="label">OS:</span>
          <span class="value">{{ stats.os }}</span>
        </div>
        <div class="info-row">
          <span class="label">Uptime:</span>
          <span class="value">{{ stats.uptime }}</span>
        </div>
      </div>

      <div class="gauges">
        <div class="gauge-card">
          <h4>Memory</h4>
          <div class="progress-bg">
            <div
              class="progress-fill"
              :style="{
                width: memUsage + '%',
                backgroundColor: getColor(memUsage),
              }"
            ></div>
          </div>
          <div class="gauge-meta">
            <span>{{ memUsage }}%</span>
            <span
              >{{ formatBytes(stats.mem_total - stats.mem_avail) }} /
              {{ formatBytes(stats.mem_total) }}</span
            >
          </div>
        </div>

        <div class="gauge-card">
          <h4>Disk (/)</h4>
          <div class="progress-bg">
            <div
              class="progress-fill"
              :style="{ width: stats.disk_usage, backgroundColor: '#ff9800' }"
            ></div>
          </div>
          <div class="gauge-meta">
            <span>{{ stats.disk_usage }} Used</span>
          </div>
        </div>
      </div>

      <div class="actions">
        <button class="refresh-btn" @click="fetchStats">↻ Refresh Now</button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from "vue";

const props = defineProps(["sessionId"]);
const stats = ref(null);
const loading = ref(false);
const error = ref(null);

const memUsage = computed(() => {
  if (!stats.value) return 0;
  const total = parseInt(stats.value.mem_total);
  const avail = parseInt(stats.value.mem_avail);
  return (((total - avail) / total) * 100).toFixed(1);
});

const getColor = (usage) => {
  if (usage < 60) return "#4caf50";
  if (usage < 85) return "#ff9800";
  return "#f44336";
};

const formatBytes = (kb) => {
  if (!kb) return "0 B";
  const mb = kb / 1024;
  if (mb > 1024) return (mb / 1024).toFixed(2) + " GB";
  return mb.toFixed(2) + " MB";
};

const fetchStats = async () => {
  loading.value = true;
  error.value = null;
  try {
    const res = await fetch(
      `http://localhost:8080/api/sessions/${props.sessionId}/stats`
    );
    if (!res.ok) throw new Error("Failed to fetch stats");
    stats.value = await res.json();
  } catch (e) {
    error.value = e.message;
  } finally {
    loading.value = false;
  }
};

onMounted(fetchStats);
</script>

<style scoped>
.status-container {
  padding: 20px;
  color: #ddd;
  height: 100%;
  overflow-y: auto;
  background: #1e1e1e;
}
.loading {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: #888;
}
.error {
  color: #ff5555;
  text-align: center;
  padding: 20px;
}

.info-section {
  background: #2d2d2d;
  padding: 15px;
  border-radius: 4px;
  margin-bottom: 20px;
  border: 1px solid #333;
}
.info-row {
  display: flex;
  justify-content: space-between;
  padding: 8px 0;
  border-bottom: 1px solid #3a3a3a;
}
.info-row:last-child {
  border-bottom: none;
}
.label {
  color: #aaa;
}
.value {
  font-weight: bold;
  color: #fff;
}

.gauges {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 15px;
  margin-bottom: 20px;
}
.gauge-card {
  background: #2d2d2d;
  padding: 15px;
  border-radius: 4px;
  border: 1px solid #333;
}
.gauge-card h4 {
  margin: 0 0 10px 0;
  font-size: 14px;
  color: #ccc;
}

.progress-bg {
  background: #444;
  height: 10px;
  border-radius: 5px;
  overflow: hidden;
  margin-bottom: 8px;
}
.progress-fill {
  height: 100%;
  transition: width 0.5s ease;
}
.gauge-meta {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  color: #999;
}

.actions {
  text-align: right;
}
.refresh-btn {
  background: #333;
  border: 1px solid #555;
  color: #fff;
  padding: 6px 12px;
  border-radius: 3px;
  cursor: pointer;
}
.refresh-btn:hover {
  background: #444;
}
</style>
