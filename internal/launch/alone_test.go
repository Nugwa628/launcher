package launch

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// StartAlone starts one box with no registry values, makes it only once it's
// sure to start, and starts nothing when it's already running.
func TestStartAlone(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "hellforged-d2r")
	os.MkdirAll(dir, 0o755)
	exe := filepath.Join(dir, "d2r-client.exe")

	reg := &fakeRegistry{strings: map[string]string{}}
	var started []Box
	l := New(reg, func(b Box) error {
		started = append(started, b)
		b.Started(300)
		return nil
	})
	procs := &fakeProcesses{}
	l.SetProcesses(procs)

	prepared := 0
	prepare := func(context.Context) (Box, error) {
		prepared++
		return Box{Args: []string{"realm"}, Stdin: "acc\nticket\n"}, nil
	}

	// Not installed: nothing is prepared, so no login is spent.
	if err := l.StartAlone(context.Background(), exe, 1, prepare); err == nil || prepared != 0 {
		t.Fatalf("not installed: err %v, prepared %d", err, prepared)
	}

	os.WriteFile(exe, []byte("exe"), 0o644)
	if err := l.StartAlone(context.Background(), exe, 1, prepare); err != nil {
		t.Fatal(err)
	}
	if len(started) != 1 || prepared != 1 || started[0].Exe != exe || started[0].Stdin != "acc\nticket\n" {
		t.Fatalf("started %+v, prepared %d", started, prepared)
	}
	if len(reg.strings) != 0 || reg.gateways != nil {
		t.Errorf("registry written: %v %v", reg.strings, reg.gateways)
	}

	// Running: it says so and spends no login.
	procs.pids = []int{300}
	err := l.StartAlone(context.Background(), exe, 1, prepare)
	var all *AllRunningError
	if !errors.As(err, &all) || prepared != 1 || len(started) != 1 {
		t.Fatalf("running: err %v, prepared %d, started %d", err, prepared, len(started))
	}

	// A login that fails starts nothing.
	procs.pids = nil
	failed := errors.New("log in first")
	err = l.StartAlone(context.Background(), exe, 1, func(context.Context) (Box, error) { return Box{}, failed })
	if !errors.Is(err, failed) || len(started) != 1 {
		t.Errorf("failed login: err %v, started %d", err, len(started))
	}
}

func TestWithout(t *testing.T) {
	env := []string{"PATH=x", "D2R_TUNNEL_TOKEN=old", "d2r_realm_password=pw", "=C:=C:\\", "HOME=y"}
	got := Without(env, []string{"D2R_TUNNEL_TOKEN", "D2R_REALM_PASSWORD"})
	if want := []string{"PATH=x", "=C:=C:\\", "HOME=y"}; !slices.Equal(got, want) {
		t.Errorf("Without = %q, want %q", got, want)
	}
	if got := Without(env, nil); !slices.Equal(got, env) {
		t.Errorf("Without nothing = %q", got)
	}
}
