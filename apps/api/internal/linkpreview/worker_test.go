package linkpreview

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jameshschuler/pouch/apps/api/internal/db"
)

type fakeJobs struct {
	mu       sync.Mutex
	queue    []db.LinkPreviewJob
	claimErr error
	finished map[uuid.UUID]db.ApplyLinkPreviewParams
	retried  map[uuid.UUID]db.RetryLinkPreviewJobParams
	failed   map[uuid.UUID]db.FailLinkPreviewJobParams
}

func newFakeJobs(jobs ...db.LinkPreviewJob) *fakeJobs {
	return &fakeJobs{
		queue:    jobs,
		finished: map[uuid.UUID]db.ApplyLinkPreviewParams{},
		retried:  map[uuid.UUID]db.RetryLinkPreviewJobParams{},
		failed:   map[uuid.UUID]db.FailLinkPreviewJobParams{},
	}
}

func (f *fakeJobs) add(job db.LinkPreviewJob) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queue = append(f.queue, job)
}

func (f *fakeJobs) ClaimLinkPreviewJob(context.Context) (db.LinkPreviewJob, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.claimErr != nil {
		return db.LinkPreviewJob{}, f.claimErr
	}
	if len(f.queue) == 0 {
		return db.LinkPreviewJob{}, pgx.ErrNoRows
	}
	job := f.queue[0]
	f.queue = f.queue[1:]
	return job, nil
}

func (f *fakeJobs) FinishLinkPreview(_ context.Context, job db.LinkPreviewJob, preview db.ApplyLinkPreviewParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.finished[job.ID] = preview
	return nil
}

func (f *fakeJobs) RetryLinkPreviewJob(_ context.Context, arg db.RetryLinkPreviewJobParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.retried[arg.ID] = arg
	return nil
}

func (f *fakeJobs) FailLinkPreviewJob(_ context.Context, arg db.FailLinkPreviewJobParams) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.failed[arg.ID] = arg
	return nil
}

func (f *fakeJobs) DeleteOldLinkPreviewJobs(context.Context) error {
	return nil
}

var now = time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)

func testWorker(jobs Jobs, fetch func(context.Context, string) (Preview, error)) *Worker {
	return &Worker{jobs: jobs, fetch: fetch, now: func() time.Time { return now }, wake: make(chan struct{}, 1)}
}

func newJob(attempts int32) db.LinkPreviewJob {
	return db.LinkPreviewJob{ID: uuid.New(), ItemID: uuid.New(), URL: "https://kinderplanetcompany.com/products/bib", Attempts: attempts}
}

func TestWorkerSavesWhatThePageHas(t *testing.T) {
	job := newJob(1)
	jobs := newFakeJobs(job)
	worker := testWorker(jobs, func(_ context.Context, link string) (Preview, error) {
		return Preview{Title: "Cat print bib", ImageURL: "https://cdn.example/bib.jpg", SiteName: "Kinder Planet Company", Price: &Price{Cents: 1800, Currency: "USD"}}, nil
	})

	worker.RunDue(context.Background())

	got, ok := jobs.finished[job.ID]
	if !ok {
		t.Fatalf("job not finished; retried %v, failed %v", jobs.retried, jobs.failed)
	}
	if got.ItemID != job.ItemID || *got.URL != job.URL || got.Title != "Cat print bib" || *got.ImageURL != "https://cdn.example/bib.jpg" ||
		*got.SiteName != "Kinder Planet Company" || *got.PriceCents != 1800 || *got.Currency != "USD" {
		t.Errorf("saved %+v", got)
	}
}

func TestWorkerSavesAnEmptyPreviewAsIs(t *testing.T) {
	job := newJob(1)
	jobs := newFakeJobs(job)
	worker := testWorker(jobs, func(context.Context, string) (Preview, error) { return Preview{}, nil })

	worker.RunDue(context.Background())

	got := jobs.finished[job.ID]
	if got.ImageURL != nil || got.SiteName != nil || got.PriceCents != nil || got.Currency != nil || got.Title != "" {
		t.Errorf("saved %+v, want nothing filled in", got)
	}
}

func TestWorkerRetriesOrGivesUp(t *testing.T) {
	timeout := &timeoutError{}
	tests := []struct {
		name      string
		attempts  int32
		err       error
		wantRetry time.Duration
		wantFail  bool
	}{
		{"timeout on the first try", 1, timeout, time.Minute, false},
		{"server error on the second try", 2, &StatusError{Code: http.StatusBadGateway}, 10 * time.Minute, false},
		{"rate limited, store asks for longer", 1, &StatusError{Code: http.StatusTooManyRequests, RetryAfter: 5 * time.Minute}, 5 * time.Minute, false},
		{"rate limited, store asks for less", 3, &StatusError{Code: http.StatusTooManyRequests, RetryAfter: time.Second}, time.Hour, false},
		{"fourth try fails", 4, timeout, 0, true},
		{"not found", 1, &StatusError{Code: http.StatusNotFound}, 0, true},
		{"forbidden", 1, &StatusError{Code: http.StatusForbidden}, 0, true},
		{"private address", 1, ErrBlockedAddress, 0, true},
		{"not a web page", 1, ErrNotWebPage, 0, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			job := newJob(tt.attempts)
			jobs := newFakeJobs(job)
			worker := testWorker(jobs, func(context.Context, string) (Preview, error) { return Preview{}, tt.err })

			worker.RunDue(context.Background())

			if failed, ok := jobs.failed[job.ID]; ok != tt.wantFail || (ok && *failed.LastError != tt.err.Error()) {
				t.Errorf("failed = %v (%+v), want %v", ok, failed, tt.wantFail)
			}
			retried, ok := jobs.retried[job.ID]
			if ok == tt.wantFail || (ok && (!retried.RunAfter.Equal(now.Add(tt.wantRetry)) || *retried.LastError != tt.err.Error())) {
				t.Errorf("retried = %v (%+v), want run after %s", ok, retried, tt.wantRetry)
			}
		})
	}
}

func TestWorkerRunsEveryDueJob(t *testing.T) {
	first, second := newJob(1), newJob(1)
	jobs := newFakeJobs(first, second)
	worker := testWorker(jobs, func(context.Context, string) (Preview, error) { return Preview{Title: "Rings"}, nil })

	worker.RunDue(context.Background())

	if len(jobs.finished) != 2 || len(jobs.queue) != 0 {
		t.Errorf("finished %d jobs with %d left, want 2 and 0", len(jobs.finished), len(jobs.queue))
	}
}

func TestWorkerLeavesTheJobWhenShuttingDown(t *testing.T) {
	job := newJob(1)
	jobs := newFakeJobs(job)
	ctx, cancel := context.WithCancel(context.Background())
	worker := testWorker(jobs, func(context.Context, string) (Preview, error) {
		cancel()
		return Preview{}, context.Canceled
	})

	worker.RunDue(ctx)

	if len(jobs.finished)+len(jobs.retried)+len(jobs.failed) != 0 {
		t.Errorf("job was marked; its lock should run out so another start picks it up")
	}
}

func TestWorkerStopsWhenItCannotClaim(t *testing.T) {
	jobs := newFakeJobs(newJob(1))
	jobs.claimErr = errors.New("connection refused")
	calls := 0
	worker := testWorker(jobs, func(context.Context, string) (Preview, error) {
		calls++
		return Preview{}, nil
	})

	worker.RunDue(context.Background())

	if calls != 0 {
		t.Errorf("fetched %d times, want 0", calls)
	}
}

func TestWorkerRunWakesOnRequest(t *testing.T) {
	jobs := newFakeJobs()
	fetched := make(chan string, 1)
	worker := testWorker(jobs, func(_ context.Context, link string) (Preview, error) {
		fetched <- link
		return Preview{}, nil
	})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		worker.Run(ctx)
		close(done)
	}()

	jobs.add(newJob(1))
	worker.Wake()

	select {
	case <-fetched:
	case <-time.After(5 * time.Second):
		t.Error("worker did not wake up for the new job")
	}
	cancel()
	<-done
}

type timeoutError struct{}

func (*timeoutError) Error() string   { return "i/o timeout" }
func (*timeoutError) Timeout() bool   { return true }
func (*timeoutError) Temporary() bool { return true }
