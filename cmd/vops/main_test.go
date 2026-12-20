package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"vimops/internal/config"
	"vimops/internal/model"
	"vimops/internal/ui"
	"vimops/internal/validator"
)

func TestCLIHelpVersionAndUtilityFlags(t *testing.T) {
	tmp := t.TempDir()
	origWD, _ := os.Getwd()
	_ = os.Chdir(tmp)
	defer func() { _ = os.Chdir(origWD) }()
	t.Setenv("HOME", tmp)

	// 0. -h, --help, help, help validate, --version, -v
	for _, helpArgs := range [][]string{{"-h"}, {"--help"}, {"help"}} {
		var out, errBuf bytes.Buffer
		if code := run(helpArgs, &out, &errBuf, nil); code != 0 {
			t.Errorf("%v code = %d, want 0 (stderr=%s)", helpArgs, code, errBuf.String())
		}
		helpOut := out.String()
		for _, want := range []string{
			"VimOps (vops)", "vops validate", "-h, --help", "-v, --version",
			"--config", "--init-config", "--force", "--print-config", "--check-env",
			"--lang", "--progress", "--curriculum-dir", "--games-dir", "--nvim",
			"--strict-arrows", "--debug", "--log", "--keep-temp",
		} {
			if !strings.Contains(helpOut, want) {
				t.Errorf("%v output missing %q:\n%s", helpArgs, want, helpOut)
			}
		}
		if errBuf.Len() != 0 {
			t.Errorf("%v should not write to stderr, got: %q", helpArgs, errBuf.String())
		}
	}
	{
		var out, errBuf bytes.Buffer
		if code := run([]string{"help", "validate"}, &out, &errBuf, nil); code != 0 {
			t.Errorf("help validate code = %d, want 0", code)
		}
		for _, want := range []string{"vops validate", "--spec", "--exercise", "--tier", "--file", "-h, --help"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("help validate missing %q:\n%s", want, out.String())
			}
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

	// 1. Unknown flag or unknown positional subcommand -> exit 2
	var out, errBuf bytes.Buffer
	if code := run([]string{"--does-not-exist"}, &out, &errBuf, nil); code != 2 {
		t.Errorf("unknown flag code = %d, want 2", code)
	}
	errBuf.Reset()
	if code := run([]string{"unknown-subcmd"}, &out, &errBuf, nil); code != 2 || !strings.Contains(errBuf.String(), "unknown command") {
		t.Errorf("unknown positional arg code = %d, err = %q", code, errBuf.String())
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

func TestCLIValidateSubcommand(t *testing.T) {
	tmp := t.TempDir()
	specPath := filepath.Join(tmp, "spec.vops")
	yamlPath := filepath.Join(tmp, "deploy.yaml")

	spec := model.SessionSpec{
		ID:         "k8s-test",
		Mode:       model.ModeTutor,
		Lang:       model.LangEN,
		Validators: config.Default().Validators,
		Exercises: []model.SessionExercise{
			{
				ID: "ex1",
				Validation: model.ValidationSpec{
					Type:          model.ValidateConfigSemantic,
					Format:        validator.FormatK8sYAML,
					ExternalCheck: validator.CheckK8sDryRunServer,
					Assertions: []model.SemanticAssertion{
						{
							Label: model.BilingualText{EN: "Replicas == 3"},
							Path:  "spec.replicas",
							Op:    "equals",
							Value: 3,
						},
					},
				},
			},
		},
	}
	specBytes, _ := json.Marshal(spec)
	_ = os.WriteFile(specPath, specBytes, 0o600)
	validYAML := "apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: web\nspec:\n  replicas: 3\n"
	_ = os.WriteFile(yamlPath, []byte(validYAML), 0o600)

	// 1. Help, unknown flag & unexpected positional arg
	var out, errBuf bytes.Buffer
	for _, helpArg := range []string{"-h", "--help"} {
		out.Reset()
		errBuf.Reset()
		if code := runValidate([]string{helpArg}, strings.NewReader(""), &out, &errBuf); code != 0 {
			t.Errorf("validate %s code = %d, want 0", helpArg, code)
		}
		for _, want := range []string{"vops validate", "--spec", "--exercise", "--tier", "--file", "-h, --help"} {
			if !strings.Contains(out.String(), want) {
				t.Errorf("validate %s missing %q:\n%s", helpArg, want, out.String())
			}
		}
		if errBuf.Len() != 0 {
			t.Errorf("validate %s should not write stderr, got %q", helpArg, errBuf.String())
		}
	}
	if code := runValidate([]string{"--nope"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Errorf("validate unknown flag code = %d, want 2", code)
	}
	if code := runValidate([]string{"--spec", specPath, "extra"}, strings.NewReader(""), &out, &errBuf); code != 2 {
		t.Errorf("validate unexpected arg code = %d, want 2", code)
	}

	// 2. Missing spec / corrupt spec / out-of-range exercise / missing file
	if code := runValidate([]string{}, strings.NewReader(""), &out, &errBuf); code != 1 {
		t.Errorf("validate missing --spec code = %d, want 1", code)
	}
	if code := runValidate([]string{"--spec", filepath.Join(tmp, "missing.vops")}, strings.NewReader(""), &out, &errBuf); code != 1 {
		t.Errorf("validate nonexistent spec code = %d, want 1", code)
	}
	badSpec := filepath.Join(tmp, "bad.vops")
	_ = os.WriteFile(badSpec, []byte("{bad"), 0o600)
	if code := runValidate([]string{"--spec", badSpec}, strings.NewReader(""), &out, &errBuf); code != 1 {
		t.Errorf("validate corrupt spec code = %d, want 1", code)
	}
	if code := runValidate([]string{"--spec", specPath, "--exercise", "99"}, strings.NewReader(""), &out, &errBuf); code != 1 {
		t.Errorf("validate out-of-range exercise code = %d, want 1", code)
	}
	if code := runValidate([]string{"--spec", specPath, "--file", filepath.Join(tmp, "missing.yaml")}, strings.NewReader(""), &out, &errBuf); code != 1 {
		t.Errorf("validate missing file code = %d, want 1", code)
	}

	// 3. Valid stdin validation via runWithIO ("validate" subcommand)
	out.Reset()
	errBuf.Reset()
	code := runWithIO([]string{"validate", "--spec", specPath, "--exercise", "1", "--tier", "offline"}, strings.NewReader(validYAML), &out, &errBuf, nil)
	if code != 0 {
		t.Fatalf("validate stdin failed (%d): %s", code, errBuf.String())
	}
	var rep validator.Report
	if err := json.Unmarshal(out.Bytes(), &rep); err != nil {
		t.Fatalf("decode report: %v (raw=%s)", err, out.String())
	}
	if !rep.Passed || !rep.SyntaxOK || rep.PassedCount != 1 {
		t.Errorf("expected passed report, got %+v", rep)
	}

	// 4. Valid --file validation with --tier=full (mode="off" skips external cleanly)
	out.Reset()
	errBuf.Reset()
	code = runWithIO([]string{"validate", "--spec", specPath, "--exercise", "1", "--tier", "full", "--file", yamlPath}, strings.NewReader(""), &out, &errBuf, nil)
	if code != 0 {
		t.Fatalf("validate --file full failed (%d): %s", code, errBuf.String())
	}
	var repFull validator.Report
	if err := json.Unmarshal(out.Bytes(), &repFull); err != nil {
		t.Fatalf("decode full report: %v", err)
	}
	if !repFull.Passed || repFull.External == nil || !repFull.External.Skipped {
		t.Errorf("expected passed full report with mode=off skip, got %+v", repFull)
	}

	// 5. Failing stdin reader returns exit code 1 cleanly
	out.Reset()
	errBuf.Reset()
	if code := runValidate([]string{"--spec", specPath, "--exercise", "1"}, errReader{}, &out, &errBuf); code != 1 {
		t.Errorf("validate failing stdin code = %d, want 1", code)
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) {
	return 0, errors.New("simulated stdin read error")
}
