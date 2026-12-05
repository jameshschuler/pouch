package linkpreview

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

const (
	pollInterval    = 30 * time.Second
	cleanupInterval = 24 * time.Hour
	maxAttempts     = 4
)

var retryWaits = []time.Duration{time.Minute, 10 * time.Minute, time.Hour}

type Jobs interface {
	ClaimLinkPreviewJob(ctx context.Context) (db.LinkPreviewJob, error)
	FinishLinkPreview(ctx context.Context, job db.LinkPreviewJob, preview db.ApplyLinkPreviewParams) error
	RetryLinkPreviewJob(ctx context.Context, arg db.RetryLinkPreviewJobParams) error
	FailLinkPreviewJob(ctx context.Context, arg db.FailLinkPreviewJobParams) error
	DeleteOldLinkPreviewJobs(ctx context.Context) error
}

type Worker struct {
	jobs  Jobs
	fetch func(ctx context.Context, link string) (Preview, error)
	now   func() time.Time
	wake  chan struct{}
}

func NewWorker(jobs Jobs, fetcher *Fetcher) *Worker {
	return &Worker{jobs: jobs, fetch: fetcher.Fetch, now: time.Now, wake: make(chan struct{}, 1)}
}

func (w *Worker) Wake() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Worker) Run(ctx context.Context) {
	poll := time.NewTicker(pollInterval)
	defer poll.Stop()
	cleanup := time.NewTicker(cleanupInterval)
	defer cleanup.Stop()

	for {
		w.RunDue(ctx)
		select {
		case <-ctx.Done():
			return
		case <-cleanup.C:
			if err := w.jobs.DeleteOldLinkPreviewJobs(ctx); err != nil {
				slog.Error("delete old link preview jobs", "err", err)
			}
		case <-w.wake:
		case <-poll.C:
		}
	}
}

func (w *Worker) RunDue(ctx context.Context) {
	for ctx.Err() == nil {
		job, err := w.jobs.ClaimLinkPreviewJob(ctx)
		if errors.Is(err, pgx.ErrNoRows) {
			return
		}
		if err != nil {
			slog.Error("claim link preview job", "err", err)
			return
		}
		if err := w.run(ctx, job); err != nil {
			slog.Error("save link preview", "job", job.ID, "err", err)
		}
	}
}

func (w *Worker) run(ctx context.Context, job db.LinkPreviewJob) error {
	preview, err := w.fetch(ctx, job.URL)
	if ctx.Err() != nil {
		return nil
	}
	if err == nil {
		return w.jobs.FinishLinkPreview(ctx, job, applyParams(job, preview))
	}
	reason := err.Error()
	if wait, ok := retryWait(err, job.Attempts); ok {
		return w.jobs.RetryLinkPreviewJob(ctx, db.RetryLinkPreviewJobParams{ID: job.ID, LockedUntil: job.LockedUntil, RunAfter: w.now().Add(wait), LastError: &reason})
	}
	return w.jobs.FailLinkPreviewJob(ctx, db.FailLinkPreviewJobParams{ID: job.ID, LockedUntil: job.LockedUntil, LastError: &reason})
}

func retryWait(err error, attempts int32) (time.Duration, bool) {
	if attempts >= maxAttempts || errors.Is(err, ErrBlockedAddress) || errors.Is(err, ErrNotWebPage) {
		return 0, false
	}
	wait := retryWaits[min(int(attempts), len(retryWaits))-1]
	var statusErr *StatusError
	if errors.As(err, &statusErr) {
		if statusErr.Code != http.StatusTooManyRequests && statusErr.Code < 500 {
			return 0, false
		}
		wait = max(wait, statusErr.RetryAfter)
	}
	return wait, true
}

func applyParams(job db.LinkPreviewJob, preview Preview) db.ApplyLinkPreviewParams {
	params := db.ApplyLinkPreviewParams{
		ItemID:   job.ItemID,
		URL:      &job.URL,
		Title:    preview.Title,
		ImageURL: optional(preview.ImageURL),
		SiteName: optional(preview.SiteName),
	}
	if preview.Price != nil {
		params.PriceCents = &preview.Price.Cents
		params.Currency = &preview.Price.Currency
	}
	return params
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
