package services

import (
	"encoding/json"
	"time"

	"github.com/andrianina/mini-ai-stream/internal/models"
	"github.com/andrianina/mini-ai-stream/internal/stream"
	"github.com/andrianina/mini-ai-stream/internal/utils"
	"go.uber.org/zap"
)

// StreamService handles streaming of responses to the client.
type StreamService struct {
	chunkSize int
	delayMs   int
}

// NewStreamService creates a new StreamService with the given configuration.
func NewStreamService(chunkSize int, delayMs int) *StreamService {
	return &StreamService{
		chunkSize: chunkSize,
		delayMs:   delayMs,
	}
}

// StreamResponse streams a response string to the client character by character (in chunks).
// It sends SSE chunks and marks the stream as done when complete.
func (s *StreamService) StreamResponse(writer *stream.Writer, response string, messageID string) {
	runes := []rune(response)
	totalRunes := len(runes)
	delay := time.Duration(s.delayMs) * time.Millisecond

	for i := 0; i < totalRunes; i += s.chunkSize {
		end := i + s.chunkSize
		if end > totalRunes {
			end = totalRunes
		}

		chunk := string(runes[i:end])

		resp := models.ChatResponse{
			Content:   chunk,
			Done:      false,
			MessageID: messageID,
		}

		data, err := json.Marshal(resp)
		if err != nil {
			utils.GetLogger().Error("Failed to marshal stream chunk", zap.Error(err))
			continue
		}

		if _, err := writer.WriteEvent("chunk", data); err != nil {
			utils.GetLogger().Error("Failed to write stream chunk", zap.Error(err))
			return
		}

		// Add delay between chunks to simulate typing
		time.Sleep(delay)
	}

	// Send done event
	doneResp := models.ChatResponse{
		Content:   "",
		Done:      true,
		MessageID: messageID,
	}

	doneData, err := json.Marshal(doneResp)
	if err != nil {
		utils.GetLogger().Error("Failed to marshal done event", zap.Error(err))
		return
	}

	if _, err := writer.WriteEvent("done", doneData); err != nil {
		utils.GetLogger().Error("Failed to write done event", zap.Error(err))
	}
}
