package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Bz-Lxt/sagabook/config"
	"github.com/Bz-Lxt/sagabook/engine"
	"github.com/Bz-Lxt/sagabook/types"
)

func newServer(t *testing.T) (*Server, *engine.Coordinator) {
	t.Helper()
	r, err := engine.Open(config.Config{Dir: t.TempDir(), Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return New(r, ":0"), r
}

func TestHealth(t *testing.T) {
	s, r := newServer(t)
	defer r.Close()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("health %d", rr.Code)
	}
	var m map[string]string
	_ = json.Unmarshal(rr.Body.Bytes(), &m)
	if m["status"] != "ok" {
		t.Fatalf("status=%v", m)
	}
}

func TestIndex(t *testing.T) {
	s, r := newServer(t)
	defer r.Close()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("index %d", rr.Code)
	}
	if ct := rr.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("content-type %s", ct)
	}
	if !bytes.Contains(rr.Body.Bytes(), []byte("sagabook")) {
		t.Fatalf("index body missing title: %s", rr.Body.String())
	}
}

func TestBeginAdvanceCompensateHTTP(t *testing.T) {
	s, r := newServer(t)
	defer r.Close()
	spec := types.Spec{Title: "api", Steps: []types.StepSpec{
		{Name: "s1", Action: "incr", ForwardIn: []byte(`"hk"`), CompAction: "decr", CompIn: []byte(`"hk"`)},
		{Name: "s2", Action: "fail"},
	}}
	body, _ := json.Marshal(spec)
	req := httptest.NewRequest(http.MethodPost, "/v1/sagas", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 201 {
		t.Fatalf("begin %d %s", rr.Code, rr.Body.String())
	}
	var got map[string]string
	_ = json.Unmarshal(rr.Body.Bytes(), &got)
	id := got["id"]
	if id == "" {
		t.Fatal("empty id")
	}
	_ = doAdvance(s, id)  // s1 ok
	_ = doAdvance(s, id)  // s2 fail -> 500
	snap := getOne(s, id)
	if snap.Status != types.StatusCompensating {
		t.Fatalf("status=%s want compensating", snap.Status)
	}
	// compensate
	req = httptest.NewRequest(http.MethodPost, "/v1/sagas/"+id+"/compensate", nil)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("compensate %d %s", rr.Code, rr.Body.String())
	}
	snap = getOne(s, id)
	if snap.Status != types.StatusAborted {
		t.Fatalf("status=%s want aborted", snap.Status)
	}
}

func TestListAndStats(t *testing.T) {
	s, r := newServer(t)
	defer r.Close()
	ctx := context.Background()
	_, _ = r.Begin(ctx, types.Spec{Title: "x", Steps: []types.StepSpec{{Name: "a", Action: "noop"}}})
	req := httptest.NewRequest(http.MethodGet, "/v1/sagas", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("list %d", rr.Code)
	}
	var list []types.Summary
	_ = json.Unmarshal(rr.Body.Bytes(), &list)
	if len(list) != 1 {
		t.Fatalf("list len=%d", len(list))
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/stats", nil)
	rr = httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 200 {
		t.Fatalf("stats %d", rr.Code)
	}
}

func TestInvalidSpec(t *testing.T) {
	s, r := newServer(t)
	defer r.Close()
	body, _ := json.Marshal(types.Spec{Title: "bad"})
	req := httptest.NewRequest(http.MethodPost, "/v1/sagas", bytes.NewReader(body))
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 400 {
		t.Fatalf("want 400 got %d", rr.Code)
	}
}

func TestMissingSaga(t *testing.T) {
	s, r := newServer(t)
	defer r.Close()
	req := httptest.NewRequest(http.MethodGet, "/v1/sagas/nope", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	if rr.Code != 404 {
		t.Fatalf("want 404 got %d", rr.Code)
	}
}

func doAdvance(s *Server, id string) error {
	req := httptest.NewRequest(http.MethodPost, "/v1/sagas/"+id+"/advance", nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	return nil
}

func getOne(s *Server, id string) types.Snapshot {
	req := httptest.NewRequest(http.MethodGet, "/v1/sagas/"+id, nil)
	rr := httptest.NewRecorder()
	s.Handler().ServeHTTP(rr, req)
	var snap types.Snapshot
	_ = json.Unmarshal(rr.Body.Bytes(), &snap)
	return snap
}
