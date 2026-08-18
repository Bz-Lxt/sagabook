package store

import (
	"context"
	"testing"

	"github.com/Bz-Lxt/sagabook/clock"
	"github.com/Bz-Lxt/sagabook/ledger"
	"github.com/Bz-Lxt/sagabook/types"
)

func openDB(t *testing.T) *DB {
	t.Helper()
	db, err := Open(t.TempDir()+"/sagabook.sqlite", clock.Beijing{})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func TestPutGetSaga(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	snap := types.Snapshot{
		ID: "s1", Title: "t", Status: types.StatusRunning, Cursor: 0,
		Created: "2026-08-19 01:00:00", Updated: "2026-08-19 01:00:00",
		Steps: []types.StepState{
			{Idx: 0, Name: "a", Action: "noop", Forward: types.StepPending, Comp: types.CompPending},
			{Idx: 1, Name: "b", Action: "fail", Forward: types.StepDone, Comp: types.CompDone, Result: []byte(`{"x":1}`)},
		},
	}
	if err := db.PutSaga(ctx, snap); err != nil {
		t.Fatalf("put: %v", err)
	}
	got, err := db.GetSaga(ctx, "s1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.Status != types.StatusRunning || len(got.Steps) != 2 {
		t.Fatalf("got=%+v", got)
	}
	if got.Steps[1].Forward != types.StepDone || string(got.Steps[1].Result) != `{"x":1}` {
		t.Fatalf("step1=%+v", got.Steps[1])
	}
}

func TestGetSagaNotFound(t *testing.T) {
	db := openDB(t)
	if _, err := db.GetSaga(context.Background(), "nope"); err != types.ErrNotFound {
		t.Fatalf("err=%v want ErrNotFound", err)
	}
}

func TestListSagasAndCount(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_ = db.PutSaga(ctx, types.Snapshot{ID: "s" + string(rune('1'+i)), Title: "t", Status: types.StatusRunning, Created: "now", Updated: "now", Steps: []types.StepState{{Idx: 0}}})
	}
	list, err := db.ListSagas(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 3 {
		t.Fatalf("list len=%d", len(list))
	}
	n, _ := db.CountSagas(ctx)
	if n != 3 {
		t.Fatalf("count=%d", n)
	}
}

func TestMeta(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	if v, _ := db.Meta(ctx, "k"); v != "" {
		t.Fatalf("meta k=%s want empty", v)
	}
	if err := db.SetMeta(ctx, "k", "v"); err != nil {
		t.Fatal(err)
	}
	if v, _ := db.Meta(ctx, "k"); v != "v" {
		t.Fatalf("meta k=%s want v", v)
	}
}

func TestDeleteSaga(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	_ = db.PutSaga(ctx, types.Snapshot{ID: "s1", Title: "t", Status: types.StatusDone, Created: "now", Updated: "now"})
	if err := db.DeleteSaga(ctx, "s1"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.GetSaga(ctx, "s1"); err != types.ErrNotFound {
		t.Fatalf("err=%v want ErrNotFound", err)
	}
}

func TestHistory(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	if _, err := db.AppendHistory(ctx, ledger.Entry{SagaID: "s1", Kind: "begin", StepIdx: 1}); err != nil {
		t.Fatal(err)
	}
	if _, err := db.AppendHistory(ctx, ledger.Entry{SagaID: "s1", Kind: "advance", StepIdx: 2}); err != nil {
		t.Fatal(err)
	}
	hist, err := db.ListHistory(ctx, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if len(hist) != 2 {
		t.Fatalf("hist len=%d", len(hist))
	}
}

func TestCountByStatus(t *testing.T) {
	db := openDB(t)
	ctx := context.Background()
	_ = db.PutSaga(ctx, types.Snapshot{ID: "s1", Title: "t", Status: types.StatusDone, Created: "now", Updated: "now"})
	_ = db.PutSaga(ctx, types.Snapshot{ID: "s2", Title: "t", Status: types.StatusDone, Created: "now", Updated: "now"})
	_ = db.PutSaga(ctx, types.Snapshot{ID: "s3", Title: "t", Status: types.StatusRunning, Created: "now", Updated: "now"})
	counts, _ := db.CountByStatus(ctx)
	if counts["done"] != 2 {
		t.Fatalf("done=%d want 2", counts["done"])
	}
	if counts["running"] != 1 {
		t.Fatalf("running=%d want 1", counts["running"])
	}
}
