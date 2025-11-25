package postgres

import (
	"database/sql"
	"sms-sender/internal/domain"
	"time"
)

type PostgresMessageRepository struct {
	db *sql.DB
}

func NewPostgresMessageRepository(db *sql.DB) *PostgresMessageRepository {
	return &PostgresMessageRepository{db: db}
}

func (r *PostgresMessageRepository) GetNextPendingMessages(limit int) ([]domain.Message, error) {
	// TODO: Implement this method
	return nil, nil
}

func (r *PostgresMessageRepository) UpdateMessageStatus(id int64, status domain.MessageStatus, sentAt time.Time) error {
	// TODO: Implement this method
	return nil
}

func (r *PostgresMessageRepository) ListSentMessages() ([]domain.Message, error) {
	//TODO: Implement this method
	return nil, nil
}
