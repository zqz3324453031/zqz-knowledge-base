<template>
  <div class="message" :class="[role]">
    <div class="avatar">
      {{ role === 'user' ? '👤' : '🤖' }}
    </div>
    <div class="body">
      <div class="role-label">{{ role === 'user' ? '你' : 'AI 助手' }}</div>
      <div class="content" v-html="renderedContent"></div>
      <div v-if="sources && sources.length > 0" class="sources">
        <div class="sources-header" @click="expanded = !expanded">
          📚 引用来源 ({{ sources.length }})
          <span class="expand-icon">{{ expanded ? '▾' : '▸' }}</span>
        </div>
        <div v-if="expanded" class="sources-list">
          <div v-for="(s, i) in sources" :key="i" class="source-item">
            <div class="source-header">
              <span class="source-file">📄 {{ s.filename }}</span>
              <span class="source-sim">{{ (s.similarity * 100).toFixed(1) }}% 匹配</span>
            </div>
            <div class="source-content">{{ s.content }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  role: { type: String, required: true },
  content: { type: String, required: true },
  sources: { type: Array, default: null },
})

const expanded = ref(false)

const renderedContent = computed(() => {
  return props.content
    .replace(/\n\n/g, '</p><p>')
    .replace(/\n/g, '<br>')
    .replace(/^/, '<p>')
    .replace(/$/, '</p>')
})
</script>

<style scoped>
.message {
  display: flex;
  gap: 12px;
  padding: 16px;
  animation: slideIn 0.3s ease;
}

.message.user {
  flex-direction: row-reverse;
}

.avatar {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  font-size: 18px;
  flex-shrink: 0;
  background: var(--bg-input);
}

.body {
  max-width: 75%;
}

.message.user .body {
  background: var(--bg-input);
  border-radius: 12px 12px 4px 12px;
  padding: 12px 16px;
}

.message.assistant .body {
  flex: 1;
}

.role-label {
  font-size: 12px;
  color: var(--text-muted);
  margin-bottom: 4px;
  font-weight: 600;
}

.message.user .role-label {
  display: none;
}

.content {
  font-size: 14px;
  line-height: 1.7;
  color: var(--text);
}

.content :deep(p) {
  margin-bottom: 8px;
}
.content :deep(p:last-child) {
  margin-bottom: 0;
}

/* Sources */
.sources {
  margin-top: 12px;
  border-top: 1px solid var(--border);
  padding-top: 8px;
}

.sources-header {
  font-size: 12px;
  color: var(--text-muted);
  cursor: pointer;
  user-select: none;
  display: flex;
  align-items: center;
  gap: 4px;
}
.sources-header:hover {
  color: var(--accent);
}
.expand-icon {
  font-size: 10px;
}

.sources-list {
  margin-top: 8px;
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.source-item {
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 10px 12px;
}

.source-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.source-file {
  font-size: 12px;
  font-weight: 600;
  color: var(--accent);
}

.source-sim {
  font-size: 11px;
  color: var(--text-muted);
}

.source-content {
  font-size: 12px;
  color: var(--text-muted);
  line-height: 1.5;
  display: -webkit-box;
  -webkit-line-clamp: 3;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

@keyframes slideIn {
  from {
    opacity: 0;
    transform: translateY(8px);
  }
  to {
    opacity: 1;
    transform: translateY(0);
  }
}
</style>
