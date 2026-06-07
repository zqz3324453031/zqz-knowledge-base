<template>
  <nav class="navbar">
    <div class="nav-inner">
      <router-link to="/" class="brand">
        <span class="brand-icon">🧠</span>
        <span class="brand-text">RAG 知识库</span>
      </router-link>

      <div class="nav-links">
        <router-link to="/" class="nav-link" active-class="active" exact>
          <span class="nav-icon">💬</span>
          对话
        </router-link>
        <router-link to="/documents" class="nav-link" active-class="active">
          <span class="nav-icon">📄</span>
          文档管理
        </router-link>
      </div>

      <div class="nav-status">
        <span class="status-dot" :class="statusClass"></span>
        <span class="status-text">{{ statusText }}</span>
      </div>
    </div>
  </nav>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { healthCheck } from '../api'

const statusText = ref('连接中...')
const statusClass = ref('connecting')

onMounted(async () => {
  try {
    const data = await healthCheck()
    statusText.value = `${data.documents || 0} 文档 · ${data.chunks || 0} 片段`
    statusClass.value = 'online'
  } catch {
    statusText.value = '后端未连接'
    statusClass.value = 'offline'
  }
})
</script>

<style scoped>
.navbar {
  background: var(--bg-card);
  border-bottom: 1px solid var(--border);
  position: sticky;
  top: 0;
  z-index: 100;
  backdrop-filter: blur(10px);
}

.nav-inner {
  max-width: 1200px;
  margin: 0 auto;
  display: flex;
  align-items: center;
  padding: 0 20px;
  height: 56px;
  gap: 32px;
}

.brand {
  display: flex;
  align-items: center;
  gap: 8px;
  text-decoration: none;
  color: var(--text);
  font-weight: 700;
  font-size: 16px;
}
.brand-icon {
  font-size: 22px;
}

.nav-links {
  display: flex;
  gap: 4px;
  flex: 1;
}

.nav-link {
  display: flex;
  align-items: center;
  gap: 6px;
  padding: 8px 16px;
  border-radius: var(--radius);
  text-decoration: none;
  color: var(--text-muted);
  font-size: 14px;
  font-weight: 500;
  transition: all 0.2s;
}
.nav-link:hover {
  color: var(--text);
  background: var(--bg-input);
}
.nav-link.active {
  color: var(--accent);
  background: rgba(233, 69, 96, 0.1);
}
.nav-icon {
  font-size: 16px;
}

.nav-status {
  display: flex;
  align-items: center;
  gap: 8px;
}
.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
.status-dot.connecting {
  background: var(--warning);
  animation: pulse 1.5s infinite;
}
.status-dot.online {
  background: var(--success);
}
.status-dot.offline {
  background: var(--accent);
}
.status-text {
  font-size: 12px;
  color: var(--text-muted);
}

@keyframes pulse {
  0%, 100% { opacity: 1; }
  50% { opacity: 0.4; }
}
</style>
