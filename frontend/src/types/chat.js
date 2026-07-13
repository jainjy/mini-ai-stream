/**
 * @typedef {Object} Message
 * @property {string} id
 * @property {'user' | 'assistant'} role
 * @property {string} content
 * @property {string} created_at
 */

/**
 * @typedef {Object} Conversation
 * @property {string} id
 * @property {string} title
 * @property {Message[]} messages
 * @property {string} created_at
 * @property {string} updated_at
 */

/**
 * @typedef {Object} ChatStreamChunk
 * @property {string} content
 * @property {boolean} done
 * @property {string} [message_id]
 */

export const MESSAGE_ROLES = {
  USER: "user",
  ASSISTANT: "assistant",
};
