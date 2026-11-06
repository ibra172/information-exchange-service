package threat

import (
	"context"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/ibra172/information-exchange-service/internal/apperr"
)

type Service struct{ repository ThreatRepository }

// ThreatRepository определяет операции хранения, необходимые сервису угроз.
// Обновление возвращает сохранённую запись, включая исходное время создания.
type ThreatRepository interface {
	CreateThreat(ctx context.Context, threat *Threat) error
	GetThreat(ctx context.Context, md5 string) (Threat, error)
	UpdateThreat(ctx context.Context, threat Threat) (Threat, error)
}

func NewService(repository ThreatRepository) *Service { return &Service{repository: repository} }

// CreateThreat нормализует MD5 и проверяет поля до обращения к репозиторию.
// Обе даты задаются одним значением UTC с точностью PostgreSQL до микросекунд.
func (s *Service) CreateThreat(ctx context.Context, md5, name, description string) (*Threat, error) {
	md5, err := normalizeMD5(md5)
	if err != nil {
		return nil, err
	}
	name, err = validateFields(name, description)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC().Truncate(time.Microsecond)
	threat := &Threat{MD5: md5, Name: name, Description: description, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateThreat(ctx, threat); err != nil {
		return nil, fmt.Errorf("save threat info in repository: %w", err)
	}
	return threat, nil
}

// GetThreat проверяет MD5 и приводит его к нижнему регистру перед поиском.
func (s *Service) GetThreat(ctx context.Context, md5 string) (Threat, error) {
	md5, err := normalizeMD5(md5)
	if err != nil {
		return Threat{}, err
	}
	threat, err := s.repository.GetThreat(ctx, md5)
	if err != nil {
		return Threat{}, fmt.Errorf("get threat: %w", err)
	}
	return threat, nil
}

// UpdateThreat проверяет новые поля и передаёт их репозиторию с новым временем обновления.
// Время создания сохраняется в БД и возвращается вместе с обновлённой записью.
func (s *Service) UpdateThreat(ctx context.Context, md5, name, description string) (Threat, error) {
	md5, err := normalizeMD5(md5)
	if err != nil {
		return Threat{}, err
	}
	name, err = validateFields(name, description)
	if err != nil {
		return Threat{}, err
	}
	threat, err := s.repository.UpdateThreat(ctx, Threat{
		MD5: md5, Name: name, Description: description,
		UpdatedAt: time.Now().UTC().Truncate(time.Microsecond),
	})
	if err != nil {
		return Threat{}, fmt.Errorf("update threat: %w", err)
	}
	return threat, nil
}

// normalizeMD5 допускает ровно 32 шестнадцатеричных символа в любом регистре
// и возвращает единое представление для хранения и поиска.
func normalizeMD5(md5 string) (string, error) {
	if len(md5) != 32 {
		return "", fmt.Errorf("%w: MD5 must contain 32 hex characters", apperr.ErrInvalidArgument)
	}
	if _, err := hex.DecodeString(md5); err != nil {
		return "", fmt.Errorf("%w: invalid MD5", apperr.ErrInvalidArgument)
	}
	return strings.ToLower(md5), nil
}

// validateFields удаляет пробелы по краям названия и проверяет длины в Unicode-символах.
// Невалидный UTF-8 и нулевой символ отклоняются до SQL: PostgreSQL не хранит NUL в TEXT.
func validateFields(name, description string) (string, error) {
	name = strings.TrimSpace(name)
	if !utf8.ValidString(name) || strings.ContainsRune(name, '\x00') || utf8.RuneCountInString(name) < 1 || utf8.RuneCountInString(name) > 255 {
		return "", fmt.Errorf("%w: name must contain 1 to 255 Unicode characters", apperr.ErrInvalidArgument)
	}
	if !utf8.ValidString(description) || strings.ContainsRune(description, '\x00') || utf8.RuneCountInString(description) > 2000 {
		return "", fmt.Errorf("%w: description must contain at most 2000 Unicode characters", apperr.ErrInvalidArgument)
	}
	return name, nil
}
