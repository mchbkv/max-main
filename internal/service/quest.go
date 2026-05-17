package service

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"max-chatbot/internal/model"
	"max-chatbot/internal/repository"

	"github.com/redis/go-redis/v9"
)

type QuestService interface {
	ListQuests(ctx context.Context) ([]model.Quest, error)
	GetQuestDetails(ctx context.Context, questID int) ([]model.Question, error)
	SubmitAnswer(ctx context.Context, userID, questID, questionID int, answer string) (*model.AnswerResponse, error)
}

type questService struct {
	repo     repository.QuestRepository
	userRepo repository.UserRepository
	bot      *BotService
	redis    *redis.Client
}

func NewQuestService(repo repository.QuestRepository, userRepo repository.UserRepository, bot *BotService, redis *redis.Client) QuestService {
	return &questService{
		repo:     repo,
		userRepo: userRepo,
		bot:      bot,
		redis:    redis,
	}
}

func (s *questService) ListQuests(ctx context.Context) ([]model.Quest, error) {
	cacheKey := "quests:list"

	val, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var quests []model.Quest
		if err := json.Unmarshal([]byte(val), &quests); err == nil {
			return quests, nil
		}
	}

	quests, err := s.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	go func(q []model.Quest) {
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		data, err := json.Marshal(q)
		if err == nil {
			s.redis.Set(bgCtx, cacheKey, data, 1*time.Hour)
		}
	}(quests)

	return quests, nil
}

func (s *questService) GetQuestDetails(ctx context.Context, questID int) ([]model.Question, error) {
	questions, err := s.repo.GetQuestionsByQuestID(ctx, questID)
	if err != nil {
		return nil, err
	}

	// The CorrectAnswer field is hidden from JSON via the json:"-" tag in the model
	return questions, nil
}

func (s *questService) SubmitAnswer(ctx context.Context, userID, questID, questionID int, answer string) (*model.AnswerResponse, error) {
	// Fetch the correct answer
	question, err := s.repo.GetQuestionByID(ctx, questionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get question: %w", err)
	}

	// Verify the question belongs to the specified quest
	if question.QuestID != questID {
		return nil, fmt.Errorf("question does not belong to quest")
	}

	// Fetch user progress
	progress, err := s.repo.GetUserProgress(ctx, userID, questID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user progress: %w", err)
	}

	if progress.IsCompleted {
		return nil, fmt.Errorf("quest already completed")
	}

	// Validate answer (case-insensitive, trimmed)
	isCorrect := strings.EqualFold(strings.TrimSpace(answer), strings.TrimSpace(question.CorrectAnswer))

	pointsAwarded := 0
	if isCorrect {
		pointsAwarded = 10
		progress.Score += pointsAwarded

		// Check if the quest is now complete
		questions, _ := s.repo.GetQuestionsByQuestID(ctx, questID)
		totalQuestions := len(questions)

		// Quest is complete when the user has scored points for every question
		// (a production system should track individual answered questions)
		if progress.Score >= totalQuestions*10 {
			progress.IsCompleted = true
			now := time.Now()
			progress.CompletedAt = &now

			// Send a completion notification via the bot
			go s.notifyCompletion(userID, questID, progress.Score)
		}

		// Persist updated progress
		err = s.repo.SaveUserProgress(ctx, progress)
		if err != nil {
			return nil, fmt.Errorf("failed to save progress: %w", err)
		}
	}

	return &model.AnswerResponse{
		Correct:       isCorrect,
		PointsAwarded: pointsAwarded,
		TotalScore:    progress.Score,
		QuestComplete: progress.IsCompleted,
	}, nil
}

func (s *questService) notifyCompletion(userID, questID, score int) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return
	}

	quest, err := s.repo.GetQuestByID(ctx, questID)
	if err != nil {
		return
	}

	s.bot.NotifyQuestCompletion(ctx, user.MaxID, quest.Title, score)
}
