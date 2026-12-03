package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Pool struct {
	*pgxpool.Pool
}

func NewPool(
	ctx context.Context,
	databaseURL string,
) (*Pool, error) {
	pool, err := pgxpool.New(ctx, databaseURL)

	// Uncomment if you don't have a vpn connection
	// if err := pool.Ping(ctx); err != nil {
	// 	return nil, fmt.Errorf("ping pool: %w", err)
	// }

	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	return &Pool{pool}, nil
}
