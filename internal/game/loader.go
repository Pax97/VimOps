package game

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"sort"
	"strings"

	"vimops/internal/model"
)

// LoadFromFS recursively loads all *.json Rush/Exam game packs from an embedded or OS filesystem.
// Packs placed under a category subdirectory (e.g. games/cka/cka_mock_exam.json)
// automatically inherit that directory name as RushPack.Category when omitted in JSON.
func LoadFromFS(fsys fs.FS, dir string) ([]model.RushPack, error) {
	cleanRoot := path.Clean(strings.ReplaceAll(dir, "\\", "/"))
	if _, err := fs.Stat(fsys, cleanRoot); err != nil {
		return nil, fmt.Errorf("read games dir %q: %w", dir, err)
	}

	var packs []model.RushPack
	err := fs.WalkDir(fsys, cleanRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".json") {
			return nil
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("read game pack %s: %w", p, err)
		}
		var pack model.RushPack
		if err := json.Unmarshal(raw, &pack); err != nil {
			return fmt.Errorf("parse game pack %s: %w", p, err)
		}
		if strings.TrimSpace(pack.Category) == "" {
			if inferred := inferCategoryFromPath(cleanRoot, p); inferred != "" {
				pack.Category = inferred
			}
		}
		packs = append(packs, pack)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read games dir %q: %w", dir, err)
	}

	sort.Slice(packs, func(i, j int) bool {
		if packs[i].Order != packs[j].Order {
			return packs[i].Order < packs[j].Order
		}
		return packs[i].ID < packs[j].ID
	})
	return packs, nil
}

func inferCategoryFromPath(root, filePath string) string {
	rel := filePath
	if root != "." && root != "" {
		rel = strings.TrimPrefix(filePath, root+"/")
	}
	parts := strings.Split(rel, "/")
	if len(parts) >= 2 {
		return strings.ToLower(strings.TrimSpace(parts[0]))
	}
	return ""
}

// LoadFromDisk loads Rush game packs from a local directory.
func LoadFromDisk(dir string) ([]model.RushPack, error) {
	return LoadFromFS(os.DirFS(dir), ".")
}

// FilterPackTasks returns only the tasks inside a single RushPack matching filter.
// FilterFull (or empty) returns all tasks in the pack.
func FilterPackTasks(pack model.RushPack, filter model.DifficultyFilter) []model.RushTask {
	if filter == "" || filter == model.FilterFull {
		out := make([]model.RushTask, len(pack.Tasks))
		copy(out, pack.Tasks)
		return out
	}
	target := model.GameDifficulty(filter)
	out := make([]model.RushTask, 0, len(pack.Tasks))
	for _, task := range pack.Tasks {
		if task.EffectiveDifficulty(pack.Difficulty) == target {
			out = append(out, task)
		}
	}
	return out
}

// CountTasksByDifficulty counts how many tasks inside a single RushPack match each difficulty filter.
func CountTasksByDifficulty(pack model.RushPack) map[model.DifficultyFilter]int {
	counts := map[model.DifficultyFilter]int{
		model.FilterFull:         len(pack.Tasks),
		model.FilterBeginner:     0,
		model.FilterIntermediate: 0,
		model.FilterAdvanced:     0,
		model.FilterMaster:       0,
	}
	for _, task := range pack.Tasks {
		d := model.DifficultyFilter(task.EffectiveDifficulty(pack.Difficulty))
		counts[d]++
	}
	return counts
}
