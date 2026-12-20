package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSampleTOMLRoundtripAndLoad(t *testing.T) {
	tmp := t.TempDir()
	cfgPath := filepath.Join(tmp, "config.toml")

	written, err := WriteTemplate(cfgPath, false)
	if err != nil {
		t.Fatalf("WriteTemplate failed: %v", err)
	}
	if written != cfgPath {
		t.Fatalf("expected %s, got %s", cfgPath, written)
	}

	// Second call without force must error
	if _, err := WriteTemplate(cfgPath, false); err == nil {
		t.Fatalf("expected error overwriting existing config without force")
	}

	cfg, loadedPath, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load sample config failed: %v", err)
	}
	if loadedPath != cfgPath {
		t.Errorf("expected loadedPath=%s, got %s", cfgPath, loadedPath)
	}
	if !cfg.Neovim.Number || !cfg.Neovim.RelativeNumber || !cfg.Neovim.ExpandTab || !cfg.Neovim.AutoIndent {
		t.Errorf("expected default Neovim booleans true, got %+v", cfg.Neovim)
	}
	if cfg.Neovim.TabStop != 2 || cfg.Neovim.ShiftWidth != 2 {
		t.Errorf("expected tabstop=2 shiftwidth=2, got ts=%d sw=%d", cfg.Neovim.TabStop, cfg.Neovim.ShiftWidth)
	}

	// Override values in custom TOML
	custom := `
lang = "en"
progress_path = "~/my-progress.json"

[debug]
enabled = true
log_path = "/tmp/test-vimmaster.log"
keep_temp = true

[neovim]
number = true
relativenumber = false
tabstop = 4
shiftwidth = 4
expandtab = false
autoindent = true
colorscheme = "retrobox"
extra_commands = ["inoremap jk <Esc>"]

[practice]
strict_no_arrows = true
show_timer = false
hud_height = 9
par_multiplier = 1.25
`
	if err := os.WriteFile(cfgPath, []byte(custom), 0o644); err != nil {
		t.Fatalf("write custom config: %v", err)
	}

	cfg2, _, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("Load custom config failed: %v", err)
	}
	if cfg2.Lang != "en" || !strings.HasSuffix(cfg2.ProgressPath, "my-progress.json") || strings.HasPrefix(cfg2.ProgressPath, "~") {
		t.Errorf("unexpected general settings: lang=%q progress=%q", cfg2.Lang, cfg2.ProgressPath)
	}
	if !cfg2.Debug.Enabled || !cfg2.Debug.KeepTemp || cfg2.Debug.LogPath != "/tmp/test-vimmaster.log" {
		t.Errorf("unexpected debug settings: %+v", cfg2.Debug)
	}
	if cfg2.Neovim.TabStop != 4 || cfg2.Neovim.ExpandTab != false || cfg2.Neovim.RelativeNumber != false || cfg2.Neovim.ColorScheme != "retrobox" {
		t.Errorf("unexpected neovim settings: %+v", cfg2.Neovim)
	}
	if len(cfg2.Neovim.ExtraCommands) != 1 || cfg2.Neovim.ExtraCommands[0] != "inoremap jk <Esc>" {
		t.Errorf("unexpected extra_commands: %+v", cfg2.Neovim.ExtraCommands)
	}
	if !cfg2.Practice.StrictNoArrows || cfg2.Practice.ShowTimer || cfg2.Practice.HUDHeight != 9 || cfg2.Practice.ParMultiplier != 1.25 {
		t.Errorf("unexpected practice settings: %+v", cfg2.Practice)
	}

	encoded, err := cfg2.FormatTOML()
	if err != nil || !strings.Contains(encoded, "tabstop = 4") {
		t.Errorf("FormatTOML failed or missing tabstop: err=%v out=%s", err, encoded)
	}
}

func TestConfigPathsNormalizationAndErrors(t *testing.T) {
	// ExpandPath variants
	if got := ExpandPath("   "); got != "" {
		t.Errorf("ExpandPath whitespace = %q, want empty", got)
	}
	if got := ExpandPath("~"); got == "" || got == "~" {
		t.Errorf("ExpandPath(~) = %q, expected home dir", got)
	}
	if got := ExpandPath("~/sub/file.toml"); !strings.HasSuffix(got, filepath.Join("sub", "file.toml")) || strings.HasPrefix(got, "~") {
		t.Errorf("ExpandPath(~/sub/file.toml) = %q", got)
	}
	if got := ExpandPath("/abs/path.toml"); got != "/abs/path.toml" {
		t.Errorf("ExpandPath(/abs/path.toml) = %q", got)
	}

	// DefaultConfigPath in a temp cwd (no local config.toml vs existing local config.toml)
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	tmpWD := t.TempDir()
	if err := os.Chdir(tmpWD); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	// Auto-discovery when neither ./config.toml nor xdg exists (isolate HOME too)
	t.Setenv("HOME", tmpWD)
	p1 := DefaultConfigPath()
	if filepath.Base(p1) != "config.toml" {
		t.Errorf("expected config.toml basename, got %q", p1)
	}

	// Load("") with no config file returns defaults and empty loadedPath
	cfgAuto, loaded, err := Load("")
	if err != nil || loaded != "" || cfgAuto.Neovim.TabStop != 2 {
		t.Errorf("Load(\"\") absent = (%+v, %q, %v)", cfgAuto, loaded, err)
	}

	// WriteTemplate("", false) writes ./config.toml in cwd; force=true overwrites
	written, err := WriteTemplate("", false)
	if err != nil {
		t.Fatalf("WriteTemplate default failed: %v", err)
	}
	if _, err := WriteTemplate(written, true); err != nil {
		t.Fatalf("WriteTemplate force=true failed: %v", err)
	}
	if got := DefaultConfigPath(); filepath.Base(got) != "config.toml" {
		t.Errorf("DefaultConfigPath with existing local = %q", got)
	}

	// XDG fallback discovery when local file is removed
	_ = os.Remove(written)
	xdgPath := filepath.Join(tmpWD, ".config", "vimmaster", "config.toml")
	if _, err := WriteTemplate(xdgPath, false); err != nil {
		t.Fatalf("WriteTemplate xdg failed: %v", err)
	}
	if got := DefaultConfigPath(); got != xdgPath {
		t.Errorf("DefaultConfigPath xdg = %q, want %q", got, xdgPath)
	}

	// Explicit missing file returns error
	if _, _, err := Load(filepath.Join(tmpWD, "missing.toml")); err == nil {
		t.Errorf("expected error for explicit missing config file")
	}

	// Corrupt TOML returns parse error
	badPath := filepath.Join(tmpWD, "bad.toml")
	if err := os.WriteFile(badPath, []byte("not = [valid toml"), 0o644); err != nil {
		t.Fatalf("write bad toml: %v", err)
	}
	if _, _, err := Load(badPath); err == nil {
		t.Errorf("expected error for corrupt TOML")
	}

	// Normalize clamps out-of-range values cleanly
	c := Config{
		Lang: "  VI ",
		Neovim: NeovimConfig{
			TabStop:       0,
			ShiftWidth:    0,
			ScrollOff:     -5,
			TimeoutLen:    10,
			ColorScheme:   "  ",
			ExtraCommands: nil,
		},
		Practice: PracticeConfig{
			HUDHeight:     2,
			ParMultiplier: -1,
		},
	}
	c.Normalize()
	if c.Lang != "vi" || c.Neovim.TabStop != 2 || c.Neovim.ShiftWidth != 2 || c.Neovim.ScrollOff != 0 ||
		c.Neovim.TimeoutLen != 500 || c.Neovim.ColorScheme != "habamax" || c.Neovim.ExtraCommands == nil ||
		c.Practice.HUDHeight != 5 || c.Practice.ParMultiplier != 1.0 {
		t.Errorf("Normalize lower bounds failed: %+v", c)
	}
	c.Practice.HUDHeight = 99
	c.Normalize()
	if c.Practice.HUDHeight != 12 {
		t.Errorf("Normalize HUDHeight upper clamp = %d, want 12", c.Practice.HUDHeight)
	}
}
