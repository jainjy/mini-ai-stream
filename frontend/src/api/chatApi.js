import axios from "axios";

// Create axios instance with default config
const apiClient = axios.create({
  baseURL: "/api",
  timeout: 30000,
  headers: {
    "Content-Type": "application/json",
  },
});

/**
 * Sends a chat message and returns a stream response.
 * @param {Object} params
 * @param {string} params.message - The user message
 * @param {string} [params.conversation_id] - Conversation ID
 * @param {string} [params.personality] - Personality type
 * @returns {Promise<Response>} Fetch Response object for streaming
 */
export async function sendChatMessage({
  message,
  conversation_id,
  personality,
}) {
  const url = `/api/chat`;
  const response = await fetch(url, {
    method: "POST",
    headers: {
      "Content-Type": "application/json",
    },
    body: JSON.stringify({
      message,
      conversation_id: conversation_id || "",
      personality: personality || "",
    }),
  });

  if (!response.ok) {
    const errorData = await response.json().catch(() => ({}));
    throw new Error(errorData.error || `HTTP ${response.status}`);
  }

  return response;
}

/**
 * Creates a new conversation.
 * @param {string} [title] - Optional conversation title
 * @returns {Promise<Object>} Created conversation
 */
export async function createConversation(title) {
  const { data } = await apiClient.post("/conversation", {
    title: title || "",
  });
  return data.data;
}

/**
 * Lists all conversations.
 * @returns {Promise<Array>} List of conversations
 */
export async function listConversations() {
  const { data } = await apiClient.get("/conversation");
  return data.data;
}

/**
 * Gets a single conversation by ID.
 * @param {string} id - Conversation ID
 * @returns {Promise<Object>} Conversation with messages
 */
export async function getConversation(id) {
  const { data } = await apiClient.get(`/conversation/${id}`);
  return data.data;
}

/**
 * Deletes a conversation by ID.
 * @param {string} id - Conversation ID
 * @returns {Promise<void>}
 */
export async function deleteConversation(id) {
  await apiClient.delete(`/conversation/${id}`);
}

/**
 * Checks server health.
 * @returns {Promise<Object>} Health status
 */
export async function checkHealth() {
  const { data } = await apiClient.get("/health");
  return data.data;
}
