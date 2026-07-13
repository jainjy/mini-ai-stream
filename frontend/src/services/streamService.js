import { StreamReader } from "../utils/streamReader";
import { sendChatMessage } from "../api/chatApi";

/**
 * Service for managing SSE stream connections to the chat endpoint.
 */
class StreamService {
  constructor() {
    this.streamReader = null;
    this.isStreaming = false;
  }

  /**
   * Starts a chat stream.
   * @param {Object} params
   * @param {string} params.message - User message
   * @param {string} [params.conversation_id] - Conversation ID
   * @param {string} [params.personality] - Personality type
   * @param {Object} callbacks
   * @param {Function} callbacks.onChunk - Called with each content chunk
   * @param {Function} callbacks.onDone - Called when streaming completes
   * @param {Function} callbacks.onError - Called on error
   */
  async startStream(params, callbacks) {
    if (this.isStreaming) {
      this.stopStream();
    }

    this.isStreaming = true;
    this.streamReader = new StreamReader();

    try {
      const response = await sendChatMessage(params);

      await this.streamReader.readStream(response, {
        onChunk: (chunk) => {
          callbacks.onChunk?.(chunk);
        },
        onDone: () => {
          this.isStreaming = false;
          callbacks.onDone?.();
        },
        onError: (error) => {
          this.isStreaming = false;
          callbacks.onError?.(error);
        },
      });
    } catch (error) {
      this.isStreaming = false;
      callbacks.onError?.(error.message || "Failed to start stream");
    }
  }

  /**
   * Stops the current stream.
   */
  stopStream() {
    if (this.streamReader) {
      this.streamReader.abort();
      this.streamReader = null;
    }
    this.isStreaming = false;
  }

  /**
   * Returns whether a stream is currently active.
   * @returns {boolean}
   */
  getIsStreaming() {
    return this.isStreaming;
  }
}

// Singleton instance
const streamService = new StreamService();
export default streamService;
