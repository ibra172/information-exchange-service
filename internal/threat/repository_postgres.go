package threat

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/ibra172/information-exchange-service/internal/apperr"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool         *pgxpool.Pool
	queryTimeout time.Duration
}

func NewPostgresRepository(pool *pgxpool.Pool, queryTimeout time.Duration) *PostgresRepository {
	return &PostgresRepository{pool: pool, queryTimeout: queryTimeout}
}

// CreateThreat выполняет INSERT без предварительного поиска дубликата.
// Конфликт первичного ключа преобразуется в ErrConflict, в том числе при конкуренции.
// RETURNING возвращает фактически сохранённые значения дат и остальных полей.
func (r *PostgresRepository) CreateThreat(ctx context.Context, threat *Threat) error {
	queryCtx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()
	err := r.pool.QueryRow(queryCtx, `
  INSERT INTO threats (md5, name, description, created_at, updated_at)
  VALUES ($1, $2, $3, $4, $5)
  RETURNING md5, name, description, created_at, updated_at`,
		threat.MD5, threat.Name, threat.Description, threat.CreatedAt, threat.UpdatedAt,
	).Scan(&threat.MD5, &threat.Name, &threat.Description, &threat.CreatedAt, &threat.UpdatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "threats_pkey" {
			return fmt.Errorf("create threat: %w", apperr.ErrConflict)
		}
		return fmt.Errorf("execute create threat query: %w", err)
	}
	threat.CreatedAt = threat.CreatedAt.UTC()
	threat.UpdatedAt = threat.UpdatedAt.UTC()
	return nil
}

// GetThreat читает запись по нормализованному MD5.
// Отсутствие строки преобразуется в ErrNotFound, остальные ошибки сохраняют причину.
func (r *PostgresRepository) GetThreat(ctx context.Context, md5 string) (Threat, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()
	var threat Threat
	err := r.pool.QueryRow(queryCtx, `
  SELECT md5, name, description, created_at, updated_at FROM threats WHERE md5 = $1`, md5,
	).Scan(&threat.MD5, &threat.Name, &threat.Description, &threat.CreatedAt, &threat.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Threat{}, apperr.ErrNotFound
	}
	if err != nil {
		return Threat{}, fmt.Errorf("execute get threat query: %w", err)
	}
	threat.CreatedAt = threat.CreatedAt.UTC()
	threat.UpdatedAt = threat.UpdatedAt.UTC()
	return threat, nil
}

// UpdateThreat одним запросом заменяет название, описание и время обновления.
// MD5 и created_at не изменяются; RETURNING позволяет обойтись без отдельного SELECT.
// Если UPDATE не нашёл строку, возвращается ErrNotFound без создания записи.
func (r *PostgresRepository) UpdateThreat(ctx context.Context, threat Threat) (Threat, error) {
	queryCtx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()
	err := r.pool.QueryRow(queryCtx, `
  UPDATE threats SET name = $2, description = $3, updated_at = $4
  WHERE md5 = $1
  RETURNING md5, name, description, created_at, updated_at`,
		threat.MD5, threat.Name, threat.Description, threat.UpdatedAt,
	).Scan(&threat.MD5, &threat.Name, &threat.Description, &threat.CreatedAt, &threat.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Threat{}, apperr.ErrNotFound
	}
	if err != nil {
		return Threat{}, fmt.Errorf("execute update threat query: %w", err)
	}
	threat.CreatedAt = threat.CreatedAt.UTC()
	threat.UpdatedAt = threat.UpdatedAt.UTC()
	return threat, nil
}
