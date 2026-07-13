/**
 * Reads SSE (Server-Sent Events) stream from a Response object.
 * Parses incoming chunks and calls appropriate callbacks.
 */
export class StreamReader {
  constructor() {
    this.buffer = "";
    this.abortController = null;
  }

  /**
   * Reads an SSE stream from a fetch Response.
   * @param {Response} response - Fetch Response object
   * @param {Object} callbacks - Callback functions
   * @param {Function} callbacks.onChunk - Called with each data chunk
   * @param {Function} callbacks.onDone - Called when stream is complete
   * @param {Function} callbacks.onError - Called on error
   */
  async readStream(response, callbacks) {
    const { onChunk, onDone, onError } = callbacks;

    if (!response.body) {
      onError?.("No response body");
      return;
    }

    this.abortController = new AbortController();
    const reader = response.body.getReader();
    const decoder = new TextDecoder();

    try {
      while (true) {
        const { done, value } = await reader.read();

        if (done) {
          // Process any remaining data in the buffer
          if (this.buffer.trim()) {
            this.processLine(this.buffer.trim(), { onChunk, onDone, onError });
          }
          break;
        }

        // Decode the chunk and add to buffer
        const text = decoder.decode(value, { stream: true });
        this.buffer += text;

        // Process complete lines from the buffer
        const lines = this.buffer.split("\n");
        // Keep the last incomplete line in the buffer
        this.buffer = lines.pop() || "";

        for (const line of lines) {
          if (line.trim()) {
            this.processLine(line.trim(), { onChunk, onDone, onError });
          }
        }
      }

      onDone?.();
    } catch (error) {
      if (error.name === "AbortError") {
        // Stream was cancelled, not an error
        onDone?.();
      } else {
        onError?.(error.message || "Stream error");
      }
    }
  }

  /**
   * Processes a single SSE line.
   * Supports "data:" and "event:" prefixes.
   */
  processLine(line, callbacks) {
    const { onChunk, onDone, onError } = callbacks;

    // Handle data lines
    if (line.startsWith("data: ")) {
      const data = line.substring(6);
      try {
        const parsed = JSON.parse(data);

        if (parsed.done) {
          onDone?.(parsed);
        } else if (parsed.content !== undefined) {
          onChunk?.(parsed);
        } else {
          // Metadata or other data
          onChunk?.(parsed);
        }
      } catch {
        // Non-JSON data, pass as raw string
        onChunk?.({ content: data });
      }
    }

    // Handle event lines
    if (line.startsWith("event: done")) {
      onDone?.();
    }

    if (line.startsWith("event: error")) {
      const errorData = line.includes("data:")
        ? line.substring(line.indexOf("data:") + 6)
        : "Stream error";
      onError?.(errorData);
    }
  }

  /**
   * Aborts the stream reading.
   */
  abort() {
    if (this.abortController) {
      this.abortController.abort();
      this.abortController = null;
    }
  }
}
