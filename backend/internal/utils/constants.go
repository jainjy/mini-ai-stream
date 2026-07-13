package utils

// Role constants
const (
	RoleUser      = "user"
	RoleAssistant = "assistant"
)

// Personality constants
const (
	PersonalityGeneral  = "general"
	PersonalityGo       = "go"
	PersonalityReact    = "react"
	PersonalityHumorist = "humorist"
	PersonalityTeacher  = "teacher"
)

// Default personality
const DefaultPersonality = PersonalityGeneral

// HTTP header constants
const (
	HeaderContentType              = "Content-Type"
	HeaderCacheControl             = "Cache-Control"
	HeaderConnection               = "Connection"
	HeaderXRequestID               = "X-Request-ID"
	HeaderAccessControlAllowOrigin = "Access-Control-Allow-Origin"
)

// Content types
const (
	ContentTypeJSON            = "application/json"
	ContentTypeTextEventStream = "text/event-stream"
)

// Stream event names
const (
	StreamEventChunk = "chunk"
	StreamEventDone  = "done"
	StreamEventError = "error"
)

// API paths
const (
	APIHealth       = "/health"
	APIChat         = "/chat"
	APIConversation = "/conversation"
)
