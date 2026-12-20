package curriculum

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

// LoadFromFS loads all tier JSON files from an embedded or OS filesystem.
func LoadFromFS(fsys fs.FS, dir string) ([]model.Tier, error) {
	entries, err := fs.ReadDir(fsys, dir)
	if err != nil {
		return nil, fmt.Errorf("read curriculum dir %q: %w", dir, err)
	}

	var tiers []model.Tier
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		raw, err := fs.ReadFile(fsys, filepath.ToSlash(filepath.Join(dir, e.Name())))
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", e.Name(), err)
		}
		var tier model.Tier
		if err := json.Unmarshal(raw, &tier); err != nil {
			return nil, fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		sort.Slice(tier.Lessons, func(i, j int) bool {
			return tier.Lessons[i].Order < tier.Lessons[j].Order
		})
		for i := range tier.Lessons {
			tier.Lessons[i].TierID = tier.ID
		}
		tiers = append(tiers, tier)
	}

	sort.Slice(tiers, func(i, j int) bool {
		return tiers[i].Number < tiers[j].Number
	})
	return tiers, nil
}

// LoadFromDisk allows overriding embedded lessons with a local curriculum folder.
func LoadFromDisk(dir string) ([]model.Tier, error) {
	return LoadFromFS(os.DirFS(dir), ".")
}

// FlattenLessons returns all lessons in curriculum order for next/prev navigation.
func FlattenLessons(tiers []model.Tier) []model.Lesson {
	var all []model.Lesson
	for _, t := range tiers {
		all = append(all, t.Lessons...)
	}
	return all
}

// FindNextLesson returns the lesson following currentID, if any.
func FindNextLesson(tiers []model.Tier, currentID string) (*model.Lesson, bool) {
	all := FlattenLessons(tiers)
	for i, l := range all {
		if l.ID == currentID && i+1 < len(all) {
			next := all[i+1]
			return &next, true
		}
	}
	return nil, false
}
