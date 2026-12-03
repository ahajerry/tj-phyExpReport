package storage

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"phyexp/server/internal/domain"
	"strings"
	"sync"
	"syscall"
	"time"
	_ "time/tzdata"
)

var ErrQuota = errors.New("今天的报告生成次数已用完，请明天再试")
var ErrNotFound = errors.New("任务不存在或已过期")
var ErrRequestConflict = errors.New("同一请求编号已用于不同的报告数据")

type RenderFunc func(context.Context, domain.Payload, string, func(int, string)) (domain.ReportArtifacts, error)
type Queue struct {
	db     *sql.DB
	dir    string
	lock   *os.File
	wake   chan struct{}
	cancel context.CancelFunc
	wg     sync.WaitGroup
	render RenderFunc
	now    func() time.Time
}

func Token(bytes int) string {
	b := make([]byte, bytes)
	if _, e := rand.Read(b); e != nil {
		panic(e)
	}
	return hex.EncodeToString(b)
}
func Open(dir string, render RenderFunc) (q *Queue, err error) {
	return openAt(dir, render, time.Now)
}
func openAt(dir string, render RenderFunc, now func() time.Time) (q *Queue, err error) {
	dir, err = filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	for _, d := range []string{"reports", "original-images", "work"} {
		if err = os.MkdirAll(filepath.Join(dir, d), 0700); err != nil {
			return nil, err
		}
	}
	lock, err := os.OpenFile(filepath.Join(dir, "server.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(lock.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		lock.Close()
		return nil, fmt.Errorf("数据目录已有运行中的 Go 服务: %w", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, "reports.sqlite3"))
	if err != nil {
		lock.Close()
		return nil, err
	}
	db.SetMaxOpenConns(1)
	q = &Queue{db: db, dir: dir, lock: lock, wake: make(chan struct{}, 1), render: render, now: now}
	defer func() {
		if err != nil {
			db.Close()
			lock.Close()
		}
	}()
	_, err = db.Exec(`PRAGMA secure_delete=ON; PRAGMA busy_timeout=5000; PRAGMA journal_mode=WAL;
CREATE TABLE IF NOT EXISTS jobs(seq INTEGER PRIMARY KEY AUTOINCREMENT,id TEXT NOT NULL UNIQUE,user_id TEXT NOT NULL,day TEXT NOT NULL,payload TEXT NOT NULL,status TEXT NOT NULL,progress INTEGER NOT NULL DEFAULT 0,stage TEXT NOT NULL,error TEXT,created_at TEXT NOT NULL);
CREATE INDEX IF NOT EXISTS jobs_user_day ON jobs(user_id,day);
CREATE TABLE IF NOT EXISTS mcp_requests(user_id TEXT NOT NULL, request_id TEXT NOT NULL, fingerprint TEXT NOT NULL, job_id TEXT NOT NULL, PRIMARY KEY(user_id,request_id));
CREATE TABLE IF NOT EXISTS mcp_guests(digest BLOB PRIMARY KEY);
CREATE TABLE IF NOT EXISTS mcp_guest_issuance(window INTEGER NOT NULL, source TEXT NOT NULL, count INTEGER NOT NULL, PRIMARY KEY(window,source));
CREATE INDEX IF NOT EXISTS jobs_guest_day ON jobs(day) WHERE user_id GLOB 'guest:*';
CREATE INDEX IF NOT EXISTS jobs_guest_pending ON jobs(status) WHERE user_id GLOB 'guest:*';
UPDATE jobs SET status='queued',progress=0,stage='等待重新编译' WHERE status='running';`)
	if err != nil {
		return nil, err
	}
	if err = q.migrate(); err != nil {
		return nil, err
	}
	if err = q.sweep(context.Background()); err != nil {
		log.Printf("清理过期任务: %v", err)
	}
	if err = q.removeOrphans(); err != nil {
		log.Printf("清理孤立产物: %v", err)
	}
	return q, nil
}
func (q *Queue) Start() {
	ctx, cancel := context.WithCancel(context.Background())
	q.cancel = cancel
	q.wg.Add(2)
	go func() { defer q.wg.Done(); q.maintain(ctx) }()
	go func() { defer q.wg.Done(); q.work(ctx) }()
}
func (q *Queue) Close() error {
	if q.cancel != nil {
		q.cancel()
	}
	q.wg.Wait()
	e := q.db.Close()
	q.lock.Close()
	return e
}
func (q *Queue) Create(ctx context.Context, user string, p domain.Payload, images []domain.Image) (domain.Job, error) {
	return q.create(ctx, user, "", "", p, images)
}

type requestLookup interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func lookupRequest(ctx context.Context, db requestLookup, user, requestID, fingerprint string, now int64) (string, error) {
	var id, saved string
	err := db.QueryRowContext(ctx, "SELECT job_id,fingerprint FROM mcp_requests r JOIN jobs j ON j.id=r.job_id WHERE r.user_id=? AND request_id=? AND (expires_ms IS NULL OR expires_ms>?)", user, requestID, now).Scan(&id, &saved)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err == nil && saved != fingerprint {
		return "", ErrRequestConflict
	}
	return id, err
}

func (q *Queue) FindRequest(ctx context.Context, user, requestID, fingerprint string) (domain.Job, error) {
	tx, err := q.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return domain.Job{}, err
	}
	defer tx.Rollback()
	now := q.now().UnixMilli()
	id, err := lookupRequest(ctx, tx, user, requestID, fingerprint, now)
	if err != nil || id == "" {
		return domain.Job{}, err
	}
	return q.readJob(ctx, tx, id, user, now)
}

func (q *Queue) CreateRequest(ctx context.Context, user, requestID, fingerprint string, p domain.Payload, images []domain.Image) (domain.Job, error) {
	return q.create(ctx, user, requestID, fingerprint, p, images)
}

func (q *Queue) create(ctx context.Context, user, requestID, fingerprint string, p domain.Payload, images []domain.Image) (job domain.Job, err error) {
	id := Token(16)
	payload, err := json.Marshal(p)
	if err != nil {
		return job, err
	}
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return job, err
	}
	defer tx.Rollback()
	created := q.now()
	if requestID != "" {
		existing, err := lookupRequest(ctx, tx, user, requestID, fingerprint, created.UnixMilli())
		if err != nil {
			return job, err
		}
		if existing != "" {
			return q.readJob(ctx, tx, existing, user, created.UnixMilli())
		}
	}
	day := statsDay(created)
	used, limit := 0, 50
	if strings.HasPrefix(user, guestPrefix) {
		limit = 10
		if err = checkGuestQueue(ctx, tx, day); err != nil {
			return job, err
		}
	}
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(SUM(count),0) FROM quota_usage WHERE user_id=? AND day=?", user, day).Scan(&used); err != nil {
		return job, err
	}
	if used >= limit {
		return job, ErrQuota
	}
	archive := filepath.Join(q.dir, "original-images", id)
	committed := false
	defer func() {
		if !committed && len(images) > 0 {
			os.RemoveAll(archive)
		}
	}()
	if len(images) > 0 {
		if err = os.Mkdir(archive, 0700); err != nil {
			return job, err
		}
		for _, im := range images {
			if filepath.Base(im.Name) != im.Name || im.Name == "." || im.Name == ".." {
				return job, fmt.Errorf("无效图片文件名")
			}
			if err = os.WriteFile(filepath.Join(archive, im.Name), im.Content, 0600); err != nil {
				return job, err
			}
		}
	}
	source := "web"
	if requestID != "" || strings.HasPrefix(user, "mcp:") || strings.HasPrefix(user, guestPrefix) {
		source = "mcp"
	}
	if _, err = tx.ExecContext(ctx, `INSERT INTO quota_usage(day,user_id,count) VALUES (?,?,1) ON CONFLICT(day,user_id) DO UPDATE SET count=count+1`, day, user); err != nil {
		return job, err
	}
	if err = metric(ctx, tx, day, "submitted", "", 1); err != nil {
		return job, err
	}
	if err = metric(ctx, tx, day, "experiment", p.ExperimentID, 1); err != nil {
		return job, err
	}
	if err = metric(ctx, tx, day, "source", source, 1); err != nil {
		return job, err
	}
	_, err = tx.ExecContext(ctx, "INSERT INTO jobs(id,user_id,day,payload,status,stage,created_at,source) VALUES(?,?,?,?,?,?,?,?)", id, user, day, string(payload), "queued", "正在排队", created.Format(time.RFC3339Nano), source)
	if err != nil {
		return job, err
	}
	if requestID != "" {
		if _, err = tx.ExecContext(ctx, "INSERT INTO mcp_requests(user_id,request_id,fingerprint,job_id) VALUES(?,?,?,?) ON CONFLICT(user_id,request_id) DO UPDATE SET fingerprint=excluded.fingerprint,job_id=excluded.job_id", user, requestID, fingerprint, id); err != nil {
			return job, err
		}
	}
	if err = tx.Commit(); err != nil {
		return job, err
	}
	committed = true
	select {
	case q.wake <- struct{}{}:
	default:
	}
	return q.Job(ctx, id, user)
}
func (q *Queue) Job(ctx context.Context, id, user string) (domain.Job, error) {
	return q.readJob(ctx, q.db, id, user, q.now().UnixMilli())
}

const jobSelect = `SELECT j.seq,j.id,json_extract(j.payload,'$.experimentId'),j.status,j.progress,j.stage,j.error,j.created_at,j.started_ms,j.finished_ms,j.expires_ms,
CASE WHEN j.status='queued' THEN (SELECT count(*) FROM jobs pending WHERE pending.seq<j.seq AND pending.status IN ('queued','running')) ELSE 0 END
FROM jobs j WHERE (j.expires_ms IS NULL OR j.expires_ms>?) AND j.user_id=?`

func (q *Queue) readJob(ctx context.Context, db requestLookup, id, user string, now int64) (domain.Job, error) {
	_, j, err := q.scanJob(db.QueryRowContext(ctx, jobSelect+" AND j.id=?", now, user, id))
	if errors.Is(err, sql.ErrNoRows) {
		err = ErrNotFound
	}
	return j, err
}
func (q *Queue) scanJob(row interface{ Scan(...any) error }) (int64, domain.Job, error) {
	var j domain.Job
	var seq int64
	var started, finished, expires sql.NullInt64
	if err := row.Scan(&seq, &j.ID, &j.ExperimentID, &j.Status, &j.Progress, &j.Stage, &j.Error, &j.CreatedAt, &started, &finished, &expires, &j.QueueAhead); err != nil {
		return 0, j, err
	}
	j.StartedAt, j.FinishedAt, j.ExpiresAt = timestamp(started), timestamp(finished), timestamp(expires)
	if !validJobID.MatchString(j.ID) {
		return seq, j, fmt.Errorf("无效任务编号")
	}
	entries, e := os.ReadDir(filepath.Join(q.dir, "original-images", j.ID))
	if e != nil && !os.IsNotExist(e) {
		return seq, j, e
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			j.ImageCount++
		}
	}
	return seq, j, nil
}
func (q *Queue) Session(ctx context.Context, user string) (domain.Session, error) {
	return q.SessionPage(ctx, user, 0)
}
func (q *Queue) SessionPage(ctx context.Context, user string, before int64) (domain.Session, error) {
	s := domain.Session{UserID: user[:min(len(user), 8)], DailyLimit: 50, Jobs: []domain.Job{}}
	if e := q.db.QueryRowContext(ctx, "SELECT COALESCE(SUM(count),0) FROM quota_usage WHERE user_id=? AND day=?", user, statsDay(q.now())).Scan(&s.UsedToday); e != nil {
		return s, e
	}
	if e := q.db.QueryRowContext(ctx, "SELECT COUNT(*) FROM jobs WHERE status IN ('queued','running')").Scan(&s.QueueAhead); e != nil {
		return s, e
	}
	query := jobSelect
	args := []any{q.now().UnixMilli(), user}
	if before != 0 {
		query += " AND j.seq < ?"
		args = append(args, before)
	}
	rows, e := q.db.QueryContext(ctx, query+" ORDER BY j.seq DESC LIMIT 21", args...)
	if e != nil {
		return s, e
	}
	defer rows.Close()
	var last int64
	for rows.Next() {
		if len(s.Jobs) == 20 {
			s.NextBefore = last
			break
		}
		seq, job, e := q.scanJob(rows)
		if e != nil {
			return s, e
		}
		last = seq
		s.Jobs = append(s.Jobs, job)
	}
	if e := rows.Err(); e != nil {
		return s, e
	}
	return s, nil
}
func (q *Queue) OpenArtifact(ctx context.Context, id, user, kind string) (domain.Job, *os.File, error) {
	j, err := q.Job(ctx, id, user)
	if err != nil {
		return j, nil, err
	}
	if j.Status != "done" {
		return j, nil, ErrNotFound
	}
	suffix := ".pdf"
	switch kind {
	case "source":
		suffix = ".typ.zip"
	case "pdf":
	default:
		return j, nil, ErrNotFound
	}
	f, err := os.Open(filepath.Join(q.dir, "reports", id+suffix))
	if errors.Is(err, os.ErrNotExist) {
		err = ErrNotFound
	}
	if err == nil && j.ExpiresAt != nil && !q.now().Before(*j.ExpiresAt) {
		f.Close()
		return j, nil, ErrNotFound
	}
	return j, f, err
}
func (q *Queue) work(ctx context.Context) {
	for ctx.Err() == nil {
		var id, raw, created, source string
		e := q.db.QueryRowContext(ctx, "SELECT id,payload,created_at,source FROM jobs WHERE status='queued' ORDER BY seq LIMIT 1").Scan(&id, &raw, &created, &source)
		if errors.Is(e, sql.ErrNoRows) {
			select {
			case <-ctx.Done():
				return
			case <-q.wake:
			case <-time.After(time.Second):
			}
			continue
		}
		if e != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("queue: %v", e)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		if e = q.claim(ctx, id, created, source); e != nil {
			if ctx.Err() != nil {
				return
			}
			log.Printf("领取任务 %s: %v", id, e)
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
			continue
		}
		var p domain.Payload
		e = json.Unmarshal([]byte(raw), &p)
		var artifacts domain.ReportArtifacts
		if e == nil {
			artifacts, e = q.render(ctx, p, filepath.Join(q.dir, "original-images", id), func(value int, stage string) {
				if _, err := q.db.ExecContext(ctx, "UPDATE jobs SET progress=?,stage=? WHERE id=?", value, stage, id); err != nil && ctx.Err() == nil {
					log.Printf("progress: %v", err)
				}
			})
		}
		if ctx.Err() != nil {
			_, err := q.db.Exec("UPDATE jobs SET status='queued',progress=0,stage='等待重新编译' WHERE id=?", id)
			if err != nil {
				log.Printf("requeue: %v", err)
			}
			return
		}
		if e == nil {
			e = q.archive(id, artifacts)
		}

		finished := q.now()
		// Keep the worker on this job until publication (including metrics) is durable.
		for ctx.Err() == nil {
			if err := q.finish(ctx, id, source, e, artifacts.CompileDuration, finished); err == nil {
				break
			} else {
				log.Printf("保存任务结果 %s: %v", id, err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(time.Second):
			}
		}
	}
}

// Status is the publication gate: both renames must succeed before marking done.
// An interrupted job is re-rendered, replacing any incomplete previous attempt.
func (q *Queue) archive(id string, artifacts domain.ReportArtifacts) (err error) {
	if len(artifacts.PDF) == 0 || len(artifacts.SourceZIP) == 0 {
		return fmt.Errorf("报告产物不完整")
	}
	paths := []string{filepath.Join(q.dir, "reports", id+".pdf"), filepath.Join(q.dir, "reports", id+".typ.zip")}
	data := [][]byte{artifacts.PDF, artifacts.SourceZIP}
	defer func() {
		for _, path := range paths {
			os.Remove(path + ".tmp")
			if err != nil {
				os.Remove(path)
			}
		}
	}()
	for i, path := range paths {
		if err = os.WriteFile(path+".tmp", data[i], 0600); err != nil {
			return err
		}
	}
	for _, path := range paths {
		if err = os.Rename(path+".tmp", path); err != nil {
			return err
		}
	}
	return nil
}
