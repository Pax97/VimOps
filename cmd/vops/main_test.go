package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vimops/internal/ui"
)

func TestCLIHelpVersionAndUtilityFlags(t *testing.T) {
	tmp := t.TempDir()
	origWD, _ := os.Getwd()
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(origWD) }()
	t.Setenv("HOME", tmp)

	// 0. -h, --help, --version, -v
	for _, flagArg := range []string{"-h", "--help"} {
		var out, errBuf bytes.Buffer
		if code := run([]string{flagArg}, &out, &errBuf, nil); code != 0 {
			t.Errorf("%s code = %d, want 0 (stderr=%s)", flagArg, code, errBuf.String())
		}
		if !strings.Contains(out.String(), "VimOps (vops)") || !strings.Contains(out.String(), "-version") {
			t.Errorf("%s output missing VimOps usage:\n%s", flagArg, out.String())
		}
		if errBuf.Len() != 0 {
			t.Errorf("%s should not write to stderr, got: %q", flagArg, errBuf.String())
		}
	}
	for _, flagArg := range []string{"--version", "-v"} {
		var out, errBuf bytes.Buffer
		if code := run([]string{flagArg}, &out, &errBuf, nil); code != 0 {
			t.Errorf("%s code = %d, want 0", flagArg, code)
		}
		if !strings.Contains(out.String(), "VimOps (vops) v"+Version) {
			t.Errorf("%s output = %q, want VimOps (vops) v%s", flagArg, out.String(), Version)
		}
	}

	// 1. Unknown flag -> exit 2
	var out, errBuf bytes.Buffer
	if code := run([]string{"--does-not-exist"}, &out, &errBuf, nil); code != 2 {
		t.Errorf("unknown flag code = %d, want 2", code)
	}

	// 2. --init-config creates config.vops, second call fails, --force overwrites
	cfgPath := filepath.Join(tmp, "my.vops")
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--init-config", "--config", cfgPath}, &out, &errBuf, nil); code != 0 {
		t.Fatalf("--init-config failed (%d): %s", code, errBuf.String())
	}
	if !strings.Contains(out.String(), cfgPath) {
		t.Errorf("expected created path in stdout, got %q", out.String())
	}
	if code := run([]string{"--init-config", "--config", cfgPath}, &out, &errBuf, nil); code != 1 {
		t.Errorf("expected code 1 overwriting without --force, got %d", code)
	}
	if code := run([]string{"--init-config", "--force", "--config", cfgPath}, &out, &errBuf, nil); code != 0 {
		t.Errorf("expected code 0 with --force, got %d", code)
	}

	// 3. --print-config without config file + all CLI flag overrides
	out.Reset()
	errBuf.Reset()
	progPath := filepath.Join(tmp, "prog.vops")
	logPath := filepath.Join(tmp, "dbg.log")
	code := run([]string{
		"--print-config",
		"--lang", "en",
		"--progress", progPath,
		"--curriculum-dir", tmp,
		"--games-dir", tmp,
		"--nvim", "sh",
		"--log", logPath,
		"--keep-temp",
		"--strict-arrows",
	}, &out, &errBuf, nil)
	if code != 0 {
		t.Fatalf("--print-config failed (%d): %s", code, errBuf.String())
	}
	printed := out.String()
	for _, want := range []string{"No config file found", `lang = "en"`, "enabled = true", "keep_temp = true", "strict_no_arrows = true"} {
		if !strings.Contains(printed, want) {
			t.Errorf("--print-config missing %q:\n%s", want, printed)
		}
	}

	// 4. --print-config with explicit --config file + explicit --debug=false
	out.Reset()
	errBuf.Reset()
	code = run([]string{"--print-config", "--config", cfgPath, "--debug=false"}, &out, &errBuf, nil)
	if code != 0 || !strings.Contains(out.String(), "Loaded config file") {
		t.Errorf("--print-config with file failed: code=%d out=%s err=%s", code, out.String(), errBuf.String())
	}

	// 5. Missing explicit config file -> exit 1
	if code := run([]string{"--config", filepath.Join(tmp, "nope.vops")}, &out, &errBuf, nil); code != 1 {
		t.Errorf("missing config code = %d, want 1", code)
	}

	// 6. --check-env missing binary -> exit 1; default lookup
	out.Reset()
	errBuf.Reset()
	if code := run([]string{"--check-env", "--nvim", "vops-missing-bin-xyz"}, &out, &errBuf, nil); code != 1 {
		t.Errorf("--check-env missing bin code = %d, want 1", code)
	}
	out.Reset()
	errBuf.Reset()
	codeEnv := run([]string{"--check-env"}, &out, &errBuf, nil)
	if codeEnv == 0 && !strings.Contains(out.String(), "OK:") {
		t.Errorf("--check-env ready output missing OK: %q", out.String())
	}
}

func TestCLIStartupModesAndErrors(t *testing.T) {
	tmp := t.TempDir()
	origWD, _ := os.Getwd()
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(origWD) }()
	t.Setenv("HOME", tmp)

	// 1. Embedded fallback startup + mock TUI success
	var out, errBuf bytes.Buffer
	ranTUI := false
	code := run([]string{"--lang", "en", "--progress", filepath.Join(tmp, "p.vops")}, &out, &errBuf, func(app *ui.App) error {
		ranTUI = true
		if app == nil || app.View() == "" {
			t.Errorf("expected initialized UI App")
		}
		return nil
	})
	if code != 0 || !ranTUI {
		t.Fatalf("embedded startup failed: code=%d ran=%v err=%s", code, ranTUI, errBuf.String())
	}

	// 2. Local ./curriculum & ./games directory resolution + --lang vi + TUI error path
	currDir := filepath.Join(tmp, "curriculum")
	gamesDir := filepath.Join(tmp, "games")
	_ = os.MkdirAll(currDir, 0o755)
	_ = os.MkdirAll(gamesDir, 0o755)
	_ = os.WriteFile(filepath.Join(currDir, "t1.json"), []byte(`{"id":"t1","number":1,"lessons":[{"id":"l1","order":1}]}`), 0o644)
	_ = os.WriteFile(filepath.Join(gamesDir, "g1.json"), []byte(`{"id":"g1","order":1,"difficulty":"beginner","tasks":[{"id":"tk1"}]}`), 0o644)

	if dir, ok := resolveLocalDir("curriculum"); !ok || !strings.HasSuffix(dir, "curriculum") {
		t.Errorf("resolveLocalDir(curriculum) = (%q, %v)", dir, ok)
	}
	if _, ok := resolveLocalDir("missing-dir"); ok {
		t.Errorf("resolveLocalDir(missing-dir) should be false")
	}

	errBuf.Reset()
	code = run([]string{"--lang", "vi", "--progress", filepath.Join(tmp, "p2.vops")}, &out, &errBuf, func(app *ui.App) error {
		return errors.New("boom")
	})
	if code != 1 || !strings.Contains(errBuf.String(), "boom") {
		t.Errorf("expected TUI error exit 1, got code=%d err=%s", code, errBuf.String())
	}

	// 3. Explicit --curriculum-dir and --games-dir valid & invalid error paths
	code = run([]string{"--curriculum-dir", currDir, "--games-dir", gamesDir, "--progress", filepath.Join(tmp, "p3.vops")}, &out, &errBuf, func(app *ui.App) error {
		return nil
	})
	if code != 0 {
		t.Errorf("explicit valid dirs code = %d, want 0 (err=%s)", code, errBuf.String())
	}

	if code := run([]string{"--curriculum-dir", filepath.Join(tmp, "no-curr")}, &out, &errBuf, nil); code != 1 {
		t.Errorf("invalid --curriculum-dir code = %d, want 1", code)
	}
	if code := run([]string{"--curriculum-dir", currDir, "--games-dir", filepath.Join(tmp, "no-games")}, &out, &errBuf, nil); code != 1 {
		t.Errorf("invalid --games-dir code = %d, want 1", code)
	}
}
