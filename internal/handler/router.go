package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(r *chi.Mux, exhibitHandler *ExhibitHandler, questHandler *QuestHandler, botHandler *BotHandler, authMW func(http.Handler) http.Handler) {
	r.Route("/api/exhibits", func(r chi.Router) {
		r.Use(authMW)
		r.Get("/", exhibitHandler.HandleListExhibits)
		r.Get("/{id}", exhibitHandler.HandleGetExhibit)
	})

	r.Route("/api/quests", func(r chi.Router) {
		r.Use(authMW)
		r.Get("/", questHandler.HandleListQuests)
		r.Get("/{id}", questHandler.HandleGetQuest)
		r.Post("/{id}/questions/{questionId}/answer", questHandler.HandleSubmitAnswer)
	})

	r.Post("/api/bot/webhook", botHandler.HandleWebhook)
}
