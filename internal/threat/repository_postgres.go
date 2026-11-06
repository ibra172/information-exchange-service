package threat

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresRepository struct {
	pool         *pgxpool.Pool
	queryTimeout time.Duration
}

func NewPostgresRepository(
	pool *pgxpool.Pool,
	queryTimeout time.Duration,
) *PostgresRepository {
	return &PostgresRepository{
		pool:         pool,
		queryTimeout: queryTimeout,
	}
}

func (r *PostgresRepository) CreateThreat(ctx context.Context, threat *Threat) error {
	queryCtx, cancel := context.WithTimeout(ctx, r.queryTimeout)
	defer cancel()

	query := `
	INSERT INTO threats (
		md5, name, description,
		created_at, updated_at
	)
	VALUES ($1, $2, $3, $4, $5)
	`

	_, err := r.pool.Exec(
		queryCtx,
		query,
		threat.MD5,
		threat.Name,
		threat.Description,
		threat.CreatedAt,
		threat.UpdatedAt,
	)
	if err != nil {
		return fmt.Errorf("execute create threat query: %w", err)
	}

	return nil
}
