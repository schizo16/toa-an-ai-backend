package repository

import (
	"context"
	"encoding/json"

	"github.com/jackc/pgx/v5/pgxpool"

	"toa-an-ai-backend/internal/domain"
)

type PostgresCaseRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresCaseRepository(pool *pgxpool.Pool) *PostgresCaseRepository {
	return &PostgresCaseRepository{pool: pool}
}

func (r *PostgresCaseRepository) Create(ctx context.Context, c domain.Case) error {
	resultJSON, err := json.Marshal(c.Result)
	if err != nil {
		return err
	}

	_, err = r.pool.Exec(ctx, `
INSERT INTO cases (id, title, party_a, party_b, chat, result)
VALUES ($1, $2, $3, $4, $5, $6)
`, c.ID, c.Title, c.PartyA, c.PartyB, c.Chat, resultJSON)
	return err
}
