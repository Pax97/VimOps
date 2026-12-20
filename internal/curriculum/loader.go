package curriculum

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

// LoadFromFS recursively loads all *.json tier files from an embedded or OS filesystem.
// Files placed under a category subdirectory (e.g. curriculum/cka/tier1_cluster_ops.json)
// automatically inherit that directory name as Tier.Category when omitted in JSON.
func LoadFromFS(fsys fs.FS, dir string) ([]model.Tier, error) {
	cleanRoot := path.Clean(strings.ReplaceAll(dir, "\\", "/"))
	if _, err := fs.Stat(fsys, cleanRoot); err != nil {
		return nil, fmt.Errorf("read curriculum dir %q: %w", dir, err)
	}

	var tiers []model.Tier
	err := fs.WalkDir(fsys, cleanRoot, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".json") {
			return nil
		}
		raw, err := fs.ReadFile(fsys, p)
		if err != nil {
			return fmt.Errorf("read %s: %w", p, err)
		}
		var tier model.Tier
		if err := json.Unmarshal(raw, &tier); err != nil {
			return fmt.Errorf("parse %s: %w", p, err)
		}
		if strings.TrimSpace(tier.Category) == "" {
			if inferred := inferCategoryFromPath(cleanRoot, p); inferred != "" {
				tier.Category = inferred
			}
		}
		sort.Slice(tier.Lessons, func(i, j int) bool {
			return tier.Lessons[i].Order < tier.Lessons[j].Order
		})
		for i := range tier.Lessons {
			tier.Lessons[i].TierID = tier.ID
		}
		tiers = append(tiers, tier)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("read curriculum dir %q: %w", dir, err)
	}

	sort.Slice(tiers, func(i, j int) bool {
		ci := tiers[i].EffectiveCategory()
		cj := tiers[j].EffectiveCategory()
		ri, rj := categorySortRank(ci), categorySortRank(cj)
		if ri != rj {
			return ri < rj
		}
		if ci != cj {
			return ci < cj
		}
		if tiers[i].Number != tiers[j].Number {
			return tiers[i].Number < tiers[j].Number
		}
		return tiers[i].ID < tiers[j].ID
	})
	return tiers, nil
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

func categorySortRank(cat string) int {
	switch cat {
	case "vim":
		return 0
	case "ckad":
		return 1
	case "cka":
		return 2
	case "cks":
		return 3
	default:
		return 4
	}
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
