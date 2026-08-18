package engine

import (
	"context"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/Bz-Lxt/sagabook/action"
	"github.com/Bz-Lxt/sagabook/config"
	"github.com/Bz-Lxt/sagabook/types"
)

// newSpec 构造一个三步测试定义：两步 incr（配 decr 补偿）加一步 fail。
func newSpec(key string) types.Spec {
	return types.Spec{
		Title: "t",
		Steps: []types.StepSpec{
			{Name: "s1", Action: "incr", ForwardIn: []byte(`"` + key + `"`), CompAction: "decr", CompIn: []byte(`"` + key + `"`)},
			{Name: "s2", Action: "incr", ForwardIn: []byte(`"` + key + `"`), CompAction: "decr", CompIn: []byte(`"` + key + `"`)},
			{Name: "s3", Action: "fail"},
		},
	}
}

// openTest 打开一个临时目录的编排器。
func openTest(t *testing.T) (*Coordinator, string) {
	t.Helper()
	dir := t.TempDir()
	r, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return r, dir
}

func TestBeginAdvanceCompensateReverse(t *testing.T) {
	r, _ := openTest(t)
	defer r.Close()
	ctx := context.Background()
	id, err := r.Begin(ctx, newSpec("k1"))
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	_ = r.Advance(ctx, id)
	_ = r.Advance(ctx, id)
	if err := r.Advance(ctx, id); err == nil {
		t.Fatal("want advance failure on step 3")
	}
	snap, err := r.Get(ctx, id)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if snap.Status != types.StatusCompensating {
		t.Fatalf("status=%s want compensating", snap.Status)
	}
	if got := snap.Steps[2].Forward; got != types.StepFailed {
		t.Fatalf("step3 forward=%s want failed", got)
	}
	if err := r.Compensate(ctx, id); err != nil {
		t.Fatalf("compensate: %v", err)
	}
	snap, _ = r.Get(ctx, id)
	if snap.Status != types.StatusAborted {
		t.Fatalf("status=%s want aborted", snap.Status)
	}
	// 补偿必须按逆序：s2 先于 s1 完成。检查两者都已补偿。
	if snap.Steps[0].Comp != types.CompDone || snap.Steps[1].Comp != types.CompDone {
		t.Fatalf("comp states %s %s", snap.Steps[0].Comp, snap.Steps[1].Comp)
	}
	// 计数器应被抵消回 0。
	if v := r.builtin.Value("k1"); v != 0 {
		t.Fatalf("counter k1=%d want 0 after compensation", v)
	}
}

func TestRestartPreservesCompensation(t *testing.T) {
	r, dir := openTest(t)
	ctx := context.Background()
	id, err := r.Begin(ctx, newSpec("k2"))
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	_ = r.Advance(ctx, id)
	_ = r.Advance(ctx, id)
	_ = r.Advance(ctx, id) // 失败
	_ = r.Compensate(ctx, id)
	if err := r.Close(); err != nil {
		t.Fatalf("close: %v", err)
	}
	// 重新打开：重放 WAL，状态应保持 aborted，已补偿步骤不会再次正向执行。
	r2, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	defer r2.Close()
	snap, err := r2.Get(ctx, id)
	if err != nil {
		t.Fatalf("get after restart: %v", err)
	}
	if snap.Status != types.StatusAborted {
		t.Fatalf("status=%s want aborted after restart", snap.Status)
	}
	if snap.Cursor != 2 || snap.ForwardDone() != 2 {
		t.Fatalf("cursor=%d forwardDone=%d want 2/2", snap.Cursor, snap.ForwardDone())
	}
	if snap.Steps[0].Comp != types.CompDone || snap.Steps[1].Comp != types.CompDone {
		t.Fatalf("comp not preserved: %s %s", snap.Steps[0].Comp, snap.Steps[1].Comp)
	}
	// 文件存在性检查。
	if _, err := os.Stat(filepath.Join(dir, "journal.wal")); err != nil {
		t.Fatalf("wal missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "sagabook.sqlite")); err != nil {
		t.Fatalf("sqlite missing: %v", err)
	}
}

func TestRestartReplaysLastCommit(t *testing.T) {
	r, dir := openTest(t)
	ctx := context.Background()
	id, err := r.Begin(ctx, newSpec("k3"))
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Advance(ctx, id)
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	r2, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	snap, err := r2.Get(ctx, id)
	if err != nil {
		t.Fatal(err)
	}
	if snap.Cursor != 1 || snap.ForwardDone() != 1 {
		t.Fatalf("restart cursor=%d forwardDone=%d want 1/1", snap.Cursor, snap.ForwardDone())
	}
}

func TestCanceledWriteLeavesNoHalfCommit(t *testing.T) {
	r, _ := openTest(t)
	defer r.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := r.Begin(ctx, newSpec("k4")); err != types.ErrCanceled {
		t.Fatalf("want canceled got %v", err)
	}
	// 取消后不应留下任何 saga。
	if n, err := r.Count(context.Background()); err != nil || n != 0 {
		t.Fatalf("count=%d err=%v want 0", n, err)
	}
	id, _ := r.Begin(context.Background(), newSpec("k5"))
	_ = r.Advance(context.Background(), id)
	cctx, ccancel := context.WithCancel(context.Background())
	ccancel()
	if err := r.Advance(cctx, id); err != types.ErrCanceled {
		t.Fatalf("advance canceled want ErrCanceled got %v", err)
	}
	// 取消的 advance 不应推进游标。
	snap, _ := r.Get(context.Background(), id)
	if snap.Cursor != 1 {
		t.Fatalf("cursor=%d want 1 (no half commit)", snap.Cursor)
	}
}

func TestCompletedSagaRejectsAdvance(t *testing.T) {
	r, _ := openTest(t)
	defer r.Close()
	ctx := context.Background()
	spec := types.Spec{Title: "ok", Steps: []types.StepSpec{
		{Name: "a", Action: "incr", ForwardIn: []byte(`"ok1"`)},
	}}
	id, err := r.Begin(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	_ = r.Advance(ctx, id)
	snap, _ := r.Get(ctx, id)
	if snap.Status != types.StatusDone {
		t.Fatalf("status=%s want done", snap.Status)
	}
	if err := r.Advance(ctx, id); err != types.ErrCompleted {
		t.Fatalf("want ErrCompleted got %v", err)
	}
}

func TestConcurrentNoDataRace(t *testing.T) {
	r, _ := openTest(t)
	defer r.Close()
	ctx := context.Background()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			spec := types.Spec{Title: "c", Steps: []types.StepSpec{
				{Name: "a", Action: "incr", ForwardIn: []byte(`"rc"`), CompAction: "decr", CompIn: []byte(`"rc"`)},
			}}
			id, err := r.Begin(ctx, spec)
			if err != nil {
				t.Errorf("begin %d: %v", i, err)
				return
			}
			_ = r.Advance(ctx, id)
			_, _ = r.Get(ctx, id)
		}(i)
	}
	wg.Add(4)
	for i := 0; i < 4; i++ {
		go func() {
			defer wg.Done()
			_, _ = r.List(ctx)
			_ = r.Events()
			_ = r.MetricSnapshot()
		}()
	}
	wg.Wait()
}

func TestUnknownActionFailsStep(t *testing.T) {
	r, _ := openTest(t)
	defer r.Close()
	ctx := context.Background()
	spec := types.Spec{Title: "u", Steps: []types.StepSpec{
		{Name: "a", Action: "does-not-exist"},
	}}
	id, err := r.Begin(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Advance(ctx, id); err == nil {
		t.Fatal("want failure for unknown action")
	}
	snap, _ := r.Get(ctx, id)
	if snap.Status != types.StatusCompensating {
		t.Fatalf("status=%s want compensating", snap.Status)
	}
}

func TestRecoverAutoRollsBackCompensating(t *testing.T) {
	r, dir := openTest(t)
	ctx := context.Background()
	id, _ := r.Begin(ctx, newSpec("k6"))
	_ = r.Advance(ctx, id)
	_ = r.Advance(ctx, id)
	_ = r.Advance(ctx, id) // 失败 -> compensating，但还没调 Compensate
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	// 重新打开：Recover 应自动回滚 compensating 的 saga。
	r2, err := Open(config.Config{Dir: dir, Addr: ":0"})
	if err != nil {
		t.Fatal(err)
	}
	defer r2.Close()
	snap, _ := r2.Get(ctx, id)
	if snap.Status != types.StatusAborted {
		t.Fatalf("status=%s want aborted after auto-recover", snap.Status)
	}
	if snap.Steps[0].Comp != types.CompDone || snap.Steps[1].Comp != types.CompDone {
		t.Fatalf("comp not done after recover: %s %s", snap.Steps[0].Comp, snap.Steps[1].Comp)
	}
}

func TestRegistryAllowsCustomAction(t *testing.T) {
	r, _ := openTest(t)
	defer r.Close()
	var calls int
	r.Registry().MustRegister("count", func(ctx context.Context, in action.Raw) (action.Raw, error) {
		calls++
		return action.CopyInput(in), nil
	})
	ctx := context.Background()
	spec := types.Spec{Title: "custom", Steps: []types.StepSpec{
		{Name: "a", Action: "count", ForwardIn: []byte(`"x"`)},
	}}
	id, err := r.Begin(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Advance(ctx, id); err != nil {
		t.Fatalf("advance: %v", err)
	}
	if calls != 1 {
		t.Fatalf("custom action calls=%d want 1", calls)
	}
	snap, _ := r.Get(ctx, id)
	if snap.Status != types.StatusDone {
		t.Fatalf("status=%s want done", snap.Status)
	}
}
