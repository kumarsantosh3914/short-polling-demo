package queue

import (
	"ShortPolling/models"
	"sync"
	"time"
)

type MessageQueue struct {
	messages []models.Message
	mu       sync.RWMutex
	nextID   int
}

// creates a new message queue
func NewMessageQueue() *MessageQueue {
	return &MessageQueue{
		messages: make([]models.Message, 0),
		nextID:   1,
	}
}

// Adds a new message to the queue
func (mq *MessageQueue) AddMessage(content string) models.Message {
	mq.mu.Lock()
	defer mq.mu.Unlock()

	msg := models.Message{
		ID:        mq.nextID,
		Content:   content,
		Timestamp: time.Now(),
	}
	mq.messages = append(mq.messages, msg)
	mq.nextID++

	return msg
}

// returns messages after the given ID
func (mq *MessageQueue) GetMessagesSince(lastID int) []models.Message {
	mq.mu.Lock()
	defer mq.mu.Unlock()

	result := make([]models.Message, 0)
	for _, msg := range mq.messages {
		if msg.ID > lastID {
			result = append(result, msg)
		}
	}

	return result
}
