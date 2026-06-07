const BASE_URL = '/api'

async function request(path, options = {}) {
  const url = `${BASE_URL}${path}`
  const config = {
    headers: {
      'Content-Type': 'application/json',
      ...options.headers,
    },
    ...options,
  }

  const response = await fetch(url, config)
  const data = await response.json()

  if (!response.ok) {
    const message = data.message || data.error || '请求失败'
    throw new Error(message)
  }

  return data
}

// Health check
export function healthCheck() {
  return request('/health')
}

// Documents
export function uploadDocument(file) {
  const formData = new FormData()
  formData.append('file', file)
  return fetch(`${BASE_URL}/documents/upload`, {
    method: 'POST',
    body: formData,
  }).then((r) => r.json())
}

export function listDocuments() {
  return request('/documents')
}

export function deleteDocument(id) {
  return request(`/documents/${id}`, { method: 'DELETE' })
}

// Chat
export function sendMessage(message, conversationId = '') {
  return request('/chat', {
    method: 'POST',
    body: JSON.stringify({
      message,
      conversation_id: conversationId,
    }),
  })
}

// Conversations
export function listConversations() {
  return request('/conversations')
}

export function getConversation(id) {
  return request(`/conversations/${id}`)
}
