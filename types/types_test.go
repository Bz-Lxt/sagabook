package types

import "testing"

func TestSpecValidate(t *testing.T) {
	if err := (Spec{}).Validate(); err != ErrNoSteps {
		t.Fatalf("empty spec err=%v want ErrNoSteps", err)
	}
	good := Spec{Steps: []StepSpec{{Name: "a", Action: "noop"}}}
	if err := good.Validate(); err != nil {
		t.Fatalf("good spec err=%v", err)
	}
	dup := Spec{Steps: []StepSpec{{Name: "a", Action: "noop"}, {Name: "a", Action: "echo"}}}
	if err := dup.Validate(); err != ErrInvalid {
		t.Fatalf("dup name err=%v want ErrInvalid", err)
	}
}

func TestSnapshotSummary(t *testing.T) {
	snap := Snapshot{
		ID: "s1", Title: "t", Status: StatusAborted,
		Steps: []StepState{
			{Forward: StepDone, Comp: CompDone},
			{Forward: StepDone, Comp: CompDone},
			{Forward: StepFailed, Comp: CompPending},
		},
		Cursor: 2,
	}
	sm := snap.Summary()
	if sm.ForwardDone != 2 || sm.CompDone != 2 || sm.Total != 3 {
		t.Fatalf("summary %+v", sm)
	}
	if sm.Status != StatusAborted {
		t.Fatalf("status=%s", sm.Status)
	}
}

func TestTerminal(t *testing.T) {
	if !Terminal(StatusDone) || !Terminal(StatusAborted) || !Terminal(StatusFailed) {
		t.Fatal("terminal flags wrong")
	}
	if Terminal(StatusRunning) {
		t.Fatal("running should not be terminal")
	}
}

func TestIsCanceled(t *testing.T) {
	if !IsCanceled(ErrCanceled) {
		t.Fatal("ErrCanceled should be canceled")
	}
	if IsCanceled(ErrNotFound) {
		t.Fatal("ErrNotFound should not be canceled")
	}
}

func TestCloneSpec(t *testing.T) {
	s := Spec{Title: "t", Steps: []StepSpec{{Name: "a", Action: "noop", ForwardIn: []byte(`"x"`)}}}
	c := s.Clone()
	c.Steps[0].ForwardIn[0] = 'y'
	if s.Steps[0].ForwardIn[0] == 'y' {
		t.Fatal("clone shares backing array")
	}
}

func TestProgress(t *testing.T) {
	sm := Summary{Total: 4, ForwardDone: 2}
	if sm.Progress() != 50 {
		t.Fatalf("progress=%d want 50", sm.Progress())
	}
}

func TestCompensatable(t *testing.T) {
	s := Spec{Steps: []StepSpec{
		{Name: "a", Action: "noop", CompAction: "decr"},
		{Name: "b", Action: "echo"},
	}}
	c := s.Compensatable()
	if len(c) != 1 || c[0] != 0 {
		t.Fatalf("compensatable=%v", c)
	}
}

func TestStepStateFlags(t *testing.T) {
	st := StepState{Forward: StepDone, Comp: CompSkipped}
	if !st.ForwardDone() {
		t.Fatal("forward done flag")
	}
	if st.CompDone() {
		t.Fatal("skipped should not be comp done")
	}
}
