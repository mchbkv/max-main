package service

import (
	"context"
	"fmt"
	"log"
	"max-chatbot/internal/model"
	"strings"
)

type BotService struct {
	token string
}

func NewBotService(token string) *BotService {
	return &BotService{token: token}
}

// NotifyQuestCompletion sends a congratulatory message when a user finishes a quest.
func (s *BotService) NotifyQuestCompletion(ctx context.Context, maxID string, questTitle string, score int) error {
	text := fmt.Sprintf("Congratulations! You completed the quest \"%s\"!\n\nYour final score: %d points.", questTitle, score)

	// In a production scenario this would call the MAX API via http.Post
	log.Printf("[MAX BOT] Sending notification to %s: %s", maxID, text)
	return nil
}

// ProcessMessage handles an incoming text message and returns a structured response.
func (s *BotService) ProcessMessage(ctx context.Context, text string, chatID int64) (*model.MaxSendMessageRequest, error) {
	resp := &model.MaxSendMessageRequest{
		ChatID: &chatID,
	}

	switch text {
	case "/start":
		resp.Text = "Hello! I'm your digital assistant bot.\n\nPick a section from the menu below:"
		resp.Attachments = []*model.MaxAttachment{
			{
				Type: "inline_keyboard",
				Payload: &model.MaxAttachmentPayload{
					Buttons: [][]*model.MaxButton{
						{
							{Type: "message", Text: "Browse exhibits"},
							{Type: "message", Text: "Start a quest"},
						},
						{
							{Type: "message", Text: "About"},
							{Type: "message", Text: "Help"},
						},
					},
				},
			},
		}

	case "Browse exhibits":
		resp.Text = "The exhibit gallery is available inside our web app! Tap the button below to open it."
		resp.Attachments = []*model.MaxAttachment{
			{
				Type: "inline_keyboard",
				Payload: &model.MaxAttachmentPayload{
					Buttons: [][]*model.MaxButton{
						{
							{Type: "message", Text: "Open gallery"},
						},
					},
				},
			},
		}

	case "About":
		resp.Text = "This is a demo chatbot built with the MAX messenger API.\n\nIt showcases:\n- Webhook-based message handling\n- Inline keyboard navigation\n- Web App integration for exhibits and quests\n\nFeel free to explore!"

	case "Help":
		resp.Text = "Available commands:\n\n/start - show the main menu\nBrowse exhibits - open the exhibit gallery\nStart a quest - begin an interactive quiz\nAbout - learn about this bot"

	case "Start a quest":
		resp.Text = "Quests are interactive quizzes about the exhibits.\n\nOpen the web app and navigate to the Quests tab to get started!"

	default:
		if strings.HasPrefix(text, "http") {
			resp.Text = "I received a link, but I can only process text commands. Please use the menu buttons."
		} else {
			resp.Text = "Sorry, I don't understand that command. Please use the menu buttons or type /start."
		}
	}

	log.Printf("Sending response to chat %d: %s", *resp.ChatID, resp.Text)
	return resp, nil
}
