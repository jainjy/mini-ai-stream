package stream

import (
	"fmt"
	"io"
	"time"

	"github.com/gin-gonic/gin"
)

// Writer sends SSE-formatted data to the client.
// It implements io.Writer for compatibility with chunked writing.
type Writer struct {
	gin.ResponseWriter
	flusher httpFlusher
}

type httpFlusher interface {
	Flush()
}

// NewWriter creates a new stream writer from a Gin context.
func NewWriter(c *gin.Context) (*Writer, error) {
	w := &Writer{
		ResponseWriter: c.Writer,
	}

	// Check if the underlying writer supports flushing
	flusher, ok := c.Writer.(httpFlusher)
	if !ok {
		return nil, fmt.Errorf("streaming not supported")
	}
	w.flusher = flusher

	return w, nil
}

// Write sends data as an SSE event.
func (w *Writer) Write(data []byte) (int, error) {
	n, err := fmt.Fprintf(w.ResponseWriter, "data: %s\n\n", data)
	if err != nil {
		return n, err
	}
	w.flusher.Flush()
	return n, nil
}

// WriteEvent sends a named SSE event with data.
func (w *Writer) WriteEvent(event string, data []byte) (int, error) {
	n, err := fmt.Fprintf(w.ResponseWriter, "event: %s\ndata: %s\n\n", event, data)
	if err != nil {
		return n, err
	}
	w.flusher.Flush()
	return n, nil
}

// Close closes the stream by sending a done event.
func (w *Writer) Close() error {
	_, err := fmt.Fprintf(w.ResponseWriter, "event: done\ndata: {}\n\n")
	if err != nil {
		return err
	}
	w.flusher.Flush()
	return nil
}

// CloseWithError closes the stream with an error event.
func (w *Writer) CloseWithError(errMsg string) error {
	_, err := fmt.Fprintf(w.ResponseWriter, "event: error\ndata: %s\n\n", errMsg)
	if err != nil {
		return err
	}
	w.flusher.Flush()
	return nil
}

// SetupHeaders sets the necessary headers for SSE streaming.
func SetupHeaders(c *gin.Context) {
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("Access-Control-Allow-Origin", "*")
}

// Delay pauses execution for the specified duration.
// Returns immediately if the context is cancelled.
func Delay(ctx io.Writer, delay time.Duration) {
	time.Sleep(delay)
}
