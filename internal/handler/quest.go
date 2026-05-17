package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"max-chatbot/internal/model"
	"max-chatbot/internal/mw"
	"max-chatbot/internal/service"

	"github.com/go-chi/chi/v5"
)

type QuestHandler struct {
	svc service.QuestService
}

func NewQuestHandler(svc service.QuestService) *QuestHandler {
	return &QuestHandler{svc: svc}
}

func (h *QuestHandler) HandleListQuests(w http.ResponseWriter, r *http.Request) {
	quests, err := h.svc.ListQuests(r.Context())
	if err != nil {
		http.Error(w, "Failed to get quests", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(quests)
}

func (h *QuestHandler) HandleGetQuest(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid quest ID", http.StatusBadRequest)
		return
	}

	questions, err := h.svc.GetQuestDetails(r.Context(), id)
	if err != nil {
		http.Error(w, "Quest not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(questions)
}

func (h *QuestHandler) HandleSubmitAnswer(w http.ResponseWriter, r *http.Request) {
	user := mw.GetUserFromContext(r.Context())
	if user == nil {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	questIDStr := chi.URLParam(r, "id")
	questID, err := strconv.Atoi(questIDStr)
	if err != nil {
		http.Error(w, "Invalid quest ID", http.StatusBadRequest)
		return
	}

	questionIDStr := chi.URLParam(r, "questionId")
	questionID, err := strconv.Atoi(questionIDStr)
	if err != nil {
		http.Error(w, "Invalid question ID", http.StatusBadRequest)
		return
	}

	var req model.AnswerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	response, err := h.svc.SubmitAnswer(r.Context(), user.ID, questID, questionID, req.Answer)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
