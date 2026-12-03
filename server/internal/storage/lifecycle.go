package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const retention = 24 * time.Hour

var shanghai = func() *time.Location {
	z, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		panic(err)
	}
	return z
}()
var validJobID = regexp.MustCompile("^[a-f0-9]{32}$")
var scratchName = regexp.MustCompile("^[a-z0-9][a-z0-9-]*-[0-9]+$")

func statsDay(t time.Time) string { return t.In(shanghai).Format(time.DateOnly) }
func timestamp(value sql.NullInt64) *time.Time {
	if !value.Valid {
		return nil
	}
	t := time.UnixMilli(value.Int64).UTC()
	return &t
}
func parseCreated(value string) (time.Time, error) {
	t, e := time.Parse(time.RFC3339Nano, value)
	if e != nil {
		return time.ParseInLocation("2006-01-02T15:04:05", value, shanghai)
	}
	return t, nil
}

// The schema, inferred deadlines, quota seed and statistics start date
// are committed together. Reopening the database must never renew a deadline.
func (q *Queue) migrate() error {
	tx, err := q.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var version int
	if err = tx.QueryRow("PRAGMA user_version").Scan(&version); err != nil {
		return err
	}
	if version == 1 {
		return nil
	}
	if version != 0 {
		return fmt.Errorf("未知数据库版本 %d", version)
	}
	if _, err = tx.Exec(`
ALTER TABLE jobs ADD COLUMN started_ms INTEGER;
ALTER TABLE jobs ADD COLUMN finished_ms INTEGER;
ALTER TABLE jobs ADD COLUMN expires_ms INTEGER;
ALTER TABLE jobs ADD COLUMN source TEXT NOT NULL DEFAULT '';
CREATE INDEX jobs_expiration ON jobs(expires_ms) WHERE expires_ms IS NOT NULL;
CREATE INDEX mcp_requests_job ON mcp_requests(job_id);
CREATE TABLE quota_usage(day TEXT NOT NULL,user_id TEXT NOT NULL,count INTEGER NOT NULL,PRIMARY KEY(day,user_id));
CREATE TABLE stats_config(started_at TEXT NOT NULL);
CREATE TABLE stats_daily(day TEXT NOT NULL, metric TEXT NOT NULL, label TEXT NOT NULL, amount INTEGER NOT NULL,PRIMARY KEY(day,metric,label));
CREATE TABLE page_events(event TEXT PRIMARY KEY, seen_ms INTEGER NOT NULL);
CREATE INDEX page_events_age ON page_events(seen_ms);
CREATE TABLE daily_visitors(day TEXT NOT NULL, digest BLOB NOT NULL, seen_ms INTEGER NOT NULL, PRIMARY KEY(day,digest));
CREATE INDEX daily_visitors_age ON daily_visitors(seen_ms);
PRAGMA user_version=1;`); err != nil {
		return err
	}
	now := q.now()
	if _, err = tx.Exec("INSERT INTO stats_config VALUES (?)", now.UTC().Format(time.RFC3339Nano)); err != nil {
		return err
	}
	if _, err = tx.Exec("INSERT INTO quota_usage SELECT day,user_id,count(*) FROM jobs WHERE day=? GROUP BY day,user_id", statsDay(now)); err != nil {
		return err
	}
	rows, err := tx.Query("SELECT id,created_at,status FROM jobs WHERE status IN ('done','failed')")
	if err != nil {
		return err
	}
	type deadline struct {
		id string
		t  time.Time
	}
	var deadlines []deadline
	for rows.Next() {
		var id, created, status string
		if err = rows.Scan(&id, &created, &status); err != nil {
			rows.Close()
			return err
		}
		if !validJobID.MatchString(id) {
			rows.Close()
			return fmt.Errorf("无效历史任务编号")
		}
		t, err := parseCreated(created)
		if err != nil {
			rows.Close()
			return err
		}
		if status == "done" {
			var latest time.Time
			for _, suffix := range []string{".pdf", ".typ.zip"} {
				info, err := os.Lstat(filepath.Join(q.dir, "reports", id+suffix))
				if err != nil && !errors.Is(err, os.ErrNotExist) {
					rows.Close()
					return err
				}
				if err == nil && info.Mode().IsRegular() && info.ModTime().After(latest) {
					latest = info.ModTime()
				}
			}
			if !latest.IsZero() {
				t = latest
			}
		}
		deadlines = append(deadlines, deadline{id, t})
	}
	if err = rows.Err(); err != nil {
		return err
	}
	rows.Close()
	for _, d := range deadlines {
		if _, err = tx.Exec("UPDATE jobs SET finished_ms=?,expires_ms=? WHERE id=?", d.t.UnixMilli(), d.t.Add(retention).UnixMilli(), d.id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (q *Queue) claim(ctx context.Context, id, created, source string) error {
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var first bool
	if err = tx.QueryRowContext(ctx, "SELECT started_ms IS NULL FROM jobs WHERE id=? AND status='queued'", id).Scan(&first); err != nil {
		return err
	}
	now := q.now()
	if _, err = tx.ExecContext(ctx, "UPDATE jobs SET status='running',stage='准备生成报告',started_ms=coalesce(started_ms,?),error=NULL WHERE id=?", now.UnixMilli(), id); err != nil {
		return err
	}
	if first && source != "" {
		t, err := parseCreated(created)
		if err != nil {
			return err
		}
		if err = metric(ctx, tx, statsDay(now), "waitMs", "", max(0, now.Sub(t).Milliseconds())); err != nil {
			return err
		}
		if err = metric(ctx, tx, statsDay(now), "waitSamples", "", 1); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (q *Queue) finish(ctx context.Context, id, source string, renderErr error, compile time.Duration, finished time.Time) error {
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	status, stage, progress := "done", "报告已生成", 100
	var message *string
	if renderErr != nil {
		status, stage, progress = "failed", "生成失败", 0
		chars := []rune(renderErr.Error())
		if len(chars) > 2500 {
			chars = chars[len(chars)-2500:]
		}
		s := string(chars)
		message = &s
	}
	res, err := tx.ExecContext(ctx, "UPDATE jobs SET status=?,stage=?,progress=?,error=?,finished_ms=?,expires_ms=? WHERE id=? AND finished_ms IS NULL", status, stage, progress, message, finished.UnixMilli(), finished.Add(retention).UnixMilli(), id)
	if err != nil {
		return err
	}
	updated, err := res.RowsAffected()
	if err != nil || updated == 0 {
		return err
	}
	if source != "" {
		if err = metric(ctx, tx, statsDay(finished), status, "", 1); err != nil {
			return err
		}
		if compile > 0 {
			if err = metric(ctx, tx, statsDay(finished), "compileMs", "", compile.Milliseconds()); err != nil {
				return err
			}
			if err = metric(ctx, tx, statsDay(finished), "compileSamples", "", 1); err != nil {
				return err
			}
		}
	}
	return tx.Commit()
}

func (q *Queue) maintain(ctx context.Context) {
	timer := time.NewTicker(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			if e := q.sweep(ctx); e != nil && ctx.Err() == nil {
				log.Printf("清理过期任务: %v", e)
			}
		}
	}
}

func (q *Queue) sweep(ctx context.Context) error {
	now := q.now()
	rows, err := q.db.QueryContext(ctx, "SELECT id FROM jobs WHERE expires_ms<=? AND status IN ('done','failed')", now.UnixMilli())
	if err != nil {
		return err
	}
	var ids []string
	for rows.Next() {
		var id string
		if err = rows.Scan(&id); err != nil {
			rows.Close()
			return err
		}
		ids = append(ids, id)
	}
	if err = rows.Err(); err != nil {
		return err
	}
	rows.Close()
	var result error
	for _, id := range ids {
		if err := q.eraseJob(ctx, id); err != nil {
			result = errors.Join(result, fmt.Errorf("%s: %w", id, err))
		}
	}
	cutoff := now.Add(-48 * time.Hour).UnixMilli()
	for _, stmt := range []string{"DELETE FROM page_events WHERE seen_ms<=?", "DELETE FROM daily_visitors WHERE seen_ms<=?"} {
		if _, err = q.db.ExecContext(ctx, stmt, cutoff); err != nil {
			return errors.Join(result, err)
		}
	}
	if _, err = q.db.ExecContext(ctx, "DELETE FROM quota_usage WHERE day<?", statsDay(now)); err != nil {
		return errors.Join(result, err)
	}
	if len(ids) > 0 {
		_, err = q.db.ExecContext(ctx, "PRAGMA wal_checkpoint(TRUNCATE)")
	}
	return errors.Join(result, err)
}
func (q *Queue) eraseJob(ctx context.Context, id string) error {
	if !validJobID.MatchString(id) {
		return fmt.Errorf("无效任务路径")
	}
	for _, suffix := range []string{".pdf", ".typ.zip", ".pdf.tmp", ".typ.zip.tmp"} {
		err := os.Remove(filepath.Join(q.dir, "reports", id+suffix))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	if err := os.RemoveAll(filepath.Join(q.dir, "work", id)); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join(q.dir, "original-images", id)); err != nil {
		return err
	}
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "DELETE FROM mcp_requests WHERE job_id=?", id); err != nil {
		return err
	}
	if _, err = tx.ExecContext(ctx, "DELETE FROM jobs WHERE id=?", id); err != nil {
		return err
	}
	return tx.Commit()
}

// Called before starting the worker, while holding the exclusive volume lock.
// Clean only filenames produced by the application.
func (q *Queue) removeOrphans() error {
	var failures error
	for _, area := range []string{"work", "original-images", "reports"} {
		entries, err := os.ReadDir(filepath.Join(q.dir, area))
		if err != nil {
			return errors.Join(failures, err)
		}
		for _, entry := range entries {
			name := entry.Name()
			id := name
			if area == "work" {
				if !entry.IsDir() || (!scratchName.MatchString(name) && !validJobID.MatchString(name)) {
					continue
				}
			} else {
				if area == "reports" {
					id, _, _ = strings.Cut(name, ".")
					suffix := strings.TrimPrefix(name, id)
					if suffix != ".pdf" && suffix != ".typ.zip" && suffix != ".pdf.tmp" && suffix != ".typ.zip.tmp" {
						continue
					}
				}
				if !validJobID.MatchString(id) {
					continue
				}
				var exists bool
				if err = q.db.QueryRow("SELECT EXISTS(SELECT 1 FROM jobs WHERE id=?)", id).Scan(&exists); err != nil {
					return errors.Join(failures, err)
				}
				if exists {
					continue
				}
			}
			failures = errors.Join(failures, os.RemoveAll(filepath.Join(q.dir, area, name)))
		}
	}
	return failures
}
