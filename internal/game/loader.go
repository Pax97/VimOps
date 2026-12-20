package game

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"vimmaster/internal/model"
)

// LoadFromFS loads all *.json Rush game packs from an embedded or OS filesystem.
func LoadFromFS(fsys fs.FS, dir string) ([]model.RushPack, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read games dir %q: %w", dir, err)
	}

	var packs []model.RushPack
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := fs.ReadFile(fsys, filepath.ToSlash(filepath.Join(dir, e.Name())))
		if err != nil {
			return nil, fmt.Errorf("read game pack %s: %w", e.Name(), err)
		}
		var pack model.RushPack
		if err := json.Unmarshal(raw, &pack); err != nil {
			return nil, fmt.Errorf("parse game pack %s: %w", e.Name(), err)
		}
		packs = append(packs, pack)
	}

	sort.Slice(packs, func(i, j int) bool {
		if packs[i].Order != packs[j].Order {
			return packs[i].Order < packs[j].Order
		}
		return packs[i].ID < packs[j].ID
	})
	return packs, nil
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
