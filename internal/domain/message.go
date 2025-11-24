package domain

import "time"

type MessageStatus string

const (
	MessageStatusPending MessageStatus = "pending"
	MessageStatusSent    MessageStatus = "sent"
	MessageStatusFailed  MessageStatus = "failed"
)

type Message struct {
	ID        int64         `db:"id"`
	To        string        `db:"to"`
	Content   string        `db:"content"`
	Status    MessageStatus `db:"status"`
	CreatedAt time.Time     `db:"created_at"`
	SentAt    *time.Time    `db:"sent_at"`
}
