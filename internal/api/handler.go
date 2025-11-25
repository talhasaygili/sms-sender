package api

import (
	"net/http"
	"sms-sender/internal/service"
)

type Handler struct {
	schedulerService *service.Scheduler
	messageService   *service.MessageService
}

func NewHandler(scheduler *service.Scheduler, messageService *service.MessageService) *Handler {
	return &Handler{
		schedulerService: scheduler,
		messageService:   messageService,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/messages/sent", h.listSentMessages)
	mux.HandleFunc("/scheduler/start", h.startScheduler)
	mux.HandleFunc("/scheduler/stop", h.stopScheduler)
}

func (h *Handler) startScheduler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	h.schedulerService.Start()
	writeJSONResponse(w, http.StatusOK, map[string]string{
		"status": "scheduler started",
	})
}

func (h *Handler) stopScheduler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	h.schedulerService.Stop()
	writeJSONResponse(w, http.StatusOK, map[string]string{
		"status": "scheduler stopped",
	})
}

func (h *Handler) listSentMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeErrorResponse(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	messages, err := h.messageService.ListSentMessages()
	if err != nil {
		writeErrorResponse(w, http.StatusInternalServerError, "failed to retrieve sent messages")
		return
	}

	writeJSONResponse(w, http.StatusOK, messages)
}
