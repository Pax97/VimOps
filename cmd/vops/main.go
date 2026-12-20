package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	vimops "vimops"
	"vimops/internal/config"
	"vimops/internal/curriculum"
	"vimops/internal/engine"
	"vimops/internal/game"
	"vimops/internal/logger"
	"vimops/internal/model"
	"vimops/internal/storage"
	"vimops/internal/ui"
	"vimops/internal/validator"
)

// Version is the VimOps CLI release version (overridable via -ldflags "-X main.Version=...").
var Version = "1.0.0"

func main() {
	code := runWithIO(os.Args[1:], os.Stdin, os.Stdout, os.Stderr, func(app *ui.App) error {
		p := tea.NewProgram(app, tea.WithAltScreen())
		_, err := p.Run()
		return err
	})
	if code != 0 {
		os.Exit(code)
	}
}

func run(args []string, stdout, stderr io.Writer, runTUI func(*ui.App) error) int {
	return runWithIO(args, strings.NewReader(""), stdout, stderr, runTUI)
}

func runWithIO(args []string, stdin io.Reader, stdout, stderr io.Writer, runTUI func(*ui.App) error) int {
	if len(args) > 0 && args[0] == "validate" {
		return runValidate(args[1:], stdin, stdout, stderr)
	}

	fs := flag.NewFlagSet("vops", flag.ContinueOnError)
	var flagErr bytes.Buffer
	fs.SetOutput(&flagErr)

	versionFlag := fs.Bool("version", false, "Print VimOps version and exit")
	versionShort := fs.Bool("v", false, "Print VimOps version and exit (shorthand)")

	configFlag := fs.String("config", "", "Path to config file (default: ./config.vops or ~/.config/vops/config.vops)")
	initConfig := fs.Bool("init-config", false, "Generate a documented sample config.vops and exit")
	forceInit := fs.Bool("force", false, "Overwrite existing config.vops when used with --init-config")
	printConfig := fs.Bool("print-config", false, "Print effective merged configuration and exit")
	checkEnv := fs.Bool("check-env", false, "Check whether Neovim is installed and exit")

	langFlag := fs.String("lang", "", "Override UI/curriculum language: vi or en")
	progressFlag := fs.String("progress", "", "Override path to user progress file (default: ./progress.vops)")
	currDirFlag := fs.String("curriculum-dir", "", "Override external directory of curriculum JSON files")
	gamesDirFlag := fs.String("games-dir", "", "Override external directory of Rush/Exam JSON packs")
	nvimFlag := fs.String("nvim", "", "Override path to Neovim binary")

	debugFlag := fs.Bool("debug", false, "Enable debug logging for Go TUI and Neovim Lua runtime")
	logFlag := fs.String("log", "", "Override debug log file path (implies --debug)")
	keepTempFlag := fs.Bool("keep-temp", false, "Keep temporary Neovim session files after exit")

	strictArrowsFlag := fs.Bool("strict-arrows", false, "Hardcore mode: disable arrow keys inside Neovim")

	printUsage := func(w io.Writer) {
		fs.SetOutput(w)
		_, _ = fmt.Fprintf(w, "VimOps (%s) v%s — Learn & Master Vim for DevOps & Engineering\n\n", fs.Name(), Version)
		_, _ = fmt.Fprintf(w, "Usage:\n  %s [flags]\n\nFlags:\n", fs.Name())
		fs.PrintDefaults()
	}
	fs.Usage = func() {}

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(stdout)
			return 0
		}
		_, _ = io.Copy(stderr, &flagErr)
		printUsage(stderr)
		return 2
	}

	if *versionFlag || *versionShort {
		_, _ = fmt.Fprintf(stdout, "VimOps (vops) v%s\n", Version)
		return 0
	}

	// Utility command: --init-config
	if *initConfig {
		writtenPath, err := config.WriteTemplate(*configFlag, *forceInit)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Error: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprintf(stdout, "Created sample config at: %s\n", writtenPath)
		return 0
	}

	// Step 1: Load Defaults + config.vops
	cfg, loadedConfigPath, err := config.Load(*configFlag)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Error loading config: %v\n", err)
		return 1
	}

	// Step 2: Apply ONLY explicitly provided CLI flags (CLI > config.vops > Defaults)
	setFlags := make(map[string]bool)
	fs.Visit(func(f *flag.Flag) {
		setFlags[f.Name] = true
	})

	if setFlags["lang"] {
		cfg.Lang = *langFlag
	}
	if setFlags["progress"] {
		cfg.ProgressPath = *progressFlag
	}
	if setFlags["curriculum-dir"] {
		cfg.CurriculumDir = *currDirFlag
	}
	if setFlags["games-dir"] {
		cfg.GamesDir = *gamesDirFlag
	}
	if setFlags["nvim"] {
		cfg.NvimPath = *nvimFlag
	}
	if setFlags["debug"] {
		cfg.Debug.Enabled = *debugFlag
	}
	if setFlags["log"] {
		cfg.Debug.LogPath = *logFlag
		if !setFlags["debug"] {
			cfg.Debug.Enabled = true
		}
	}
	if setFlags["keep-temp"] {
		cfg.Debug.KeepTemp = *keepTempFlag
	}
	if setFlags["strict-arrows"] {
		cfg.Practice.StrictNoArrows = *strictArrowsFlag
	}

	cfg.Normalize()

	// Utility command: --print-config
	if *printConfig {
		if loadedConfigPath != "" {
			_, _ = fmt.Fprintf(stdout, "# Loaded config file: %s\n", loadedConfigPath)
		} else {
			_, _ = fmt.Fprintf(stdout, "# No config file found (using built-in defaults + CLI flags)\n")
		}
		out, err := cfg.FormatTOML()
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Error encoding config: %v\n", err)
			return 1
		}
		_, _ = fmt.Fprint(stdout, out)
		return 0
	}

	env := engine.CheckEnvironment(cfg.NvimPath)
	if *checkEnv {
		if env.Ready {
			_, _ = fmt.Fprintf(stdout, "OK: %s (%s)\n", env.NvimVersion, env.NvimPath)
			return 0
		}
		_, _ = fmt.Fprintf(stderr, "MISSING: Neovim (nvim) not found.\nInstall with: brew install neovim\n")
		return 1
	}

	// Initialize debug logger
	log, err := logger.New(cfg.Debug.Enabled, cfg.Debug.LogPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Warning: could not initialize debug log: %v\n", err)
		log, _ = logger.New(false, "")
	}
	defer func() { _ = log.Close() }()

	log.Printf("vops starting version=%s config=%q nvimReady=%v progressPath=%q", Version, loadedConfigPath, env.Ready, cfg.ProgressPath)

	var tiers []model.Tier
	if cfg.CurriculumDir != "" {
		log.Printf("loading curriculum from configured dir: %s", cfg.CurriculumDir)
		tiers, err = curriculum.LoadFromDisk(cfg.CurriculumDir)
	} else if localCurr, ok := resolveLocalDir("curriculum"); ok {
		log.Printf("loading curriculum from project dir: %s", localCurr)
		tiers, err = curriculum.LoadFromDisk(localCurr)
	} else {
		log.Printf("loading curriculum from embedded assets")
		tiers, err = curriculum.LoadFromFS(vimops.EmbeddedAssets, "curriculum")
	}
	if err != nil {
		log.Printf("error loading curriculum: %v", err)
		_, _ = fmt.Fprintf(stderr, "Error loading curriculum: %v\n", err)
		return 1
	}

	var packs []model.RushPack
	if cfg.GamesDir != "" {
		log.Printf("loading rush games from configured dir: %s", cfg.GamesDir)
		packs, err = game.LoadFromDisk(cfg.GamesDir)
	} else if localGames, ok := resolveLocalDir("games"); ok {
		log.Printf("loading rush games from project dir: %s", localGames)
		packs, err = game.LoadFromDisk(localGames)
	} else {
		log.Printf("loading rush games from embedded assets")
		packs, err = game.LoadFromFS(vimops.EmbeddedAssets, "games")
	}
	if err != nil {
		log.Printf("error loading rush games: %v", err)
		_, _ = fmt.Fprintf(stderr, "Error loading rush games: %v\n", err)
		return 1
	}

	store, err := storage.NewStore(cfg.ProgressPath)
	if err != nil {
		log.Printf("error initializing storage: %v", err)
		_, _ = fmt.Fprintf(stderr, "Error initializing progress storage: %v\n", err)
		return 1
	}
	log.Printf("using progress store: %s", store.Path())

	defaultLang := model.LangVI
	progress, err := store.Load(defaultLang)
	if err != nil {
		log.Printf("warning reading progress: %v", err)
		_, _ = fmt.Fprintf(stderr, "Warning: could not read saved progress: %v\n", err)
		progress = model.NewUserProgress(defaultLang)
	}

	switch cfg.Lang {
	case "en":
		progress.Lang = model.LangEN
	case "vi":
		progress.Lang = model.LangVI
	}

	app := ui.NewApp(vimops.EmbeddedAssets, cfg, log, store, progress, tiers, packs, env)
	if err := runTUI(app); err != nil {
		log.Printf("bubbletea error: %v", err)
		_, _ = fmt.Fprintf(stderr, "Error running VimOps: %v\n", err)
		return 1
	}
	log.Printf("vops exited cleanly")
	return 0
}

// runValidate executes `vops validate --spec <path> --exercise <n> --tier <offline|full> [--file <path>]`.
// It evaluates semantic config assertions (and optional allowlisted Tier-2 CLI/SSH dry-run) and prints JSON Report to stdout.
func runValidate(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("vops validate", flag.ContinueOnError)
	var flagErr bytes.Buffer
	fs.SetOutput(&flagErr)

	specPath := fs.String("spec", "", "Path to session spec.vops JSON file")
	exIdx := fs.Int("exercise", 1, "1-based exercise index inside spec")
	tier := fs.String("tier", "offline", "Validation tier: offline or full")
	filePath := fs.String("file", "", "Optional config file path (defaults to stdin)")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fs.SetOutput(stdout)
			fs.PrintDefaults()
			return 0
		}
		_, _ = io.Copy(stderr, &flagErr)
		return 2
	}

	if *specPath == "" {
		_, _ = fmt.Fprintln(stderr, "Error: --spec is required")
		return 1
	}

	rawSpec, err := os.ReadFile(*specPath)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Error reading spec: %v\n", err)
		return 1
	}

	var spec model.SessionSpec
	if err := json.Unmarshal(rawSpec, &spec); err != nil {
		_, _ = fmt.Fprintf(stderr, "Error parsing spec: %v\n", err)
		return 1
	}
	if *exIdx < 1 || *exIdx > len(spec.Exercises) {
		_, _ = fmt.Fprintf(stderr, "Error: exercise %d out of range (1..%d)\n", *exIdx, len(spec.Exercises))
		return 1
	}

	var contentBytes []byte
	if *filePath != "" {
		contentBytes, err = os.ReadFile(*filePath)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Error reading file: %v\n", err)
			return 1
		}
	} else {
		contentBytes, err = io.ReadAll(stdin)
		if err != nil {
			_, _ = fmt.Fprintf(stderr, "Error reading stdin: %v\n", err)
			return 1
		}
	}

	spec.Validators.Normalize()
	ex := spec.Exercises[*exIdx-1]
	reg := validator.NewDefaultRegistry()
	rep := reg.Validate(context.Background(), string(contentBytes), ex.Validation, spec.Lang, spec.Validators, *tier)

	out, err := json.Marshal(rep)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "Error encoding validation report: %v\n", err)
		return 1
	}
	_, _ = fmt.Fprintln(stdout, string(out))
	return 0
}

// resolveLocalDir returns ./<name> if it exists as a directory in the current working directory.
func resolveLocalDir(name string) (string, bool) {
	cwd, err := os.Getwd()
	if err != nil || cwd == "" {
		return "", false
	}
	dir := filepath.Join(cwd, name)
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return "", false
	}
	return dir, true
}
