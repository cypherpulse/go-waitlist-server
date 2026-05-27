package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"waitlistbackend/internal/repository"
	"waitlistbackend/internal/validation"
)

var (
	ErrInvalidEmail   = errors.New("invalid email")
	ErrMissingFields  = errors.New("missing fields")
	ErrDuplicateEmail = errors.New("duplicate email")
)

type WaitlistInput struct {
	Email       string
	UseCase     string
	Frustration string
	ExtraInfo   string
	Source      string
}

type WaitlistService struct {
	repo *repository.WaitlistRepository
}

func NewWaitlistService(repo *repository.WaitlistRepository) *WaitlistService {
	return &WaitlistService{repo: repo}
}

func (s *WaitlistService) AddToWaitlist(ctx context.Context, in WaitlistInput) (string, error) {
	if ctx.Err() != nil {
		return "", ctx.Err()
	}

	in.Email = strings.TrimSpace(in.Email)
	in.UseCase = strings.TrimSpace(in.UseCase)
	in.Frustration = strings.TrimSpace(in.Frustration)
	in.ExtraInfo = strings.TrimSpace(in.ExtraInfo)
	in.Source = strings.TrimSpace(in.Source)

	if in.Email == "" || in.UseCase == "" || in.Frustration == "" {
		return "", ErrMissingFields
	}
	if !validation.IsEmail(in.Email) {
		return "", ErrInvalidEmail
	}

	rec := repository.WaitlistRecord{
		Email:       in.Email,
		UseCase:     in.UseCase,
		Frustration: in.Frustration,
		ExtraInfo:   in.ExtraInfo,
		Source:      in.Source,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.Insert(ctx, rec); err != nil {
		if errors.Is(err, repository.ErrDuplicateEmail) {
			return "", ErrDuplicateEmail
		}
		return "", err
	}

	return "Added to waitlist", nil
}
