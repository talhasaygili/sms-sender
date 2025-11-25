package postgres

import (
	"database/sql"
	"sms-sender/internal/models"
	"sms-sender/internal/storage"
	"time"
)

type PostgresMessageRepository struct {
	db *sql.DB
}

func NewPostgresMessageRepository(db *sql.DB) storage.MessageRepository {
	return &PostgresMessageRepository{db: db}
}

func (r *PostgresMessageRepository) GetNextPendingMessages(limit int) ([]models.Message, error) {

	query := `SELECT id, to_number, content, status, created_at, sent_at
			  FROM messages
			  WHERE status = 'pending'
			  ORDER BY id
			  LIMIT $1`

	messages, err := r.db.Query(query, limit)
	if err != nil {
		return nil, err
	}

	defer messages.Close()

	var result []models.Message
	for messages.Next() {
		var msg models.Message
		err := messages.Scan(&msg.ID, &msg.ToNumber, &msg.Content, &msg.Status, &msg.CreatedAt, &msg.SentAt)

		if err != nil {
			return nil, err
		}

		result = append(result, msg)
	}

	return result, nil
}

func (r *PostgresMessageRepository) UpdateMessageStatus(id int64, status models.MessageStatus, sentAt time.Time) error {
	query := `UPDATE messages
			  SET status = $1, sent_at = $2
			  WHERE id = $3`

	_, err := r.db.Exec(query, status, sentAt, id)

	return err
}

func (r *PostgresMessageRepository) ListSentMessages() ([]models.Message, error) {
	query := `SELECT id, to_number, content, status, created_at, sent_at
			  FROM messages
			  WHERE status = 'sent'
			  ORDER BY sent_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		var msg models.Message
		err := rows.Scan(&msg.ID, &msg.ToNumber, &msg.Content, &msg.Status, &msg.CreatedAt, &msg.SentAt)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}

	return messages, nil
}
