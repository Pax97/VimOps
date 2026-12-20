package config

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
)

// Config holds all runtime settings loaded from Defaults -> config.vops -> CLI flags.
type Config struct {
	Lang            string           `toml:"lang" json:"lang"`
	DefaultCategory string           `toml:"default_category" json:"default_category"`
	ProgressPath    string           `toml:"progress_path" json:"progress_path"`
	CurriculumDir   string           `toml:"curriculum_dir" json:"curriculum_dir"`
	GamesDir        string           `toml:"games_dir" json:"games_dir"`
	NvimPath        string           `toml:"nvim_path" json:"nvim_path"`
	Debug           DebugConfig      `toml:"debug" json:"debug"`
	Neovim          NeovimConfig     `toml:"neovim" json:"neovim"`
	Practice        PracticeConfig   `toml:"practice" json:"practice"`
	Validators      ValidatorsConfig `toml:"validators" json:"validators"`
}

// ValidatorsConfig controls built-in semantic config validation and external CLI/SSH dry-run runners.
type ValidatorsConfig struct {
	Enabled              bool               `toml:"enabled" json:"enabled"`
	DefaultDebounceMs    int                `toml:"default_debounce_ms" json:"default_debounce_ms"`
	ExternalTimeoutSec   int                `toml:"external_timeout_sec" json:"external_timeout_sec"`
	StrictExternal       bool               `toml:"strict_external" json:"strict_external"`
	ShowDiagnosticsPanel bool               `toml:"show_diagnostics_panel" json:"show_diagnostics_panel"`
	K8s                  K8sValidatorConfig `toml:"k8s" json:"k8s"`
}

// K8sValidatorConfig configures optional local or SSH Kubernetes dry-run checks.
type K8sValidatorConfig struct {
	Mode            string             `toml:"mode" json:"mode"` // "off", "local", "ssh_exec", "ssh_tunnel"
	Tool            string             `toml:"tool" json:"tool"` // "kubectl", "kubeconform"
	KubectlPath     string             `toml:"kubectl_path" json:"kubectl_path"`
	KubeconformPath string             `toml:"kubeconform_path" json:"kubeconform_path"`
	Kubeconfig      string             `toml:"kubeconfig" json:"kubeconfig"`
	Context         string             `toml:"context" json:"context"`
	DryRun          string             `toml:"dry_run" json:"dry_run"` // "client", "server"
	Namespace       string             `toml:"namespace" json:"namespace"`
	SSH             SSHValidatorConfig `toml:"ssh" json:"ssh"`
}

// SSHValidatorConfig configures SSH exec or port-forward tunnel access to a remote lab server.
type SSHValidatorConfig struct {
	Host             string   `toml:"host" json:"host"`
	Port             int      `toml:"port" json:"port"`
	User             string   `toml:"user" json:"user"`
	IdentityFile     string   `toml:"identity_file" json:"identity_file"`
	ProxyJump        string   `toml:"proxy_jump" json:"proxy_jump"`
	ExtraArgs        []string `toml:"extra_args" json:"extra_args"`
	RemoteKubectl    string   `toml:"remote_kubectl" json:"remote_kubectl"`
	RemoteKubeconfig string   `toml:"remote_kubeconfig" json:"remote_kubeconfig"`
	TunnelLocalPort  int      `toml:"tunnel_local_port" json:"tunnel_local_port"`
	TunnelRemoteHost string   `toml:"tunnel_remote_host" json:"tunnel_remote_host"`
	TunnelRemotePort int      `toml:"tunnel_remote_port" json:"tunnel_remote_port"`
}

// DebugConfig controls diagnostic logging and temporary session retention.
type DebugConfig struct {
	Enabled  bool   `toml:"enabled" json:"enabled"`
	LogPath  string `toml:"log_path" json:"log_path"`
	KeepTemp bool   `toml:"keep_temp" json:"keep_temp"`
}

// NeovimConfig configures editor options applied inside the Neovim sandbox.
type NeovimConfig struct {
	Number         bool     `toml:"number" json:"number"`
	RelativeNumber bool     `toml:"relativenumber" json:"relativenumber"`
	TabStop        int      `toml:"tabstop" json:"tabstop"`
	ShiftWidth     int      `toml:"shiftwidth" json:"shiftwidth"`
	ExpandTab      bool     `toml:"expandtab" json:"expandtab"`
	AutoIndent     bool     `toml:"autoindent" json:"autoindent"`
	CursorLine     bool     `toml:"cursorline" json:"cursorline"`
	Wrap           bool     `toml:"wrap" json:"wrap"`
	ScrollOff      int      `toml:"scrolloff" json:"scrolloff"`
	TimeoutLen     int      `toml:"timeoutlen" json:"timeoutlen"`
	IgnoreCase     bool     `toml:"ignorecase" json:"ignorecase"`
	SmartCase      bool     `toml:"smartcase" json:"smartcase"`
	ColorScheme    string   `toml:"colorscheme" json:"colorscheme"`
	Clipboard      string   `toml:"clipboard" json:"clipboard"`
	ExtraCommands  []string `toml:"extra_commands" json:"extra_commands"`
}

// PracticeConfig controls HUD display and coaching behavior during lessons & games.
type PracticeConfig struct {
	StrictNoArrows bool    `toml:"strict_no_arrows" json:"strict_no_arrows"`
	ShowKeystrokes bool    `toml:"show_keystrokes" json:"show_keystrokes"`
	ShowTimer      bool    `toml:"show_timer" json:"show_timer"`
	HUDHeight      int     `toml:"hud_height" json:"hud_height"`
	ParMultiplier  float64 `toml:"par_multiplier" json:"par_multiplier"`
}

// Default returns the baseline configuration used when no config file or flags are provided.
func Default() Config {
	return Config{
		Lang:            "",
		DefaultCategory: "",
		ProgressPath:    "",
		CurriculumDir:   "",
		GamesDir:        "",
		NvimPath:        "",
		Debug: DebugConfig{
			Enabled:  false,
			LogPath:  "vops.log",
			KeepTemp: false,
		},
		Neovim: NeovimConfig{
			Number:         true,
			RelativeNumber: true,
			TabStop:        2,
			ShiftWidth:     2,
			ExpandTab:      true,
			AutoIndent:     true,
			CursorLine:     true,
			Wrap:           false,
			ScrollOff:      3,
			TimeoutLen:     500,
			IgnoreCase:     false,
			SmartCase:      false,
			ColorScheme:    "habamax",
			Clipboard:      "",
			ExtraCommands:  []string{},
		},
		Practice: PracticeConfig{
			StrictNoArrows: false,
			ShowKeystrokes: true,
			ShowTimer:      true,
			HUDHeight:      7,
			ParMultiplier:  1.0,
		},
		Validators: ValidatorsConfig{
			Enabled:              true,
			DefaultDebounceMs:    150,
			ExternalTimeoutSec:   12,
			StrictExternal:       false,
			ShowDiagnosticsPanel: true,
			K8s: K8sValidatorConfig{
				Mode:            "off",
				Tool:            "kubectl",
				KubectlPath:     "kubectl",
				KubeconformPath: "kubeconform",
				Kubeconfig:      "",
				Context:         "",
				DryRun:          "server",
				Namespace:       "",
				SSH: SSHValidatorConfig{
					Host:             "",
					Port:             22,
					User:             "",
					IdentityFile:     "",
					ProxyJump:        "",
					ExtraArgs:        []string{},
					RemoteKubectl:    "kubectl",
					RemoteKubeconfig: "",
					TunnelLocalPort:  16443,
					TunnelRemoteHost: "127.0.0.1",
					TunnelRemotePort: 6443,
				},
			},
		},
	}
}

// DefaultConfigPath checks ./config.vops in the current project directory first,
// then ~/.config/vops/config.vops, defaulting to ./config.vops for --init-config.
func DefaultConfigPath() string {
	if cwd, err := os.Getwd(); err == nil && cwd != "" {
		localCfg := filepath.Join(cwd, "config.vops")
		if _, statErr := os.Stat(localCfg); statErr == nil {
			return localCfg
		}
		if home, herr := os.UserHomeDir(); herr == nil && home != "" {
			xdg := filepath.Join(home, ".config", "vops", "config.vops")
			if _, statErr := os.Stat(xdg); statErr == nil {
				return xdg
			}
		}
		return localCfg
	}
	return "config.vops"
}

// ExpandPath resolves a leading "~" or "~/" to the current user's home directory.
func ExpandPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return ""
	}
	if p == "~" || strings.HasPrefix(p, "~/") {
		if home, err := os.UserHomeDir(); err == nil && home != "" {
			if p == "~" {
				return home
			}
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

// Load merges Defaults with a TOML config file.
// If explicitPath is empty, it checks DefaultConfigPath() and returns defaults if absent.
// If explicitPath is non-empty, a missing or unreadable file returns an error.
func Load(explicitPath string) (Config, string, error) {
	cfg := Default()

	targetPath := ExpandPath(explicitPath)
	isExplicit := targetPath != ""
	if !isExplicit {
		targetPath = DefaultConfigPath()
	}

	raw, err := os.ReadFile(targetPath)
	if err != nil {
		if !isExplicit && os.IsNotExist(err) {
			cfg.Normalize()
			return cfg, "", nil
		}
		return cfg, targetPath, fmt.Errorf("read config %q: %w", targetPath, err)
	}

	if _, err := toml.Decode(string(raw), &cfg); err != nil {
		return cfg, targetPath, fmt.Errorf("parse TOML config %q: %w", targetPath, err)
	}

	cfg.Normalize()
	return cfg, targetPath, nil
}

func resolveAbsPath(p string) string {
	p = ExpandPath(p)
	if p == "" {
		return ""
	}
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// Normalize expands ~ / relative paths and clamps numeric options to safe ranges.
func (c *Config) Normalize() {
	c.Lang = strings.ToLower(strings.TrimSpace(c.Lang))
	c.DefaultCategory = strings.ToLower(strings.TrimSpace(c.DefaultCategory))
	c.ProgressPath = resolveAbsPath(c.ProgressPath)
	c.CurriculumDir = resolveAbsPath(c.CurriculumDir)
	c.GamesDir = resolveAbsPath(c.GamesDir)
	c.NvimPath = ExpandPath(c.NvimPath)
	c.Debug.LogPath = resolveAbsPath(c.Debug.LogPath)

	if c.Neovim.TabStop < 1 {
		c.Neovim.TabStop = 2
	}
	if c.Neovim.ShiftWidth < 1 {
		c.Neovim.ShiftWidth = c.Neovim.TabStop
	}
	if c.Neovim.ScrollOff < 0 {
		c.Neovim.ScrollOff = 0
	}
	if c.Neovim.TimeoutLen < 50 {
		c.Neovim.TimeoutLen = 500
	}
	if strings.TrimSpace(c.Neovim.ColorScheme) == "" {
		c.Neovim.ColorScheme = "habamax"
	}
	if c.Neovim.ExtraCommands == nil {
		c.Neovim.ExtraCommands = []string{}
	}

	if c.Practice.HUDHeight < 5 {
		c.Practice.HUDHeight = 5
	}
	if c.Practice.HUDHeight > 12 {
		c.Practice.HUDHeight = 12
	}
	if c.Practice.ParMultiplier <= 0 {
		c.Practice.ParMultiplier = 1.0
	}

	c.Validators.Normalize()
}

// Normalize clamps validator timeouts, ports, paths, and enumerations to safe defaults.
func (v *ValidatorsConfig) Normalize() {
	if v.DefaultDebounceMs <= 0 {
		v.DefaultDebounceMs = 150
	} else if v.DefaultDebounceMs < 50 {
		v.DefaultDebounceMs = 50
	} else if v.DefaultDebounceMs > 2000 {
		v.DefaultDebounceMs = 2000
	}

	if v.ExternalTimeoutSec <= 0 {
		v.ExternalTimeoutSec = 12
	} else if v.ExternalTimeoutSec < 3 {
		v.ExternalTimeoutSec = 3
	} else if v.ExternalTimeoutSec > 60 {
		v.ExternalTimeoutSec = 60
	}

	v.K8s.Mode = strings.ToLower(strings.TrimSpace(v.K8s.Mode))
	switch v.K8s.Mode {
	case "off", "local", "ssh_exec", "ssh_tunnel":
	default:
		v.K8s.Mode = "off"
	}

	v.K8s.Tool = strings.ToLower(strings.TrimSpace(v.K8s.Tool))
	switch v.K8s.Tool {
	case "kubectl", "kubeconform":
	default:
		v.K8s.Tool = "kubectl"
	}

	v.K8s.DryRun = strings.ToLower(strings.TrimSpace(v.K8s.DryRun))
	switch v.K8s.DryRun {
	case "client", "server":
	default:
		v.K8s.DryRun = "server"
	}

	v.K8s.KubectlPath = ExpandPath(v.K8s.KubectlPath)
	if v.K8s.KubectlPath == "" {
		v.K8s.KubectlPath = "kubectl"
	}
	v.K8s.KubeconformPath = ExpandPath(v.K8s.KubeconformPath)
	if v.K8s.KubeconformPath == "" {
		v.K8s.KubeconformPath = "kubeconform"
	}
	v.K8s.Kubeconfig = ExpandPath(v.K8s.Kubeconfig)
	v.K8s.Context = strings.TrimSpace(v.K8s.Context)
	v.K8s.Namespace = strings.TrimSpace(v.K8s.Namespace)

	ssh := &v.K8s.SSH
	ssh.Host = strings.TrimSpace(ssh.Host)
	ssh.User = strings.TrimSpace(ssh.User)
	ssh.IdentityFile = ExpandPath(ssh.IdentityFile)
	ssh.ProxyJump = strings.TrimSpace(ssh.ProxyJump)
	ssh.RemoteKubectl = strings.TrimSpace(ssh.RemoteKubectl)
	if ssh.RemoteKubectl == "" {
		ssh.RemoteKubectl = "kubectl"
	}
	ssh.RemoteKubeconfig = strings.TrimSpace(ssh.RemoteKubeconfig)
	if ssh.ExtraArgs == nil {
		ssh.ExtraArgs = []string{}
	}
	if ssh.Port < 1 || ssh.Port > 65535 {
		ssh.Port = 22
	}
	if ssh.TunnelLocalPort < 1 || ssh.TunnelLocalPort > 65535 {
		ssh.TunnelLocalPort = 16443
	}
	if strings.TrimSpace(ssh.TunnelRemoteHost) == "" {
		ssh.TunnelRemoteHost = "127.0.0.1"
	} else {
		ssh.TunnelRemoteHost = strings.TrimSpace(ssh.TunnelRemoteHost)
	}
	if ssh.TunnelRemotePort < 1 || ssh.TunnelRemotePort > 65535 {
		ssh.TunnelRemotePort = 6443
	}
}

// FormatTOML encodes the effective configuration as TOML for --print-config.
func (c Config) FormatTOML() (string, error) {
	var buf bytes.Buffer
	enc := toml.NewEncoder(&buf)
	if err := enc.Encode(c); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// SampleTOML returns a documented starter config.vops template (TOML syntax).
func SampleTOML() string {
	return `# VimOps (vops) Configuration File (TOML syntax — config.vops)
# Precedence: CLI Flags > config.vops > Built-in Defaults
# Auto-discovery order: ./config.vops -> ~/.config/vops/config.vops

# UI & curriculum language: "vi" or "en" (empty = use saved preference in progress.vops)
lang = "vi"

# Optional default category filter when opening Tutor / Games: "" (All), "vim", "ckad", "cka", "cks"
default_category = ""

# Path to store user progress & game high scores (empty = ./progress.vops in current directory)
progress_path = ""

# Directory of curriculum *.json files (empty = ./curriculum in current directory, fallback to embedded)
curriculum_dir = ""

# Directory of Rush/Exam game *.json packs (empty = ./games in current directory, fallback to embedded)
games_dir = ""

# Custom path to Neovim binary (empty = auto-detect "nvim" in PATH)
nvim_path = ""

[debug]
# Enable detailed logging for both Go TUI and Neovim Lua sandbox
enabled = false
# Log output file path (relative paths resolve from current directory)
log_path = "vops.log"
# Keep temporary Neovim session folder (spec.vops, init.lua, result.vops) after exit
keep_temp = false

[neovim]
# Basic Neovim options applied automatically inside practice & game buffers
number = true
relativenumber = true
tabstop = 2
shiftwidth = 2
expandtab = true
autoindent = true
cursorline = true
wrap = false
scrolloff = 3
timeoutlen = 500
ignorecase = false
smartcase = false
# Built-in Neovim colorschemes: "habamax", "retrobox", "slate", "desert", "wildcharm"
colorscheme = "habamax"
# Set to "unnamedplus" to sync with OS clipboard
clipboard = ""
# Extra Vim Ex commands or custom keymaps executed on startup
# Example: ["inoremap jk <Esc>", "set list"]
extra_commands = []

[practice]
# Hardcore mode: disable arrow keys completely (<Nop>) instead of just warning
strict_no_arrows = false
# Show recently pressed keys ("Recent: d i \"") in the Neovim HUD
show_keystrokes = true
# Show elapsed timer in the Neovim HUD
show_timer = true
# Height of the top HUD split inside Neovim (5..12)
hud_height = 7
# Adjust Par threshold for medals (1.0 = standard, 1.2 = more forgiving, 0.9 = harder)
par_multiplier = 1.0

[validators]
# Enable semantic config validation engine (config_semantic tasks)
enabled = true
# Debounce interval (ms) for live offline semantic checks inside Neovim (50..2000)
default_debounce_ms = 150
# Timeout (seconds) for Tier-2 external CLI / SSH dry-run checks (3..60)
external_timeout_sec = 12
# If true, external/SSH dry-run must succeed to pass; if false, offline checks pass with a skip notice when unavailable
strict_external = false
# Show live per-assertion diagnostics (pass/fail + YAML error line) inside Neovim
show_diagnostics_panel = true

[validators.k8s]
# External validation mode: "off", "local", "ssh_exec", "ssh_tunnel"
mode = "off"
# External tool for local validation: "kubectl" or "kubeconform"
tool = "kubectl"
kubectl_path = "kubectl"
kubeconform_path = "kubeconform"
# Optional overrides for local or ssh_tunnel kubectl runs
kubeconfig = ""
context = ""
# kubectl dry-run strategy: "client" or "server" (never mutates cluster state)
dry_run = "server"
namespace = ""

[validators.k8s.ssh]
# SSH host or ~/.ssh/config alias (used when mode = "ssh_exec" or "ssh_tunnel")
host = ""
port = 22
# Leave empty to inherit ~/.ssh/config, current user, and ssh-agent
user = ""
identity_file = ""
proxy_jump = ""
# Optional safe SSH arguments, e.g. ["-o", "ConnectTimeout=5"]
extra_args = []
# Used by mode = "ssh_exec" (runs read-only dry-run on remote server via stdin)
remote_kubectl = "kubectl"
remote_kubeconfig = ""
# Used by mode = "ssh_tunnel" (opens ssh -N -L port-forward for the session)
tunnel_local_port = 16443
tunnel_remote_host = "127.0.0.1"
tunnel_remote_port = 6443
`
}

// WriteTemplate writes SampleTOML to path (creating parent directories).
func WriteTemplate(path string, force bool) (string, error) {
	resolved := ExpandPath(path)
	if resolved == "" {
		resolved = DefaultConfigPath()
	}
	if !force {
		if _, err := os.Stat(resolved); err == nil {
			return resolved, fmt.Errorf("config file already exists at %s (remove it or edit it directly)", resolved)
		}
	}
	if err := os.MkdirAll(filepath.Dir(resolved), 0o755); err != nil {
		return resolved, fmt.Errorf("create config directory: %w", err)
	}
	if err := os.WriteFile(resolved, []byte(SampleTOML()), 0o644); err != nil {
		return resolved, fmt.Errorf("write config file: %w", err)
	}
	return resolved, nil
}
