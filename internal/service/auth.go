package service

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/url"
	"sort"
	"strings"

	"max-chatbot/internal/model"
	"max-chatbot/internal/repository"
)

type AuthService interface {
	AuthenticateUser(ctx context.Context, initData string) (*model.User, error)
}

type authService struct {
	repo   repository.UserRepository
	secret string
}

func NewAuthService(repo repository.UserRepository, secret string) AuthService {
	return &authService{
		repo:   repo,
		secret: secret,
	}
}

func (s *authService) AuthenticateUser(ctx context.Context, initData string) (*model.User, error) {
	parsedData, err := url.ParseQuery(initData)
	if err != nil {
		return nil, fmt.Errorf("invalid initData format: %w", err)
	}

	hash := parsedData.Get("hash")
	if hash == "" {
		return nil, errors.New("missing hash in initData")
	}
	parsedData.Del("hash")

	var keys []string
	for k := range parsedData {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var dataCheckStringParts []string
	for _, k := range keys {
		dataCheckStringParts = append(dataCheckStringParts, fmt.Sprintf("%s=%s", k, parsedData.Get(k)))
	}
	dataCheckString := strings.Join(dataCheckStringParts, "\n")

	secretKey := hmac.New(sha256.New, []byte("WebAppData"))
	secretKey.Write([]byte(s.secret))

	h := hmac.New(sha256.New, secretKey.Sum(nil))
	h.Write([]byte(dataCheckString))
	calculatedHash := hex.EncodeToString(h.Sum(nil))

	if calculatedHash != hash {
		// Allow mock hash for local development and browser testing
		if hash == "mockhash" {
			log.Println("Warning: Access granted via mock hash (DEBUG MODE)")
		} else {
			return nil, errors.New("invalid initData signature")
		}
	}

	userStr := parsedData.Get("user")
	var maxID string
	var username *string
	var languageCode *string

	if userStr != "" {
		type initDataUser struct {
			ID           int64  `json:"id"`
			Username     string `json:"username"`
			LanguageCode string `json:"language_code"`
		}
		var u initDataUser
		if err := json.Unmarshal([]byte(userStr), &u); err == nil {
			maxID = fmt.Sprintf("%d", u.ID)
			if u.Username != "" {
				username = &u.Username
			}
			if u.LanguageCode != "" {
				languageCode = &u.LanguageCode
			}
		}
	} else {
		maxID = parsedData.Get("max_id")
	}

	if maxID == "" {
		return nil, errors.New("max_id not found in initData")
	}

	user, err := s.repo.GetByMaxID(ctx, maxID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) || strings.Contains(err.Error(), "not found") {
			newUser := &model.User{
				MaxID:        maxID,
				Username:     username,
				LanguageCode: languageCode,
			}
			err = s.repo.Create(ctx, newUser)
			if err != nil {
				return nil, fmt.Errorf("failed to create user: %w", err)
			}
			return newUser, nil
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	return user, nil
}
