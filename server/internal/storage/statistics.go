package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"time"
)

type executor interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
}

func metric(ctx context.Context, db executor, day, name, label string, amount int64) error {
	_, err := db.ExecContext(ctx, `INSERT INTO stats_daily(day,metric,label,amount) VALUES(?,?,?,?) ON CONFLICT(day,metric,label) DO UPDATE SET amount=amount+excluded.amount`, day, name, label, amount)
	return err
}
func (q *Queue) Pageview(ctx context.Context, event, user string) error {
	tx, err := q.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	now := q.now()
	res, err := tx.ExecContext(ctx, "INSERT INTO page_events VALUES(?,?) ON CONFLICT DO NOTHING", event, now.UnixMilli())
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return err
	}
	day := statsDay(now)
	if err = metric(ctx, tx, day, "pv", "", 1); err != nil {
		return err
	}
	digest := sha256.Sum256([]byte(day + ":" + user))
	res, err = tx.ExecContext(ctx, "INSERT INTO daily_visitors VALUES(?,?,?) ON CONFLICT DO NOTHING", day, digest[:], now.UnixMilli())
	if err != nil {
		return err
	}
	n, err = res.RowsAffected()
	if err != nil {
		return err
	}
	if n > 0 {
		if err = metric(ctx, tx, day, "uv", "", 1); err != nil {
			return err
		}
	}
	return tx.Commit()
}
func (q *Queue) RecordDownload(ctx context.Context, kind string) error {
	return metric(ctx, q.db, statsDay(q.now()), "downloads", kind, 1)
}

type Summary struct {
	PV                                 int64            `json:"pv"`
	UV                                 int64            `json:"uv"`
	Submitted                          int64            `json:"submitted"`
	Done                               int64            `json:"done"`
	Failed                             int64            `json:"failed"`
	PDF                                int64            `json:"pdfDownloads"`
	SourceDownloads                    int64            `json:"sourceDownloads"`
	AverageWaitMS                      *float64         `json:"averageWaitMs"`
	AverageCompileMS                   *float64         `json:"averageCompileMs"`
	Experiments                        map[string]int64 `json:"experiments"`
	Sources                            map[string]int64 `json:"sources"`
	compileMS, compileN, waitMS, waitN int64
}
type DaySummary struct {
	Day string `json:"day"`
	Summary
}
type Statistics struct {
	StartedAt time.Time    `json:"startedAt"`
	Total     Summary      `json:"total"`
	Daily     []DaySummary `json:"daily"`
}

func emptySummary() Summary {
	return Summary{Experiments: map[string]int64{}, Sources: map[string]int64{}}
}
func (s *Summary) add(name, label string, value int64) {
	switch name {
	case "pv":
		s.PV += value
	case "uv":
		s.UV += value
	case "submitted":
		s.Submitted += value
	case "done":
		s.Done += value
	case "failed":
		s.Failed += value
	case "downloads":
		if label == "source" {
			s.SourceDownloads += value
		} else {
			s.PDF += value
		}
	case "compileMs":
		s.compileMS += value
	case "compileSamples":
		s.compileN += value
	case "waitMs":
		s.waitMS += value
	case "waitSamples":
		s.waitN += value
	case "experiment":
		s.Experiments[label] += value
	case "source":
		s.Sources[label] += value
	}
}
func (s *Summary) averages() {
	if s.waitN > 0 {
		avg := float64(s.waitMS) / float64(s.waitN)
		s.AverageWaitMS = &avg
	}
	if s.compileN > 0 {
		avg := float64(s.compileMS) / float64(s.compileN)
		s.AverageCompileMS = &avg
	}
}

func (q *Queue) Stats(ctx context.Context, days int) (Statistics, error) {
	out := Statistics{Total: emptySummary(), Daily: []DaySummary{}}
	tx, err := q.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return out, err
	}
	defer tx.Rollback()
	var started string
	if err = tx.QueryRowContext(ctx, "SELECT started_at FROM stats_config").Scan(&started); err != nil {
		return out, err
	}
	out.StartedAt, err = time.Parse(time.RFC3339Nano, started)
	if err != nil {
		return out, err
	}
	today := q.now().In(shanghai)
	start := today.AddDate(0, 0, 1-days)
	if statsDay(start) < statsDay(out.StartedAt) {
		start = out.StartedAt.In(shanghai)
	}
	index := map[string]int{}
	for date := start; statsDay(date) <= statsDay(today); date = date.AddDate(0, 0, 1) {
		day := statsDay(date)
		index[day] = len(out.Daily)
		out.Daily = append(out.Daily, DaySummary{day, emptySummary()})
	}
	rows, err := tx.QueryContext(ctx, "SELECT metric,label,SUM(amount) FROM stats_daily GROUP BY metric,label")
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var name, label string
		var value int64
		if err = rows.Scan(&name, &label, &value); err != nil {
			rows.Close()
			return out, err
		}
		out.Total.add(name, label, value)
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	rows.Close()
	out.Total.averages()
	rows, err = tx.QueryContext(ctx, "SELECT day,metric,label,amount FROM stats_daily WHERE day BETWEEN ? AND ?", statsDay(start), statsDay(today))
	if err != nil {
		return out, err
	}
	for rows.Next() {
		var day, name, label string
		var value int64
		if err = rows.Scan(&day, &name, &label, &value); err != nil {
			rows.Close()
			return out, err
		}
		if i, ok := index[day]; ok {
			out.Daily[i].add(name, label, value)
		}
	}
	if err = rows.Err(); err != nil {
		return out, err
	}
	rows.Close()
	for i := range out.Daily {
		out.Daily[i].averages()
	}
	return out, tx.Commit()
}
