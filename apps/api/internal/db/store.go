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
		if _, err := createItemWithPreview(ctx, q, item); err != nil {
			return CreateListRow{}, fmt.Errorf("add %q: %w", item.Title, err)
		}
	}
	return created, tx.Commit(ctx)
}

func (s *Store) AddItem(ctx context.Context, params CreateItemParams) (Item, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Item{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	item, err := createItemWithPreview(ctx, s.WithTx(tx), params)
	if err != nil {
		return Item{}, err
	}
	return item, tx.Commit(ctx)
}

func (s *Store) EditItem(ctx context.Context, params UpdateItemForMemberParams) (Item, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Item{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := s.WithTx(tx)
	edited, err := q.UpdateItemForMember(ctx, params)
	if err != nil {
		return Item{}, err
	}
	if edited.LinkChanged {
		if err := q.DeleteLinkPreviewJob(ctx, edited.Item.ID); err != nil {
			return Item{}, fmt.Errorf("drop link preview: %w", err)
		}
		if err := enqueuePreview(ctx, q, edited.Item); err != nil {
			return Item{}, err
		}
	}
	return edited.Item, tx.Commit(ctx)
}

// FinishLinkPreview saves a fetched preview unless the job was queued again or claimed by another
// run while the page was being fetched.
func (s *Store) FinishLinkPreview(ctx context.Context, job LinkPreviewJob, preview ApplyLinkPreviewParams) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	q := s.WithTx(tx)
	completed, err := q.CompleteLinkPreviewJob(ctx, CompleteLinkPreviewJobParams{ID: job.ID, LockedUntil: job.LockedUntil})
	if err != nil || completed == 0 {
		return err
	}
	if err := q.ApplyLinkPreview(ctx, preview); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func createItemWithPreview(ctx context.Context, q *Queries, params CreateItemParams) (Item, error) {
	item, err := q.CreateItem(ctx, params)
	if err != nil {
		return Item{}, err
	}
	return item, enqueuePreview(ctx, q, item)
}

func enqueuePreview(ctx context.Context, q *Queries, item Item) error {
	if item.URL == nil {
		return nil
	}
	if err := q.EnqueueLinkPreview(ctx, EnqueueLinkPreviewParams{ItemID: item.ID, URL: *item.URL}); err != nil {
		return fmt.Errorf("queue link preview: %w", err)
	}
	return nil
}

// MergeUser moves everything one user belongs to onto another: list memberships, keeping the higher
// role where both are members, the items they added, and their name unless the other user has one.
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
	if err := q.MoveDisplayName(ctx, MoveDisplayNameParams{FromUser: from, ToUser: to}); err != nil {
		return fmt.Errorf("move display name: %w", err)
	}
	return tx.Commit(ctx)
}
