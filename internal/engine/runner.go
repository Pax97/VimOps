package engine

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"vimops/internal/config"
	"vimops/internal/game"
	"vimops/internal/logger"
	"vimops/internal/model"
	"vimops/internal/validator"
)

// EnvStatus reports whether Neovim is installed and its version.
type EnvStatus struct {
	NvimPath    string
	NvimVersion string
	Ready       bool
	Err         error
}

// CheckEnvironment detects nvim (from customPath or PATH) and reads its first version line.
func CheckEnvironment(customNvimPath string) EnvStatus {
	var (
		path string
		err  error
	)
	if strings.TrimSpace(customNvimPath) != "" {
		path, err = exec.LookPath(customNvimPath)
	} else {
		path, err = exec.LookPath("nvim")
	}
	if err != nil {
		return EnvStatus{Ready: false, Err: err}
	}
	out, err := exec.Command(path, "--version").Output()
	if err != nil {
		return EnvStatus{NvimPath: path, Ready: false, Err: err}
	}
	firstLine := strings.Split(strings.TrimSpace(string(out)), "\n")[0]
	return EnvStatus{
		NvimPath:    path,
		NvimVersion: firstLine,
		Ready:       true,
	}
}

// PreparedSession holds temporary files, optional SSH tunnel, and the exec.Cmd ready for tea.ExecProcess.
type PreparedSession struct {
	Spec       model.SessionSpec
	TempDir    string
	ResultPath string
	KeepTemp   bool
	Log        *logger.Logger
	Cmd        *exec.Cmd
	Tunnel     *validator.SSHTunnel
}

// Prepare writes spec.json and init.lua into a temporary session folder and builds the nvim command.
func Prepare(assets fs.FS, spec model.SessionSpec, cfg config.Config, log *logger.Logger) (*PreparedSession, error) {
	nvimBin := "nvim"
	if strings.TrimSpace(cfg.NvimPath) != "" {
		nvimBin = cfg.NvimPath
	}
	nvimPath, err := exec.LookPath(nvimBin)
	if err != nil {
		return nil, fmt.Errorf("neovim (%s) not found — install with: brew install neovim", nvimBin)
	}

	tmpDir, err := os.MkdirTemp("", "vops-session-*")
	if err != nil {
		return nil, fmt.Errorf("create temp session dir: %w", err)
	}

	luaBytes, err := fs.ReadFile(assets, "internal/engine/lua/init.lua")
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return nil, fmt.Errorf("read embedded init.lua: %w", err)
	}
	luaPath := filepath.Join(tmpDir, "init.lua")
	if err := os.WriteFile(luaPath, luaBytes, 0o600); err != nil {
		_ = os.RemoveAll(tmpDir)
		return nil, fmt.Errorf("write init.lua: %w", err)
	}

	specBytes, err := json.MarshalIndent(spec, "", "  ")
	if err != nil {
		_ = os.RemoveAll(tmpDir)
		return nil, fmt.Errorf("marshal session spec: %w", err)
	}
	specPath := filepath.Join(tmpDir, "spec.vops")
	if err := os.WriteFile(specPath, specBytes, 0o600); err != nil {
		_ = os.RemoveAll(tmpDir)
		return nil, fmt.Errorf("write spec.vops: %w", err)
	}

	resultPath := filepath.Join(tmpDir, "result.vops")
	realFilePath := filepath.Join(tmpDir, "practice.txt")

	vopsBin := resolveVopsBinary()

	var tunnel *validator.SSHTunnel
	if cfg.Validators.Enabled && cfg.Validators.K8s.Mode == "ssh_tunnel" && sessionNeedsSemanticValidator(spec) {
		waitDur := time.Duration(cfg.Validators.ExternalTimeoutSec) * time.Second
		if waitDur <= 0 || waitDur > 8*time.Second {
			waitDur = 6 * time.Second
		}
		tun, tunErr := validator.StartSSHTunnel(context.Background(), "ssh", cfg.Validators.K8s.SSH, waitDur)
		if tunErr != nil {
			if cfg.Validators.StrictExternal {
				_ = os.RemoveAll(tmpDir)
				return nil, fmt.Errorf("start ssh tunnel for strict external validation: %w", tunErr)
			}
			log.Printf("ssh tunnel skipped (offline fallback): %v", tunErr)
		} else {
			tunnel = tun
			log.Printf("ssh tunnel ready at %s", tun.LocalAddr())
		}
	}

	cmd := exec.Command(nvimPath, "--clean", "-i", "NONE", "-u", luaPath)
	cmd.Dir = tmpDir
	env := append(os.Environ(),
		"VOPS_SPEC="+specPath,
		"VOPS_RESULT="+resultPath,
		"VOPS_REALFILE="+realFilePath,
		"VOPS_SESSIONDIR="+tmpDir,
		"VOPS_BIN="+vopsBin,
		"XDG_STATE_HOME="+tmpDir,
	)
	if cfg.Debug.Enabled {
		env = append(env, "VOPS_DEBUG=1")
		if cfg.Debug.LogPath != "" {
			env = append(env, "VOPS_LOG="+cfg.Debug.LogPath)
		}
	}
	cmd.Env = env

	log.Printf("prepared session id=%s mode=%s tmpDir=%s nvim=%s", spec.ID, spec.Mode, tmpDir, nvimPath)

	return &PreparedSession{
		Spec:       spec,
		TempDir:    tmpDir,
		ResultPath: resultPath,
		KeepTemp:   cfg.Debug.KeepTemp,
		Log:        log,
		Cmd:        cmd,
		Tunnel:     tunnel,
	}, nil
}

func resolveVopsBinary() string {
	if override := strings.TrimSpace(os.Getenv("VOPS_BIN")); override != "" {
		return override
	}
	if exe, err := os.Executable(); err == nil && exe != "" {
		return exe
	}
	return "vops"
}

func sessionNeedsSemanticValidator(spec model.SessionSpec) bool {
	for _, ex := range spec.Exercises {
		if ex.Validation.Type == model.ValidateConfigSemantic {
			return true
		}
	}
	return false
}

// CollectResult reads result.vops written by Neovim, closes any SSH tunnel, and cleans up TempDir unless KeepTemp is true.
func (p *PreparedSession) CollectResult() model.SessionResult {
	defer func() {
		if p.Tunnel != nil {
			_ = p.Tunnel.Close()
		}
		if p.KeepTemp {
			p.Log.Printf("keep_temp=true: preserving session directory %s", p.TempDir)
			return
		}
		_ = os.RemoveAll(p.TempDir)
	}()

	fallback := model.SessionResult{
		ID:      p.Spec.ID,
		Mode:    string(p.Spec.Mode),
		Aborted: true,
		ParKeys: p.Spec.ParKeys,
	}

	raw, err := os.ReadFile(p.ResultPath)
	if err != nil {
		p.Log.Printf("session id=%s result missing (%v), using fallback", p.Spec.ID, err)
		return fallback
	}
	var res model.SessionResult
	if err := json.Unmarshal(raw, &res); err != nil {
		p.Log.Printf("session id=%s result parse error (%v), using fallback", p.Spec.ID, err)
		return fallback
	}
	p.Log.Printf("session finished id=%s completed=%v aborted=%v keys=%d par=%d medal=%s timeMs=%d",
		res.ID, res.Completed, res.Aborted, res.Keystrokes, res.ParKeys, res.Medal, res.ElapsedMs)
	return res
}

// LessonToSpec builds a multi-exercise SessionSpec starting at exercise 1.
func LessonToSpec(lesson model.Lesson, lang model.Lang, cfg config.Config) model.SessionSpec {
	return LessonToSpecAt(lesson, lang, cfg, 1)
}

// LessonToSpecAt builds a multi-exercise SessionSpec starting at a 1-based startExercise index (for resuming).
func LessonToSpecAt(lesson model.Lesson, lang model.Lang, cfg config.Config, startExercise int) model.SessionSpec {
	if startExercise < 1 || startExercise > len(lesson.Exercises) {
		startExercise = 1
	}
	keys := make([]model.SessionKeyItem, 0, len(lesson.Keys))
	for _, k := range lesson.Keys {
		keys = append(keys, model.SessionKeyItem{
			Keys: k.Keys,
			Desc: k.Desc.Get(lang),
		})
	}

	exercises := make([]model.SessionExercise, 0, len(lesson.Exercises))
	totalPar := 0
	for i, ex := range lesson.Exercises {
		ft := ex.Filetype
		if ft == "" {
			ft = lesson.Filetype
		}
		exTitle := ex.Title.Get(lang)
		if exTitle == "" {
			if lang == model.LangVI {
				exTitle = fmt.Sprintf("Thực hành %d/%d", i+1, len(lesson.Exercises))
			} else {
				exTitle = fmt.Sprintf("Exercise %d/%d", i+1, len(lesson.Exercises))
			}
		}
		useReal := ex.Validation.Type == model.ValidateWrite ||
			ex.Validation.Type == model.ValidateMultiBuffer ||
			ex.Validation.Type == model.ValidateConfigSemantic ||
			len(ex.ExtraBuffers) > 0
		exKeys := make([]model.SessionKeyItem, 0, len(ex.RecommendedKeys))
		for _, ek := range ex.RecommendedKeys {
			exKeys = append(exKeys, model.SessionKeyItem{
				Keys: ek.Keys,
				Desc: ek.Desc.Get(lang),
			})
		}
		exercises = append(exercises, model.SessionExercise{
			Title:         exTitle,
			Objective:     ex.Objective.Get(lang),
			Hint:          ex.Hint.Get(lang),
			TipKeys:       ex.TipKeys,
			Keys:          exKeys,
			Theory:        ex.Theory.Get(lang),
			HelpRef:       ex.HelpRef,
			Filetype:      ft,
			HighlightRow:  ex.HighlightRow,
			InitialLines:  ex.InitialLines,
			InitialCursor: ex.InitialCursor,
			ExtraBuffers:  ex.ExtraBuffers,
			Validation:    ex.Validation,
			ParKeys:       ex.ParKeys,
			UseRealFile:   useReal,
		})
		totalPar += ex.ParKeys
	}

	return model.SessionSpec{
		ID:               lesson.ID,
		Mode:             model.ModeTutor,
		Lang:             lang,
		Title:            lesson.Title.Get(lang),
		Theory:           lesson.Theory.Get(lang),
		Keys:             keys,
		HelpRef:          lesson.HelpRef,
		VimTutorRef:      lesson.VimTutorRef,
		ParKeys:          totalPar,
		StartExercise:    startExercise,
		DiscourageArrows: lesson.DiscourageArrows,
		Exercises:        exercises,
		Neovim:           cfg.Neovim,
		Practice:         cfg.Practice,
		Validators:       cfg.Validators,
	}
}

// RushPackToSpec builds a continuous Rush or Timed/Untimed Exam SessionSpec from a RushPack and ephemeral Lobby options.
func RushPackToSpec(pack model.RushPack, opts model.RushRunOptions, lang model.Lang, cfg config.Config) model.SessionSpec {
	return RushPackToSpecWithResume(pack, opts, lang, cfg, nil)
}

// RushPackToSpecWithResume builds a Rush/Exam SessionSpec with an optional saved GameCheckpoint to resume.
func RushPackToSpecWithResume(pack model.RushPack, opts model.RushRunOptions, lang model.Lang, cfg config.Config, resume *model.GameCheckpoint) model.SessionSpec {
	filter := opts.Difficulty
	if filter == "" {
		filter = model.FilterFull
	}
	filteredTasks := game.FilterPackTasks(pack, filter)

	keys := make([]model.SessionKeyItem, 0, len(pack.RecommendedKeys))
	for _, k := range pack.RecommendedKeys {
		keys = append(keys, model.SessionKeyItem{
			Keys: k.Keys,
			Desc: k.Desc.Get(lang),
		})
	}

	exercises := make([]model.SessionExercise, 0, len(filteredTasks))
	totalPar := 0
	for _, task := range filteredTasks {
		ft := task.Filetype
		if ft == "" {
			ft = pack.Filetype
		}
		useReal := task.Validation.Type == model.ValidateWrite ||
			task.Validation.Type == model.ValidateMultiBuffer ||
			task.Validation.Type == model.ValidateConfigSemantic ||
			len(task.ExtraBuffers) > 0
		taskKeys := make([]model.SessionKeyItem, 0, len(task.RecommendedKeys))
		for _, tk := range task.RecommendedKeys {
			taskKeys = append(taskKeys, model.SessionKeyItem{
				Keys: tk.Keys,
				Desc: tk.Desc.Get(lang),
			})
		}
		taskTitle := task.Title.Get(lang)
		if taskTitle == "" {
			taskTitle = task.Prompt.Get(lang)
		}
		exercises = append(exercises, model.SessionExercise{
			ID:            task.ID,
			Title:         taskTitle,
			Objective:     task.Prompt.Get(lang),
			Hint:          task.Hint.Get(lang),
			TipKeys:       task.TipKeys,
			Keys:          taskKeys,
			Theory:        task.Theory.Get(lang),
			HelpRef:       task.HelpRef,
			Filetype:      ft,
			InitialLines:  task.InitialLines,
			InitialCursor: task.InitialCursor,
			ExtraBuffers:  task.ExtraBuffers,
			HighlightRow:  task.HighlightRow,
			Validation:    task.Validation,
			ParKeys:       task.ParKeys,
			UseRealFile:   useReal,
		})
		totalPar += task.ParKeys
	}

	title := pack.Title.Get(lang)
	if filter != model.FilterFull {
		title = fmt.Sprintf("%s [%s]", title, formatFilterLabel(filter, lang))
	}

	durSec := opts.DurationSec
	if durSec < 0 {
		durSec = 0
	}

	return model.SessionSpec{
		ID:               pack.ID,
		Mode:             model.ModeRush,
		Lang:             lang,
		Title:            title,
		Theory:           pack.Description.Get(lang),
		Keys:             keys,
		HelpRef:          pack.HelpRef,
		DurationSec:      durSec,
		PerTaskTimer:     opts.PerTaskTimer,
		RushShuffle:      opts.Shuffle,
		StopOnComplete:   opts.StopOnComplete,
		ShowHints:        opts.ShowHints,
		ParKeys:          totalPar,
		DiscourageArrows: pack.DiscourageArrows,
		Resume:           resume,
		Exercises:        exercises,
		Neovim:           cfg.Neovim,
		Practice:         cfg.Practice,
		Validators:       cfg.Validators,
	}
}

func formatFilterLabel(f model.DifficultyFilter, lang model.Lang) string {
	switch f {
	case model.FilterBeginner:
		if lang == model.LangVI {
			return "Cơ bản"
		}
		return "Beginner"
	case model.FilterIntermediate:
		if lang == model.LangVI {
			return "Trung cấp"
		}
		return "Intermediate"
	case model.FilterAdvanced:
		if lang == model.LangVI {
			return "Nâng cao"
		}
		return "Advanced"
	case model.FilterMaster:
		return "Master"
	default:
		if lang == model.LangVI {
			return "Tất cả"
		}
		return "Full"
	}
}
