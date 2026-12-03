package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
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

// MergeUser moves everything one user belongs to onto another: list memberships, keeping the higher
// role where both are members, and the items they added.
func (s *Store) MergeUser(ctx context.Context, from, to uuid.UUID) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := s.WithTx(tx)
	if err := q.MoveMemberships(ctx, MoveMembershipsParams{FromUser: from, ToUser: to}); err != nil {
		return fmt.Errorf("move memberships: %w", err)
	}
	if err := q.ReassignAddedBy(ctx, ReassignAddedByParams{ToUser: &to, FromUser: &from}); err != nil {
		return fmt.Errorf("reassign items: %w", err)
	}
	return tx.Commit(ctx)
}
