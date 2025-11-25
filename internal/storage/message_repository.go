package storage

import (
	"sms-sender/internal/models"
	"time"
)

type MessageRepository interface {
	GetNextPendingMessages(limit int) ([]models.Message, error)
	UpdateMessageStatus(id int64, status models.MessageStatus, sentAt time.Time) error
	ListSentMessages() ([]models.Message, error)
}
