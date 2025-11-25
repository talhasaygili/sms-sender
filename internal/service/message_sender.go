package service

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sms-sender/internal/models"
	"sms-sender/internal/storage"
	"time"
)

const MaxMessagesToSend = 2

type MessageSender struct {
	repo       storage.MessageRepository
	client     *http.Client
	webhookURL string
	authKey    string
}

func NewMessageSender(repo storage.MessageRepository, webhookUrl, authKey string) *MessageSender {
	return &MessageSender{
		repo: repo,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
		webhookURL: webhookUrl,
		authKey:    authKey,
	}
}

func (ms *MessageSender) SendPendingMessages() error {
	messages, err := ms.repo.GetNextPendingMessages(MaxMessagesToSend)
	if err != nil {
		return err
	}

	if len(messages) == 0 {
		return nil
	}

	for _, msg := range messages {
		if err := ms.sendMessage(msg); err != nil {
			_ = ms.repo.UpdateMessageStatus(msg.ID, models.MessageStatusFailed, time.Now())
		}
	}

	return nil
}

func (ms *MessageSender) sendMessage(msg models.Message) error {
	payload := map[string]string{
		"to":      msg.ToNumber,
		"content": msg.Content,
	}

	jsonBody, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("POST", ms.webhookURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ins-auth-key", ms.authKey)

	res, err := ms.client.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusAccepted {
		return fmt.Errorf("failed to send message, status code: %d", res.StatusCode)
	}

	return ms.repo.UpdateMessageStatus(msg.ID, models.MessageStatusSent, time.Now())
}
