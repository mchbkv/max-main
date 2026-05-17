package handler

import (
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"

	"max-chatbot/internal/model"
	"max-chatbot/internal/service"
)

type BotHandler struct {
	botService *service.BotService
}

func NewBotHandler(botService *service.BotService) *BotHandler {
	return &BotHandler{botService: botService}
}

func (h *BotHandler) HandleWebhook(w http.ResponseWriter, r *http.Request) {
	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("Error reading webhook body: %v", err)
		w.WriteHeader(http.StatusOK)
		return
	}

	// Log raw JSON for debugging
	log.Printf("Raw webhook: %s", string(body))

	// Restore the body for the decoder
	r.Body = io.NopCloser(bytes.NewBuffer(body))

	var req model.MaxWebhookRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.Printf("Error decoding webhook: %v", err)
		// Respond 200 OK so MAX does not retry on malformed JSON
		w.WriteHeader(http.StatusOK)
		return
	}

	// Nil-safety checks for required fields
	if req.Message == nil || req.Message.Body == nil || req.Message.Recipient == nil {
		log.Printf("Webhook ignored: mandatory fields are missing (Message, Body or Recipient)")
		w.WriteHeader(http.StatusOK)
		return
	}

	respPayload, err := h.botService.ProcessMessage(r.Context(), req.Message.Body.Text, req.Message.Recipient.ChatID)
	if err != nil {
		log.Printf("Error processing message: %v", err)
		w.WriteHeader(http.StatusOK)
		return
	}

	// Clear ChatID from the response to avoid issues with webhook replies
	respPayload.ChatID = nil

	// Send the response as a webhook reply
	w.Header().Set("Content-Type", "application/json; charset=utf-8")

	// Log final response for debugging
	respJSON, _ := json.Marshal(respPayload)
	log.Printf("Final Response JSON: %s", string(respJSON))

	if err := json.NewEncoder(w).Encode(respPayload); err != nil {
		log.Printf("Error encoding response: %v", err)
	}
}
