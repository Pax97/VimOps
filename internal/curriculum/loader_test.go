package curriculum

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestLoadFromFSAndHelpers(t *testing.T) {
	fsys := fstest.MapFS{
		"curr/README.md":   &fstest.MapFile{Data: []byte("ignored")},
		"curr/sub/a.json":  &fstest.MapFile{Data: []byte(`{}`)},
		"curr/tier2.json": &fstest.MapFile{Data: []byte(`{
			"id": "tier-2",
			"number": 2,
			"title": {"en": "Tier 2", "vi": "Chặng 2"},
			"lessons": [
				{"id": "l2-2", "order": 2, "title": {"en": "L2.2", "vi": "B2.2"}},
				{"id": "l2-1", "order": 1, "title": {"en": "L2.1", "vi": "B2.1"}}
			]
		}`)},
		"curr/tier1.json": &fstest.MapFile{Data: []byte(`{
			"id": "tier-1",
			"number": 1,
			"title": {"en": "Tier 1", "vi": "Chặng 1"},
			"lessons": [
				{"id": "l1-1", "order": 1, "title": {"en": "L1.1", "vi": "B1.1"}}
			]
		}`)},
	}

	tiers, err := LoadFromFS(fsys, "curr")
	if err != nil {
		t.Fatalf("LoadFromFS failed: %v", err)
	}
	if len(tiers) != 2 {
		t.Fatalf("expected 2 tiers, got %d", len(tiers))
	}
	if tiers[0].ID != "tier-1" || tiers[1].ID != "tier-2" {
		t.Errorf("tiers not sorted by Number: %+v", tiers)
	}
	if tiers[1].Lessons[0].ID != "l2-1" || tiers[1].Lessons[1].ID != "l2-2" {
		t.Errorf("lessons not sorted by Order: %+v", tiers[1].Lessons)
	}
	if tiers[1].Lessons[0].TierID != "tier-2" {
		t.Errorf("expected TierID populated, got %q", tiers[1].Lessons[0].TierID)
	}

	flat := FlattenLessons(tiers)
	if len(flat) != 3 || flat[0].ID != "l1-1" || flat[1].ID != "l2-1" || flat[2].ID != "l2-2" {
		t.Fatalf("unexpected FlattenLessons order: %+v", flat)
	}

	next, ok := FindNextLesson(tiers, "l1-1")
	if !ok || next.ID != "l2-1" {
		t.Errorf("FindNextLesson(l1-1) = (%v, %v), want l2-1", next, ok)
	}
	next2, ok2 := FindNextLesson(tiers, "l2-1")
	if !ok2 || next2.ID != "l2-2" {
		t.Errorf("FindNextLesson(l2-1) = (%v, %v), want l2-2", next2, ok2)
	}
	if _, ok := FindNextLesson(tiers, "l2-2"); ok {
		t.Errorf("expected no next lesson after final lesson")
	}
	if _, ok := FindNextLesson(tiers, "nonexistent"); ok {
		t.Errorf("expected no next lesson for nonexistent ID")
	}
}

func TestLoadFromDiskAndErrors(t *testing.T) {
	tmp := t.TempDir()
	validJSON := `{"id":"t1","number":1,"lessons":[{"id":"a","order":1}]}`
	if err := os.WriteFile(filepath.Join(tmp, "t1.json"), []byte(validJSON), 0o644); err != nil {
		t.Fatalf("write json: %v", err)
	}
	tiers, err := LoadFromDisk(tmp)
	if err != nil || len(tiers) != 1 || len(tiers[0].Lessons) != 1 {
		t.Fatalf("LoadFromDisk valid failed: tiers=%v err=%v", tiers, err)
	}

	// Corrupt JSON must return parse error
	badDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(badDir, "bad.json"), []byte(`{not-json`), 0o644); err != nil {
		t.Fatalf("write bad json: %v", err)
	}
	if _, err := LoadFromDisk(badDir); err == nil {
		t.Errorf("expected error for corrupt JSON")
	}

	// Missing directory must return read error
	if _, err := LoadFromDisk(filepath.Join(tmp, "does-not-exist")); err == nil {
		t.Errorf("expected error for missing directory")
	}
}
