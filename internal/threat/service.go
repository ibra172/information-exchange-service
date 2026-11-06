package threat

import (
	"context"
	"fmt"
	"time"
)

type Service struct {
	repository ThreatRepository
}

type ThreatRepository interface {
	CreateThreat(ctx context.Context, threat *Threat) error
	GetThreat(ctx context.Context, md5 string) (Threat, error)
	UpdateThreat(ctx context.Context, threat Threat) error
}

func NewService(threatRepository ThreatRepository) *Service {
	return &Service{
		repository: threatRepository,
	}
}

func (s *Service) CreateThreat(
	ctx context.Context,
	md5, name, description string,
) (*Threat, error) {
	threat := &Threat{
		MD5:         md5,
		Name:        name,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.repository.CreateThreat(ctx, threat); err != nil {
		return nil, fmt.Errorf("save threat info in repository: %w", err)
	}

	return threat, nil
}
