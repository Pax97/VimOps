package game

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"

	"vimops/internal/model"
)

func TestLoadFromFSAndSorting(t *testing.T) {
	fsys := fstest.MapFS{
		"games/AUTHORING_GUIDE.md": &fstest.MapFile{Data: []byte("# guide")},
		"games/cka/nested.json":    &fstest.MapFile{Data: []byte(`{"id":"pack-cka","order":2,"difficulty":"advanced","tasks":[]}`)},
		"games/k8s/b.json":         &fstest.MapFile{Data: []byte(`{"id":"pack-b","order":1,"difficulty":"intermediate","tasks":[]}`)},
		"games/a.json":             &fstest.MapFile{Data: []byte(`{"id":"pack-a","order":1,"category":"vim","difficulty":"beginner","tasks":[]}`)},
		"games/first.json":         &fstest.MapFile{Data: []byte(`{"id":"pack-0","order":0,"difficulty":"master","tasks":[]}`)},
	}

	packs, err := LoadFromFS(fsys, "games")
	if err != nil {
		t.Fatalf("LoadFromFS failed: %v", err)
	}
	if len(packs) != 4 {
		t.Fatalf("expected 4 packs, got %d", len(packs))
	}
	if packs[0].ID != "pack-0" || packs[1].ID != "pack-a" || packs[2].ID != "pack-b" || packs[3].ID != "pack-cka" {
		t.Errorf("unexpected pack sort order: %+v", packs)
	}
	if packs[2].EffectiveCategory() != "k8s" || packs[3].EffectiveCategory() != "cka" {
		t.Errorf("expected inferred folder categories k8s/cka, got %q/%q", packs[2].Category, packs[3].Category)
	}
}

func TestLoadFromDiskAndErrors(t *testing.T) {
	tmp := t.TempDir()
	subDir := filepath.Join(tmp, "cks")
	if err := os.MkdirAll(subDir, 0o755); err != nil {
		t.Fatalf("mkdir cks: %v", err)
	}
	if err := os.WriteFile(filepath.Join(subDir, "p1.json"), []byte(`{"id":"p1","order":1,"difficulty":"beginner","tasks":[{"id":"t1"}]}`), 0o644); err != nil {
		t.Fatalf("write pack: %v", err)
	}
	packs, err := LoadFromDisk(tmp)
	if err != nil || len(packs) != 1 || packs[0].ID != "p1" || packs[0].EffectiveCategory() != "cks" {
		t.Fatalf("LoadFromDisk nested failed: packs=%+v err=%v", packs, err)
	}

	badDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(badDir, "corrupt.json"), []byte(`{{{`), 0o644); err != nil {
		t.Fatalf("write corrupt: %v", err)
	}
	if _, err := LoadFromDisk(badDir); err == nil {
		t.Errorf("expected parse error for corrupt JSON")
	}

	if _, err := LoadFromDisk(filepath.Join(tmp, "missing-dir")); err == nil {
		t.Errorf("expected error for missing dir")
	}
}

func TestFilterPackTasksAndCountTasksByDifficulty(t *testing.T) {
	pack := model.RushPack{
		ID:         "mix",
		Difficulty: model.DiffIntermediate,
		Tasks: []model.RushTask{
			{ID: "t1", Difficulty: model.DiffBeginner},
			{ID: "t2"}, // inherits pack difficulty (intermediate)
			{ID: "t3", Difficulty: model.DiffAdvanced},
			{ID: "t4", Difficulty: model.DiffMaster},
			{ID: "t5", Difficulty: model.DiffMaster},
		},
	}

	counts := CountTasksByDifficulty(pack)
	if counts[model.FilterFull] != 5 ||
		counts[model.FilterBeginner] != 1 ||
		counts[model.FilterIntermediate] != 1 ||
		counts[model.FilterAdvanced] != 1 ||
		counts[model.FilterMaster] != 2 {
		t.Fatalf("unexpected difficulty counts: %+v", counts)
	}

	if got := FilterPackTasks(pack, ""); len(got) != 5 {
		t.Errorf("empty filter returned %d tasks, want 5", len(got))
	}
	if got := FilterPackTasks(pack, model.FilterFull); len(got) != 5 {
		t.Errorf("FilterFull returned %d tasks, want 5", len(got))
	}
	if got := FilterPackTasks(pack, model.FilterIntermediate); len(got) != 1 || got[0].ID != "t2" {
		t.Errorf("FilterIntermediate = %+v, want [t2]", got)
	}
	if got := FilterPackTasks(pack, model.FilterMaster); len(got) != 2 || got[0].ID != "t4" || got[1].ID != "t5" {
		t.Errorf("FilterMaster = %+v, want [t4, t5]", got)
	}
}
