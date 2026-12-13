package d2r

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeInstall makes a folder that looks like Battle.net's D2R install.
func fakeInstall(t *testing.T, dir string) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Join(dir, "Data", "data"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{Exe, ".build.info"} {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func TestCheck(t *testing.T) {
	good := fakeInstall(t, t.TempDir())
	if err := Check(good); err != nil {
		t.Errorf("install: %v", err)
	}

	if err := Check(""); err != ErrNoFolder {
		t.Errorf("none: %v", err)
	}
	if err := Check(filepath.Join(good, "missing")); err == nil || !strings.Contains(err.Error(), "doesn't exist") {
		t.Errorf("missing folder: %v", err)
	}

	for _, tt := range []struct {
		remove, want string
	}{
		{Exe, "has no D2R.exe"},
		{"Data", "has no Data folder"},
		{".build.info", "has no .build.info"},
	} {
		dir := fakeInstall(t, t.TempDir())
		os.RemoveAll(filepath.Join(dir, tt.remove))
		if err := Check(dir); err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("without %s: %v", tt.remove, err)
		}
	}

	// A folder named D2R.exe isn't the game.
	dir := fakeInstall(t, t.TempDir())
	os.Remove(filepath.Join(dir, Exe))
	os.Mkdir(filepath.Join(dir, Exe), 0o755)
	if err := Check(dir); err == nil {
		t.Error("D2R.exe folder accepted")
	}
}

func TestDetect(t *testing.T) {
	root := t.TempDir()
	env := map[string]string{"ProgramFiles(x86)": filepath.Join(root, "x86"), "ProgramFiles": filepath.Join(root, "x64")}
	getenv := func(k string) string { return env[k] }

	registered := filepath.Join(root, "Games", "D2R")
	got := candidates([]string{registered, registered + string(filepath.Separator), ""}, getenv)
	want := []string{registered, filepath.Join(root, "x86", FolderName), filepath.Join(root, "x64", FolderName)}
	if !slices.Equal(got, want) {
		t.Errorf("candidates = %q, want %q", got, want)
	}

	// Nothing installed anywhere.
	if dir := detect(got); dir != "" {
		t.Errorf("detect with nothing installed = %q", dir)
	}
	// The default folder, when the registry's is gone.
	fakeInstall(t, want[2])
	if dir := detect(got); dir != want[2] {
		t.Errorf("detect = %q, want %q", dir, want[2])
	}
	// The registry's install first.
	fakeInstall(t, registered)
	if dir := detect(got); dir != registered {
		t.Errorf("detect = %q, want %q", dir, registered)
	}
}

func testLaunch() Launch {
	return Launch{
		Client:      filepath.Join("base", "hellforged-d2r", "d2r-client.exe"),
		Game:        `C:\Program Files (x86)\Diablo II Resurrected`,
		ModArchive:  filepath.Join("base", "hellforged", "hellforged.mpq"),
		ClassicDir:  filepath.Join("base", "hellforged"),
		Realm:       "hf-realm.diablo2.org",
		Tunnel:      "wss://hf-relay.diablo2.org",
		Account:     "dc1540745955438108712",
		Ticket:      "0123456789abcdef0123456789abcdef",
		TunnelToken: "dc154.1.mac",
		Log:         filepath.Join("base", "hellforged-d2r", "d2r-client.log"),
	}
}

func TestBox(t *testing.T) {
	t.Setenv("RUST_BACKTRACE", "")
	l := testLaunch()
	b, err := l.Box()
	if err != nil {
		t.Fatal(err)
	}

	if b.Exe != l.Client || b.Dir != filepath.Dir(l.Client) || b.Output != l.Log || !b.NoConsole {
		t.Errorf("box = %+v", b)
	}
	if want := []string{"realm", "--server", "hf-realm.diablo2.org", "--ticket-stdin"}; !slices.Equal(b.Args, want) {
		t.Errorf("args = %q, want %q", b.Args, want)
	}
	// The login goes on standard input, one line each, never the command
	// line or the environment.
	if b.Stdin != l.Account+"\n"+l.Ticket+"\n" {
		t.Errorf("stdin = %q", b.Stdin)
	}
	for _, s := range append(append([]string{}, b.Args...), b.Env...) {
		if strings.Contains(s, l.Ticket) {
			t.Errorf("the ticket is in %q", s)
		}
	}

	for _, want := range []string{
		"D2R_GAME=" + l.Game,
		"D2R_MOD_MPQ=" + l.ModArchive,
		"D2R_CLASSIC_DIR=" + l.ClassicDir,
		"D2R_TUNNEL_URL=wss://hf-relay.diablo2.org",
		"D2R_TUNNEL_TOKEN=dc154.1.mac",
		"D2R_CLIENT_CHECKED_WINDOW1300=1",
		"RUST_BACKTRACE=1",
	} {
		if !slices.Contains(b.Env, want) {
			t.Errorf("env %q lacks %s", b.Env, want)
		}
	}
	for _, name := range []string{"D2R_REALM_PASSWORD", "D2R_TUNNEL_TOKEN", "D2R_TUNNEL_URL"} {
		if !slices.Contains(b.Drop, name) {
			t.Errorf("drop %q lacks %s", b.Drop, name)
		}
	}
}

func TestEnvWithoutModOrTunnel(t *testing.T) {
	t.Setenv("RUST_BACKTRACE", "full")
	l := testLaunch()
	l.ModArchive, l.ClassicDir, l.TunnelToken = "", "", ""
	env := l.Env()

	// D2R's own tables, said outright so an "auto" can't find a mod.
	if !slices.Contains(env, "D2R_MOD_MPQ=0") {
		t.Errorf("env = %q", env)
	}
	for _, kv := range env {
		for _, p := range []string{"D2R_TUNNEL_", "D2R_CLASSIC_DIR=", "RUST_BACKTRACE="} {
			if strings.HasPrefix(kv, p) {
				t.Errorf("env has %s", kv)
			}
		}
	}
}

func TestBoxRefusesOddLogins(t *testing.T) {
	for name, change := range map[string]func(*Launch){
		"account with a line break": func(l *Launch) { l.Account = "dc42\nother" },
		"empty account":             func(l *Launch) { l.Account = "" },
		"long account":              func(l *Launch) { l.Account = strings.Repeat("a", 32) },
		"ticket with a line break":  func(l *Launch) { l.Ticket = "t1\nt2" },
		"ticket with a space":       func(l *Launch) { l.Ticket = "t1 t2" },
		"empty ticket":              func(l *Launch) { l.Ticket = "" },
		"tunnel token line break":   func(l *Launch) { l.TunnelToken = "a\nb" },
		"realm with a space":        func(l *Launch) { l.Realm = "realm host" },
		"realm as an option":        func(l *Launch) { l.Realm = "--check" },
	} {
		l := testLaunch()
		change(&l)
		if _, err := l.Box(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}

	l := testLaunch()
	l.Realm = "hf-realm.diablo2.org:6112"
	if _, err := l.Box(); err != nil {
		t.Errorf("realm with a port: %v", err)
	}
}
