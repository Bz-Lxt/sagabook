package httpapi

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Bz-Lxt/sagabook/types"
)

// handleHealth 返回 200 与 ok。
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, map[string]string{"status": "ok"})
}

// handleSagas 处理集合类操作：
//
//	POST   /v1/sagas        -> 登记一个 saga，返回 id
//	GET    /v1/sagas        -> 列出全部 saga 摘要
//	GET    /v1/sagas?recent=N -> 最近 N 个
func (s *Server) handleSagas(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var spec types.Spec
		if err := readJSON(r, &spec); err != nil {
			writeJSON(w, 400, map[string]string{"error": err.Error()})
			return
		}
		id, err := s.coord.Begin(r.Context(), spec)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 201, map[string]string{"id": id})
	case http.MethodGet:
		if v := r.URL.Query().Get("recent"); v != "" {
			n, _ := strconv.Atoi(v)
			got, err := s.coord.Recent(r.Context(), n)
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			writeJSON(w, 200, got)
			return
		}
		got, err := s.coord.List(r.Context())
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, got)
	default:
		writeJSON(w, 405, map[string]string{"error": "method"})
	}
}

// handleSagaOne 处理单条 saga 操作：
//
//	GET      /v1/sagas/{id}            -> 详情
//	POST     /v1/sagas/{id}/advance    -> 推进
//	POST     /v1/sagas/{id}/compensate -> 补偿
//	DELETE   /v1/sagas/{id}            -> 删除
func (s *Server) handleSagaOne(w http.ResponseWriter, r *http.Request) {
	rest := strings.TrimPrefix(r.URL.Path, "/v1/sagas/")
	if rest == "" {
		writeJSON(w, 404, map[string]string{"error": "missing id"})
		return
	}
	parts := strings.SplitN(rest, "/", 2)
	id := parts[0]
	action := ""
	if len(parts) == 2 {
		action = parts[1]
	}
	switch {
	case r.Method == http.MethodGet && action == "":
		got, err := s.coord.Get(r.Context(), id)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, got)
	case r.Method == http.MethodPost && action == "advance":
		err := s.coord.Advance(r.Context(), id)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "advanced"})
	case r.Method == http.MethodPost && action == "compensate":
		err := s.coord.Compensate(r.Context(), id)
		if err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "compensated"})
	case r.Method == http.MethodDelete && action == "":
		if err := s.coord.Delete(r.Context(), id); err != nil {
			writeJSON(w, statusOf(err), map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, map[string]string{"status": "deleted"})
	default:
		writeJSON(w, 404, map[string]string{"error": "not found"})
	}
}

// handleHistory 返回最近的全局历史；?id= 过滤某 saga。
func (s *Server) handleHistory(w http.ResponseWriter, r *http.Request) {
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if limit <= 0 {
		limit = 20
	}
	if id := r.URL.Query().Get("id"); id != "" {
		got, err := s.coord.History(r.Context(), id)
		if err != nil {
			writeJSON(w, 500, map[string]string{"error": err.Error()})
			return
		}
		writeJSON(w, 200, got)
		return
	}
	got, err := s.coord.RecentHistory(r.Context(), limit)
	if err != nil {
		writeJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, 200, got)
}

// handleStats 返回计数器与库摘要。
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	out := map[string]any{}
	out["counters"] = s.coord.MetricSnapshot()
	out["gauges"] = s.coord.Gauges()
	writeJSON(w, 200, out)
}

// handleEvents 返回最近事件。
func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, 200, s.coord.Events())
}

// _ 保证未直接使用的导入在简化后仍被保留（占位）。
var _ = time.Second
