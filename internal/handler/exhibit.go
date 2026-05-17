package handler

import (
	"encoding/json"
	"net/http"
	"strconv"

	"max-chatbot/internal/service"

	"github.com/go-chi/chi/v5"
)

type ExhibitHandler struct {
	svc service.ExhibitService
}

func NewExhibitHandler(svc service.ExhibitService) *ExhibitHandler {
	return &ExhibitHandler{svc: svc}
}

func (h *ExhibitHandler) HandleListExhibits(w http.ResponseWriter, r *http.Request) {
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 100 
	if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
		limit = l
	}

	offset := 0 
	if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
		offset = o
	}

	exhibits, err := h.svc.GetAll(r.Context(), limit, offset)
	if err != nil {
		http.Error(w, "Failed to get exhibits", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(exhibits)
}

func (h *ExhibitHandler) HandleGetExhibit(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid exhibit ID", http.StatusBadRequest)
		return
	}

	exhibit, err := h.svc.GetByID(r.Context(), id)
	if err != nil {
		http.Error(w, "Exhibit not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(exhibit)
}
