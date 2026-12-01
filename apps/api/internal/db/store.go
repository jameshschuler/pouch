package db

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	*Queries
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{Queries: New(pool), pool: pool}
}

func (s *Store) ImportList(ctx context.Context, list CreateListParams, items []CreateItemParams) (CreateListRow, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return CreateListRow{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := s.WithTx(tx)
	created, err := q.CreateList(ctx, list)
	if err != nil {
		return CreateListRow{}, err
	}
	for _, item := range items {
		item.ListID = created.ID
		if _, err := q.CreateItem(ctx, item); err != nil {
			return CreateListRow{}, fmt.Errorf("add %q: %w", item.Title, err)
		}
	}
	return created, tx.Commit(ctx)
}
