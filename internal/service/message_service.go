package service

import (
	"sms-sender/internal/models"
	"sms-sender/internal/storage"
)

type MessageService struct {
	repo storage.MessageRepository
}

func NewMessageService(repo storage.MessageRepository) *MessageService {
	return &MessageService{
		repo: repo,
	}
}

func (s *MessageService) ListSentMessages() ([]models.Message, error) {
	return s.repo.ListSentMessages()
}
