package models

// ChatRequest represents the request body for sending a chat message.
type ChatRequest struct {
	Message        string `json:"message" binding:"required" validate:"required,min=1,max=5000"`
	ConversationID string `json:"conversation_id"`
	Personality    string `json:"personality" validate:"omitempty,oneof=general go react humorist teacher"`
}

// ChatResponse represents the streamed response chunk sent to the client.
type ChatResponse struct {
	Content   string `json:"content"`
	Done      bool   `json:"done"`
	MessageID string `json:"message_id,omitempty"`
}
