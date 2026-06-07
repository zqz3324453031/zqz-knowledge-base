<template>
  <div class="chat-page">
    <div class="layout">
      <!-- Sidebar: Conversations -->
      <aside class="sidebar">
        <div class="sidebar-header">
          <h3>💬 对话历史</h3>
          <button class="btn btn-sm btn-outline" @click="newChat">新对话</button>
        </div>

        <div class="conversation-list">
          <div
            v-for="conv in conversations"
            :key="conv.id"
            class="conv-item"
            :class="{ active: conv.id === activeConversation }"
            @click="selectConversation(conv.id)"
          >
            <div class="conv-title">{{ conv.title || '新对话' }}</div>
            <div class="conv-meta">{{ conv.messages?.length || 0 }} 条消息</div>
          </div>

          <div v-if="conversations.length === 0" class="empty-conv">
            暂无对话记录
          </div>
        </div>
      </aside>

      <!-- Main Chat Area -->
      <div class="chat-main">
        <!-- Messages -->
        <div class="messages-container" ref="msgContainer">
          <div v-if="messages.length === 0" class="welcome">
            <div class="welcome-icon">🧠</div>
            <h2>RAG 知识库问答</h2>
            <p>上传文档后，即可基于文档内容进行智能问答</p>
            <div class="tips">
              <span>💡 提示: 先在"文档管理"中上传知识库文档</span>
            </div>
          </div>

          <ChatMessage
            v-for="(msg, i) in messages"
            :key="i"
            :role="msg.role"
            :content="msg.content"
            :sources="msg.sources"
          />

          <div v-if="loading" class="typing-indicator">
            <div class="avatar">🤖</div>
            <div class="dots">
              <span></span><span></span><span></span>
            </div>
          </div>
        </div>

        <!-- Input -->
        <div class="input-area">
          <div class="input-wrapper">
            <textarea
              v-model="input"
              class="input chat-input"
              placeholder="输入你的问题..."
              rows="2"
              @keydown="handleKeydown"
              :disabled="loading"
              ref="inputEl"
            ></textarea>
            <button
              class="btn btn-primary send-btn"
              @click="send"
              :disabled="!input.trim() || loading"
            >
              {{ loading ? '思考中...' : '发送' }}
            </button>
          </div>
          <div class="input-hint">
            {{ statsHint }}
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, nextTick, onMounted, computed } from 'vue'
import {
  sendMessage,
  listConversations,
  getConversation,
  healthCheck,
} from '../api'
import ChatMessage from '../components/ChatMessage.vue'

const messages = ref([])
const conversations = ref([])
const activeConversation = ref('')
const input = ref('')
const loading = ref(false)
const msgContainer = ref(null)
const inputEl = ref(null)
const docCount = ref(0)

const statsHint = computed(() => {
  return docCount.value > 0
    ? `知识库已就绪 · ${docCount.value} 个文档`
    : '请先在文档管理页面上传文档'
})

async function fetchConversations() {
  try {
    const data = await listConversations()
    conversations.value = data.conversations || []
  } catch {
    // silent
  }
}

async function checkHealth() {
  try {
    const data = await healthCheck()
    docCount.value = data.documents || 0
  } catch {
    // silent
  }
}

function newChat() {
  activeConversation.value = ''
  messages.value = []
  inputEl.value?.focus()
}

async function selectConversation(id) {
  activeConversation.value = id
  try {
    const conv = await getConversation(id)
    messages.value = (conv.messages || []).map((m) => ({
      role: m.role,
      content: m.content,
      sources: null,
    }))
  } catch {
    // silent
  }
  scrollDown()
}

async function send() {
  const text = input.value.trim()
  if (!text || loading.value) return

  input.value = ''
  messages.value.push({ role: 'user', content: text, sources: null })
  loading.value = true

  try {
    const data = await sendMessage(text, activeConversation.value)
    activeConversation.value = data.conversation_id
    messages.value.push({
      role: 'assistant',
      content: data.message,
      sources: data.sources || [],
    })
    await fetchConversations()
  } catch (e) {
    messages.value.push({
      role: 'assistant',
      content: '抱歉，请求失败: ' + e.message,
      sources: [],
    })
  } finally {
    loading.value = false
    scrollDown()
    inputEl.value?.focus()
  }
}

function handleKeydown(e) {
  if (e.key === 'Enter' && !e.shiftKey) {
    e.preventDefault()
    send()
  }
}

function scrollDown() {
  nextTick(() => {
    if (msgContainer.value) {
      msgContainer.value.scrollTop = msgContainer.value.scrollHeight
    }
  })
}

onMounted(() => {
  fetchConversations()
  checkHealth()
})
</script>

<style scoped>
.chat-page {
  height: calc(100vh - 56px - 48px);
}

.layout {
  display: flex;
  height: 100%;
  gap: 0;
  border: 1px solid var(--border);
  border-radius: var(--radius);
  overflow: hidden;
  background: var(--bg-card);
}

/* Sidebar */
.sidebar {
  width: 260px;
  border-right: 1px solid var(--border);
  display: flex;
  flex-direction: column;
  flex-shrink: 0;
}

.sidebar-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  border-bottom: 1px solid var(--border);
}

.sidebar-header h3 {
  font-size: 14px;
  font-weight: 600;
}

.conversation-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.conv-item {
  padding: 10px 12px;
  border-radius: var(--radius);
  cursor: pointer;
  transition: all 0.15s;
  margin-bottom: 4px;
}
.conv-item:hover {
  background: var(--bg-input);
}
.conv-item.active {
  background: rgba(233, 69, 96, 0.15);
  border: 1px solid rgba(233, 69, 96, 0.3);
}

.conv-title {
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  margin-bottom: 2px;
}

.conv-meta {
  font-size: 11px;
  color: var(--text-muted);
}

.empty-conv {
  text-align: center;
  padding: 32px 16px;
  color: var(--text-muted);
  font-size: 13px;
}

/* Chat main */
.chat-main {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-width: 0;
}

.messages-container {
  flex: 1;
  overflow-y: auto;
  padding: 16px;
}

/* Welcome */
.welcome {
  text-align: center;
  padding: 60px 20px;
  color: var(--text-muted);
}
.welcome-icon {
  font-size: 56px;
  margin-bottom: 16px;
}
.welcome h2 {
  font-size: 22px;
  color: var(--text);
  margin-bottom: 8px;
}
.welcome p {
  font-size: 14px;
  margin-bottom: 16px;
}
.tips {
  display: inline-block;
  background: rgba(233, 69, 96, 0.1);
  padding: 8px 16px;
  border-radius: 20px;
  font-size: 12px;
  color: var(--accent);
}

/* Typing indicator */
.typing-indicator {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
}
.typing-indicator .avatar {
  width: 36px;
  height: 36px;
  display: flex;
  align-items: center;
  justify-content: center;
  border-radius: 50%;
  font-size: 18px;
  background: var(--bg-input);
}
.dots {
  display: flex;
  gap: 4px;
}
.dots span {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--text-muted);
  animation: bounce 1.4s infinite both;
}
.dots span:nth-child(2) {
  animation-delay: 0.2s;
}
.dots span:nth-child(3) {
  animation-delay: 0.4s;
}
@keyframes bounce {
  0%, 80%, 100% {
    transform: scale(0);
  }
  40% {
    transform: scale(1);
  }
}

/* Input area */
.input-area {
  border-top: 1px solid var(--border);
  padding: 14px 16px;
}

.input-wrapper {
  display: flex;
  gap: 10px;
  align-items: flex-end;
}

.chat-input {
  resize: none;
  min-height: 44px;
  max-height: 120px;
}

.send-btn {
  flex-shrink: 0;
  height: 44px;
  padding: 0 24px;
}

.input-hint {
  margin-top: 6px;
  font-size: 11px;
  color: var(--text-muted);
  text-align: center;
}
</style>
