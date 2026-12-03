package httpapi

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"regexp"
	"strconv"

	"phyexp/server/internal/storage"
)

var eventRE = regexp.MustCompile("^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$")

func (s *Server) stats(w http.ResponseWriter, r *http.Request) {
	days := 30
	if raw := r.URL.Query().Get("days"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || (n != 7 && n != 30 && n != 90) {
			apiError(w, 400, fmt.Errorf("days 必须是 7、30 或 90"))
			return
		}
		days = n
	}
	stats, err := s.Queue.Stats(r.Context(), days)
	if err != nil {
		apiError(w, 500, fmt.Errorf("统计暂不可用"))
		return
	}
	jsonResponse(w, 200, stats)
}
func (s *Server) pageview(w http.ResponseWriter, r *http.Request) {
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || media != "application/json" {
		apiError(w, 400, fmt.Errorf("需要 JSON 访问事件"))
		return
	}
	var body struct {
		EventID string `json:"eventId"`
	}
	d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256))
	d.DisallowUnknownFields()
	if d.Decode(&body) != nil || !eventRE.MatchString(body.EventID) || d.Decode(new(any)) != io.EOF {
		apiError(w, 400, fmt.Errorf("无效访问事件"))
		return
	}
	// A separate, short-lived cookie avoids racing report identity creation on first visit.
	visitor := ""
	if c, err := r.Cookie("stats_visitor"); err == nil && tokenRE.MatchString(c.Value) {
		visitor = c.Value
	}
	if visitor == "" {
		visitor = storage.Token(32)
	}
	http.SetCookie(w, &http.Cookie{Name: "stats_visitor", Value: visitor, Path: "/api/stats", HttpOnly: true, Secure: s.Secure, SameSite: http.SameSiteLaxMode, MaxAge: 48 * 60 * 60})
	if err := s.Queue.Pageview(r.Context(), body.EventID, visitor); err != nil {
		apiError(w, 500, fmt.Errorf("访问统计暂不可用"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type downloadResponse struct {
	http.ResponseWriter
	status int
}

func (w *downloadResponse) WriteHeader(n int) { w.status = n; w.ResponseWriter.WriteHeader(n) }
func (s *Server) downloadArtifact(w http.ResponseWriter, r *http.Request, id, user, kind string) {
	job, file, err := s.Queue.OpenArtifact(r.Context(), id, user, kind)
	if err != nil {
		apiError(w, 404, storage.ErrNotFound)
		return
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		apiError(w, 500, fmt.Errorf("读取报告失败"))
		return
	}
	filename := artifact(id, job.ExperimentID, kind).Filename
	contentType := "application/pdf"
	if kind == "source" {
		contentType = "application/zip"
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	response := &downloadResponse{w, 200}
	http.ServeContent(response, r, filename, info.ModTime(), file)
	if r.Method == "GET" && (response.status == 200 || response.status == 206) {
		if err = s.Queue.RecordDownload(r.Context(), kind); err != nil {
			log.Printf("下载计数: %v", err)
		}
	}
}
