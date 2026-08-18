package httpapi

import (
	"context"
	"embed"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"strings"
	"time"

	"github.com/Bz-Lxt/sagabook/engine"
	"github.com/Bz-Lxt/sagabook/types"
)

//go:embed web/*.html
var webFS embed.FS

// Server 把编排器暴露为 HTTP 服务。静态页用 embed.FS 挂在 /。
type Server struct {
	coord *engine.Coordinator
	addr  string
	http  *http.Server
}

// New 构造一个 Server 并注册路由。addr 为空按 :8080。
func New(r *engine.Coordinator, addr string) *Server {
	if addr == "" {
		addr = ":8080"
	}
	s := &Server{coord: r, addr: addr}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", s.handleHealth)
	mux.HandleFunc("/v1/sagas", s.handleSagas)
	mux.HandleFunc("/v1/sagas/", s.handleSagaOne)
	mux.HandleFunc("/v1/history", s.handleHistory)
	mux.HandleFunc("/v1/stats", s.handleStats)
	mux.HandleFunc("/v1/events", s.handleEvents)
	mux.HandleFunc("/", s.handleIndex)
	s.http = &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	return s
}

// ListenAndServe 启动服务。
func (s *Server) ListenAndServe() error { return s.http.ListenAndServe() }

// Shutdown 优雅关闭。
func (s *Server) Shutdown(ctx context.Context) error { return s.http.Shutdown(ctx) }

// Addr 返回监听地址。
func (s *Server) Addr() string { return s.addr }

// Handler 暴露底层 mux，便于测试不真正监听端口。
func (s *Server) Handler() http.Handler { return s.http.Handler }

// writeJSON 写一个 JSON 响应。
func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

// readJSON 解析请求体到 v，空体视为合法（返回 nil）。
func readJSON(r *http.Request, v any) error {
	if r.Body == nil {
		return nil
	}
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		if err == io.EOF {
			return nil
		}
		return err
	}
	return nil
}

// statusOf 把领域错误映射成 HTTP 状态码。
func statusOf(err error) int {
	switch {
	case err == nil:
		return 200
	case types.IsCanceled(err):
		return 499
	case types.IsNotFound(err):
		return 404
	case types.IsConflict(err):
		return 409
	case types.IsCompleted(err):
		return 410
	case err == types.ErrInvalid || err == types.ErrNoSteps:
		return 400
	case err == types.ErrExhausted:
		return 429
	case err == types.ErrNoComp:
		return 409
	default:
		return 500
	}
}

// handleIndex 把 / 路由到运维页。
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	data, err := webFS.ReadFile("web/index.html")
	if err != nil {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(fallbackHTML))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}

// stripSlash 去掉路径首尾的斜杠。
func stripSlash(p string) string { return strings.Trim(p, "/") }

// WebSubtree 返回 embed.FS 的 web 子树，便于上层做静态托管或校验。
func WebSubtree() (fs.FS, error) { return fs.Sub(webFS, "web") }
