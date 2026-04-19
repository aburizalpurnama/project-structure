package entity

import (
	"encoding/json"
	"time"

	"github.com/oklog/ulid/v2"
)

// OutboxEvent represents an event that needs to be published to the message bus
type OutboxEvent struct {
	ID        string
	Topic     string
	Payload   json.RawMessage
	CreatedAt time.Time
}

// NewOutboxEvent creates a new outbox event
// Generates: ID (ULID), CreatedAt (time.Now())
func NewOutboxEvent(topic string, payload json.RawMessage) *OutboxEvent {
	// Generate new ULID
	id := ulid.Make().String()

	return &OutboxEvent{
		ID:        id,
		Topic:     topic,
		Payload:   payload,
		CreatedAt: time.Now(),
	}
}

// ProcessedEvent represents an event that has been processed
type ProcessedEvent struct {
	EventID     string
	ProcessedAt time.Time
}

// NewProcessedEvent creates a new processed event record
func NewProcessedEvent(eventID string) *ProcessedEvent {
	return &ProcessedEvent{
		EventID:     eventID,
		ProcessedAt: time.Now(),
	}
}
