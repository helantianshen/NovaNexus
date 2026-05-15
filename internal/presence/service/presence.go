package service

import (
	"context"

	"github.com/novanexus/novanexus/internal/presence/model"
	"github.com/novanexus/novanexus/internal/presence/repo"
)

type PresenceService struct {
	repo *repo.PresenceRepo
}

func NewPresenceService(r *repo.PresenceRepo) *PresenceService {
	return &PresenceService{repo: r}
}

func (s *PresenceService) Online(ctx context.Context, userID int64) error {
	return s.repo.SetOnline(ctx, userID)
}

func (s *PresenceService) Offline(ctx context.Context, userID int64) error {
	return s.repo.SetOffline(ctx, userID)
}

func (s *PresenceService) GetStatus(ctx context.Context, userID int64) (*model.UserStatus, error) {
	online, err := s.repo.IsOnline(ctx, userID)
	if err != nil {
		return nil, err
	}
	lastOnline, _ := s.repo.GetLastOnline(ctx, userID)
	return &model.UserStatus{
		UserID:     userID,
		IsOnline:   online,
		LastOnline: lastOnline,
	}, nil
}

func (s *PresenceService) BatchGetStatus(ctx context.Context, userIDs []int64) (map[int64]bool, error) {
	return s.repo.BatchIsOnline(ctx, userIDs)
}
