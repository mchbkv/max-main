package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"max-chatbot/internal/model"
	"max-chatbot/internal/repository"

	"github.com/redis/go-redis/v9"
)

type ExhibitService interface {
	GetByID(ctx context.Context, id int) (*model.Exhibit, error)
	GetAll(ctx context.Context, limit, offset int) ([]model.Exhibit, error)
}

type exhibitService struct {
	repo  repository.ExhibitRepository
	redis *redis.Client
}

func NewExhibitService(repo repository.ExhibitRepository, redis *redis.Client) ExhibitService {
	return &exhibitService{
		repo:  repo,
		redis: redis,
	}
}

func (s *exhibitService) GetAll(ctx context.Context, limit, offset int) ([]model.Exhibit, error) {
	return s.repo.GetAll(ctx, limit, offset)
}

func (s *exhibitService) GetByID(ctx context.Context, id int) (*model.Exhibit, error) {
	cacheKey := fmt.Sprintf("exhibit:%d", id)

	val, err := s.redis.Get(ctx, cacheKey).Result()
	if err == nil {
		var exhibit model.Exhibit
		if err := json.Unmarshal([]byte(val), &exhibit); err == nil {
			return &exhibit, nil
		}
	}

	exhibit, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	go func(ex *model.Exhibit) {
		bgCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		data, err := json.Marshal(ex)
		if err == nil {
			s.redis.Set(bgCtx, cacheKey, data, 1*time.Hour)
		}
	}(exhibit)

	return exhibit, nil
}
