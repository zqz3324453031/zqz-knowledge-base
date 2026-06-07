<template>
  <div class="source-card">
    <div class="source-header">
      <span class="source-file">📄 {{ filename }}</span>
      <span class="source-badge">{{ (similarity * 100).toFixed(0) }}% 匹配</span>
    </div>
    <div class="source-content">{{ truncated }}</div>
  </div>
</template>

<script setup>
import { computed } from 'vue'

const props = defineProps({
  filename: String,
  content: String,
  similarity: Number,
})

const truncated = computed(() => {
  const s = props.content || ''
  return s.length > 200 ? s.slice(0, 200) + '...' : s
})
</script>

<style scoped>
.source-card {
  background: var(--bg);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 10px 12px;
  font-size: 12px;
}

.source-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 6px;
}

.source-file {
  font-weight: 600;
  color: var(--accent);
}

.source-badge {
  background: rgba(233, 69, 96, 0.15);
  color: var(--accent);
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 11px;
}

.source-content {
  color: var(--text-muted);
  line-height: 1.5;
}
</style>
