<template>
  <div class="documents-page">
    <div class="page-header">
      <div>
        <h1>📄 文档管理</h1>
        <p class="subtitle">上传文档到知识库，AI 将基于文档内容回答问题</p>
      </div>
      <div class="header-actions">
        <label class="btn btn-primary upload-btn">
          <span>⬆</span> 上传文档
          <input
            type="file"
            @change="handleUpload"
            accept=".txt,.md,.pdf,.go,.py,.js,.ts,.java,.yaml,.yml,.json,.xml,.html,.css"
            ref="fileInput"
            hidden
          />
        </label>
      </div>
    </div>

    <!-- Stats -->
    <div class="stats-bar">
      <div class="stat">
        <span class="stat-value">{{ stats.total_docs }}</span>
        <span class="stat-label">文档总数</span>
      </div>
      <div class="stat">
        <span class="stat-value">{{ stats.total_chunks }}</span>
        <span class="stat-label">知识片段</span>
      </div>
      <div class="stat">
        <span class="stat-value">{{ uploading ? '...' : '✓' }}</span>
        <span class="stat-label">服务状态</span>
      </div>
    </div>

    <!-- Upload progress -->
    <div v-if="uploading" class="upload-bar card">
      <div class="upload-info">
        <span class="spinner"></span>
        正在处理: {{ uploadingName }}
      </div>
      <div class="progress-track">
        <div class="progress-fill"></div>
      </div>
    </div>

    <!-- Error -->
    <div v-if="error" class="error-bar card">
      <span>⚠️ {{ error }}</span>
      <button class="btn btn-sm btn-outline" @click="error = ''">关闭</button>
    </div>

    <!-- Success -->
    <div v-if="successMsg" class="success-bar card">
      <span>✅ {{ successMsg }}</span>
      <button class="btn btn-sm btn-outline" @click="successMsg = ''">关闭</button>
    </div>

    <!-- Document List -->
    <div v-if="documents.length > 0" class="doc-list">
      <div v-for="doc in documents" :key="doc.document_id" class="doc-card card">
        <div class="doc-icon">📄</div>
        <div class="doc-info">
          <div class="doc-name">{{ doc.filename }}</div>
          <div class="doc-meta">{{ doc.chunks }} 个片段</div>
        </div>
        <button class="btn btn-danger btn-sm" @click="handleDelete(doc.document_id)">
          删除
        </button>
      </div>
    </div>

    <!-- Empty State -->
    <div v-else class="empty-state">
      <div class="icon">📂</div>
      <h3>知识库为空</h3>
      <p>上传文档以开始构建你的知识库</p>
      <p class="hint">支持 TXT、Markdown、PDF 等常见格式</p>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { listDocuments, uploadDocument, deleteDocument } from '../api'

const fileInput = ref(null)
const documents = ref([])
const stats = reactive({ total_docs: 0, total_chunks: 0 })
const uploading = ref(false)
const uploadingName = ref('')
const error = ref('')
const successMsg = ref('')

async function fetchDocuments() {
  try {
    const data = await listDocuments()
    documents.value = data.documents || []
    stats.total_docs = data.total_docs || 0
    stats.total_chunks = data.total_chunks || 0
  } catch (e) {
    error.value = '无法加载文档列表: ' + e.message
  }
}

async function handleUpload(e) {
  const file = e.target.files?.[0]
  if (!file) return

  uploading.value = true
  uploadingName.value = file.name
  error.value = ''
  successMsg.value = ''

  try {
    const data = await uploadDocument(file)
    if (data.message) {
      successMsg.value = data.message
    }
    await fetchDocuments()
  } catch (e) {
    error.value = '上传失败: ' + e.message
  } finally {
    uploading.value = false
    // Reset file input
    if (fileInput.value) {
      fileInput.value.value = ''
    }
  }
}

async function handleDelete(id) {
  if (!confirm('确定要删除这个文档及其所有知识片段吗？')) return

  error.value = ''
  successMsg.value = ''

  try {
    await deleteDocument(id)
    successMsg.value = '文档已删除'
    await fetchDocuments()
  } catch (e) {
    error.value = '删除失败: ' + e.message
  }
}

onMounted(fetchDocuments)
</script>

<style scoped>
.documents-page {
  max-width: 800px;
  margin: 0 auto;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 24px;
  flex-wrap: wrap;
  gap: 16px;
}

.page-header h1 {
  font-size: 24px;
  font-weight: 700;
  margin-bottom: 4px;
}

.subtitle {
  font-size: 14px;
  color: var(--text-muted);
}

.upload-btn {
  cursor: pointer;
}

/* Stats */
.stats-bar {
  display: flex;
  gap: 12px;
  margin-bottom: 20px;
}

.stat {
  flex: 1;
  background: var(--bg-card);
  border: 1px solid var(--border);
  border-radius: var(--radius);
  padding: 16px;
  text-align: center;
}

.stat-value {
  display: block;
  font-size: 24px;
  font-weight: 700;
  color: var(--accent);
  margin-bottom: 4px;
}

.stat-label {
  font-size: 12px;
  color: var(--text-muted);
}

/* Upload & alerts */
.upload-bar {
  margin-bottom: 16px;
  border-color: var(--accent);
}
.upload-info {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 14px;
  margin-bottom: 10px;
}
.spinner {
  width: 16px;
  height: 16px;
  border: 2px solid var(--border);
  border-top-color: var(--accent);
  border-radius: 50%;
  animation: spin 0.8s linear infinite;
}
@keyframes spin {
  to { transform: rotate(360deg); }
}
.progress-track {
  height: 4px;
  background: var(--bg-input);
  border-radius: 2px;
  overflow: hidden;
}
.progress-fill {
  height: 100%;
  width: 60%;
  background: var(--accent);
  border-radius: 2px;
  animation: progressPulse 1.5s ease infinite;
}
@keyframes progressPulse {
  0%, 100% { width: 30%; }
  50% { width: 80%; }
}

.error-bar {
  margin-bottom: 16px;
  border-color: var(--accent);
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 14px;
  color: var(--accent);
}

.success-bar {
  margin-bottom: 16px;
  border-color: var(--success);
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 14px;
  color: var(--success);
}

/* Document list */
.doc-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.doc-card {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 14px 18px;
}

.doc-icon {
  font-size: 28px;
}

.doc-info {
  flex: 1;
}

.doc-name {
  font-size: 14px;
  font-weight: 600;
  margin-bottom: 2px;
}

.doc-meta {
  font-size: 12px;
  color: var(--text-muted);
}

.hint {
  margin-top: 8px;
  font-size: 12px;
  color: var(--border);
}
</style>
