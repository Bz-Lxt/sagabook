package config

import "testing"

func TestNormalizeDefaults(t *testing.T) {
	c, err := Normalize(Config{})
	if err != nil {
		t.Fatal(err)
	}
	if c.Dir != "data" || c.Addr != ":8080" || c.Web != "web" {
		t.Fatalf("defaults=%+v", c)
	}
	if c.MaxSteps != 64 || c.Quota != 4096 {
		t.Fatalf("limits max=%d quota=%d", c.MaxSteps, c.Quota)
	}
}

func TestNormalizeBadAddr(t *testing.T) {
	if _, err := Normalize(Config{Addr: "no-port"}); err == nil {
		t.Fatal("bad addr should error")
	}
}

func TestFromEnv(t *testing.T) {
	t.Setenv("SAGABOOK_DIR", "/tmp/sb")
	t.Setenv("SAGABOOK_MAX_STEPS", "8")
	c := FromEnv(Config{Dir: "data"})
	if c.Dir != "/tmp/sb" {
		t.Fatalf("dir=%s", c.Dir)
	}
	if c.MaxSteps != 8 {
		t.Fatalf("maxsteps=%d", c.MaxSteps)
	}
}

func TestValidDir(t *testing.T) {
	if ValidDir("/") {
		t.Fatal("root should be invalid")
	}
	if !ValidDir("/data") {
		t.Fatal("/data should be valid")
	}
}

func TestPaths(t *testing.T) {
	if SQLitePath("d") != "d/sagabook.sqlite" {
		t.Fatalf("sqlite=%s", SQLitePath("d"))
	}
	if WALPath("d") != "d/journal.wal" {
		t.Fatalf("wal=%s", WALPath("d"))
	}
}

func TestComposePort(t *testing.T) {
	if ComposePort != "18104" {
		t.Fatalf("port=%s want 18104", ComposePort)
	}
}

func TestHostPort(t *testing.T) {
	h, p := HostPort("127.0.0.1:8080")
	if h != "127.0.0.1" || p != "8080" {
		t.Fatalf("hostport=%s %s", h, p)
	}
}
