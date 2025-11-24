package storage

import (
	"sms-sender/internal/domain"
	"time"
)

type MessageRepository interface {
	GetNextPendingMessages(limit int) ([]domain.Message, error)
	UpdateMessageStatus(id int64, status domain.MessageStatus, sentAt time.Time) error
	ListSentMessages() ([]domain.Message, error)
}
