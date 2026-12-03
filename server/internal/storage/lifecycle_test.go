package storage

import (
	"context"
	"database/sql"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"phyexp/server/internal/domain"
)

func TestExpiryLifecycleAndAggregateIsolation(t *testing.T) {
	ctx := context.Background()
	dir := t.TempDir()
	now := time.Date(2026, 12, 3, 15, 59, 57, 0, time.UTC)
	clock := func() time.Time { return now }
	q, err := openAt(dir, nil, clock)
	if err != nil {
		t.Fatal(err)
	}
	const owner = "guest:synthetic"
	p := domain.Payload{ExperimentID: "oscilloscope"}
	job, err := q.CreateRequest(ctx, owner, "req", "fingerprint", p, []domain.Image{{Name: "original_01.jpg", Content: []byte("test")}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = q.CreateRequest(ctx, owner, "req", "fingerprint", p, nil); err != nil {
		t.Fatal(err)
	}
	if err = q.Pageview(ctx, "event1", "visitor1"); err != nil {
		t.Fatal(err)
	}
	if err = q.Pageview(ctx, "event1", "visitor1"); err != nil {
		t.Fatal(err)
	}
	if err = q.Pageview(ctx, "event2", "visitor1"); err != nil {
		t.Fatal(err)
	}
	now = now.Add(5 * time.Second)
	if err = q.Pageview(ctx, "event3", "visitor1"); err != nil {
		t.Fatal(err)
	}
	if err = q.claim(ctx, job.ID, job.CreatedAt, "mcp"); err != nil {
		t.Fatal(err)
	}
	if err = q.archive(job.ID, domain.ReportArtifacts{PDF: []byte("%PDF"), SourceZIP: []byte("zip")}); err != nil {
		t.Fatal(err)
	}
	if err = q.finish(ctx, job.ID, "mcp", nil, 250*time.Millisecond, now); err != nil {
		t.Fatal(err)
	}
	atFinish, err := q.Job(ctx, job.ID, owner)
	if err != nil || atFinish.ExpiresAt == nil || !atFinish.ExpiresAt.Equal(now.Add(retention)) {
		t.Fatal(atFinish, err)
	}
	active, err := q.Create(ctx, owner, p, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = q.Close(); err != nil {
		t.Fatal(err)
	}
	now = atFinish.ExpiresAt.Add(-time.Millisecond)
	q, err = openAt(dir, nil, clock)
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	_, openFile, err := q.OpenArtifact(ctx, job.ID, owner, "pdf")
	if err != nil {
		t.Fatal(err)
	}
	defer openFile.Close()
	now = now.Add(time.Millisecond)
	if _, err = q.Job(ctx, job.ID, owner); !errors.Is(err, ErrNotFound) {
		t.Fatal("visible at deadline", err)
	}
	if _, _, err = q.OpenArtifact(ctx, job.ID, owner, "source"); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	session, err := q.Session(ctx, owner)
	if err != nil || len(session.Jobs) != 1 || session.Jobs[0].ID != active.ID {
		t.Fatal(session, err)
	}
	newJob, err := q.CreateRequest(ctx, owner, "req", "new", p, nil)
	if err != nil || newJob.ID == job.ID {
		t.Fatal(newJob, err)
	}
	if err = q.sweep(ctx); err != nil {
		t.Fatal(err)
	}
	b, err := io.ReadAll(openFile)
	if err != nil || string(b) != "%PDF" {
		t.Fatal(string(b), err)
	}
	for _, name := range []string{"reports/" + job.ID + ".pdf", "reports/" + job.ID + ".typ.zip", "original-images/" + job.ID} {
		if _, err = os.Stat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
			t.Fatal("not erased", name, err)
		}
	}
	for _, query := range []string{"SELECT COUNT(*) FROM jobs WHERE id=?", "SELECT COUNT(*) FROM mcp_requests WHERE job_id=?"} {
		var n int
		if err = q.db.QueryRow(query, job.ID).Scan(&n); err != nil || n != 0 {
			t.Fatal(query, n, err)
		}
	}
	replay, err := q.FindRequest(ctx, owner, "req", "new")
	if err != nil || replay.ID != newJob.ID {
		t.Fatal(replay, err)
	}
	stats, err := q.Stats(ctx, 7)
	if err != nil {
		t.Fatal(err)
	}
	total := stats.Total
	if len(stats.Daily) != 3 || stats.Daily[0].UV != 1 || stats.Daily[1].UV != 1 || total.PV != 3 || total.UV != 2 || total.Submitted != 3 || total.Done != 1 || total.Sources["mcp"] != 3 || total.Experiments["oscilloscope"] != 3 || *total.AverageWaitMS != 5000 || *total.AverageCompileMS != 250 {
		t.Fatalf("%+v", stats)
	}
}

func TestLegacyDeadlinesAndQuotaMigration(t *testing.T) {
	dir := t.TempDir()
	now := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	owner := Token(32)
	db, err := sql.Open("sqlite", filepath.Join(dir, "reports.sqlite3"))
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec("CREATE TABLE jobs(seq INTEGER PRIMARY KEY,id TEXT UNIQUE,user_id TEXT,day TEXT,payload TEXT,status TEXT,progress INTEGER DEFAULT 0,stage TEXT,error TEXT,created_at TEXT)")
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{Token(16), Token(16), Token(16)}
	for i, status := range []string{"done", "failed", "queued"} {
		if _, err = db.Exec("INSERT INTO jobs(id,user_id,day,payload,status,stage,created_at) VALUES(?,?,?,?,?,?,?)", ids[i], owner, statsDay(now), `{"experimentId":"legacy"}`, status, "", now.Add(-48*time.Hour).Format(time.RFC3339)); err != nil {
			t.Fatal(err)
		}
	}
	db.Close()
	if err = os.Mkdir(filepath.Join(dir, "reports"), 0700); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "reports", ids[0]+".pdf")
	if err = os.WriteFile(path, []byte("pdf"), 0600); err != nil {
		t.Fatal(err)
	}
	finished := now.Add(-12 * time.Hour)
	if err = os.Chtimes(path, finished, finished); err != nil {
		t.Fatal(err)
	}
	q, err := openAt(dir, nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	job, err := q.Job(ctx, ids[0], owner)
	if err != nil || !job.FinishedAt.Equal(finished) {
		t.Fatal(job, err)
	}
	if _, err = q.Job(ctx, ids[1], owner); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	session, err := q.Session(ctx, owner)
	if err != nil || len(session.Jobs) != 2 || session.UsedToday != 3 {
		t.Fatal(session, err)
	}
	stats, err := q.Stats(ctx, 7)
	if err != nil || stats.Total.Submitted != 0 || stats.Total.Done != 0 {
		t.Fatal(stats, err)
	}
	q.Close()
	if err = os.Chtimes(path, now, now); err != nil {
		t.Fatal(err)
	}
	now = finished.Add(retention)
	q, err = openAt(dir, nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	if _, err = q.Job(ctx, ids[0], owner); !errors.Is(err, ErrNotFound) {
		t.Fatal("restart renewed deadline", err)
	}
}

func TestRetryAfterPartialCleanup(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	q, err := openAt(t.TempDir(), nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	user := Token(32)
	j, err := q.Create(ctx, user, domain.Payload{ExperimentID: "sample"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err = q.finish(ctx, j.ID, "web", errors.New("error details"), 0, now); err != nil {
		t.Fatal(err)
	}
	scratch := filepath.Join(q.dir, "work", j.ID)
	if err = os.Mkdir(scratch, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(scratch, "data.json"), []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	now = now.Add(retention)
	blocker := filepath.Join(q.dir, "reports", j.ID+".pdf")
	if err = os.Mkdir(blocker, 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(blocker, "file"), []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	if err = q.sweep(ctx); err == nil {
		t.Fatal("expected deletion error")
	}
	if _, err = q.Job(ctx, j.ID, user); !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
	if err = os.RemoveAll(blocker); err != nil {
		t.Fatal(err)
	}
	if err = q.sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(scratch); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("job scratch survived", err)
	}
	var n int
	if err = q.db.QueryRow("SELECT COUNT(*) FROM jobs").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
	stats, err := q.Stats(ctx, 30)
	if err != nil || stats.Total.Failed != 1 || stats.Total.AverageCompileMS != nil {
		t.Fatal(stats, err)
	}
}

func TestTaskPaginationAcrossCleanupAndNewSubmissions(t *testing.T) {
	ctx := context.Background()
	now := time.Now()
	q, err := openAt(t.TempDir(), nil, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	defer q.Close()
	owner := Token(32)
	p := domain.Payload{ExperimentID: "oscilloscope"}
	var jobs []domain.Job
	for range 23 {
		j, err := q.Create(ctx, owner, p, nil)
		if err != nil {
			t.Fatal(err)
		}
		jobs = append(jobs, j)
	}
	first, err := q.Session(ctx, owner)
	if err != nil || len(first.Jobs) != 20 || first.Jobs[0].ID != jobs[22].ID || first.NextBefore <= 0 {
		t.Fatal(first, err)
	}
	// The task defining the cursor may expire before the next click.
	if err = q.finish(ctx, jobs[3].ID, "web", nil, 0, now); err != nil {
		t.Fatal(err)
	}
	now = now.Add(retention)
	if err = q.sweep(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err = q.Create(ctx, owner, p, nil); err != nil {
		t.Fatal(err)
	}
	second, err := q.SessionPage(ctx, owner, first.NextBefore)
	if err != nil || len(second.Jobs) != 3 || second.NextBefore != 0 || second.Jobs[0].ID != jobs[2].ID || second.Jobs[2].ID != jobs[0].ID {
		t.Fatal(second, err)
	}
}
