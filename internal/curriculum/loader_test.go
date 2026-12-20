package curriculum

import (
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func TestLoadFromFSAndHelpers(t *testing.T) {
	fsys := fstest.MapFS{
		"curr/README.md": &fstest.MapFile{Data: []byte("ignored")},
		"curr/cks/tier1.json": &fstest.MapFile{Data: []byte(`{
			"id": "cks-tier-1",
			"number": 1,
			"title": {"en": "Tier 1: CKS", "vi": "Chặng 1: CKS"},
			"lessons": [{"id": "cks-1", "order": 1, "title": {"en": "1.1 CKS", "vi": "1.1 CKS"}}]
		}`)},
		"curr/cka/tier1.json": &fstest.MapFile{Data: []byte(`{
			"id": "cka-tier-1",
			"number": 1,
			"title": {"en": "Tier 1: CKA", "vi": "Chặng 1: CKA"},
			"lessons": [{"id": "cka-1", "order": 1, "title": {"en": "1.1 CKA", "vi": "1.1 CKA"}}]
		}`)},
		"curr/ckad/tier1.json": &fstest.MapFile{Data: []byte(`{
			"id": "ckad-tier-1",
			"number": 1,
			"title": {"en": "Tier 1: CKAD", "vi": "Chặng 1: CKAD"},
			"lessons": [{"id": "ckad-1", "order": 1, "title": {"en": "1.1 CKAD", "vi": "1.1 CKAD"}}]
		}`)},
		"curr/docker/tier1_b.json": &fstest.MapFile{Data: []byte(`{
			"id": "docker-tier-1b",
			"number": 1,
			"title": {"en": "Tier 1B: Docker", "vi": "Chặng 1B: Docker"},
			"lessons": [{"id": "dkr-2", "order": 1, "title": {"en": "1.1B Docker", "vi": "1.1B Docker"}}]
		}`)},
		"curr/docker/tier1_a.json": &fstest.MapFile{Data: []byte(`{
			"id": "docker-tier-1a",
			"number": 1,
			"title": {"en": "Tier 1A: Docker", "vi": "Chặng 1A: Docker"},
			"lessons": [{"id": "dkr-1", "order": 1, "title": {"en": "1.1A Docker", "vi": "1.1A Docker"}}]
		}`)},
		"curr/nginx/tier1.json": &fstest.MapFile{Data: []byte(`{
			"id": "nginx-tier-1",
			"number": 1,
			"title": {"en": "Tier 1: Nginx", "vi": "Chặng 1: Nginx"},
			"lessons": [{"id": "ngx-1", "order": 1, "title": {"en": "1.1 Nginx", "vi": "1.1 Nginx"}}]
		}`)},
		"curr/vim/tier2.json": &fstest.MapFile{Data: []byte(`{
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
	if len(tiers) != 8 {
		t.Fatalf("expected 8 tiers, got %d", len(tiers))
	}
	// Sorted by Category priority (vim -> ckad -> cka -> cks -> other alphabetically), then Number ascending, then ID ascending
	wantOrder := []string{"tier-1", "tier-2", "ckad-tier-1", "cka-tier-1", "cks-tier-1", "docker-tier-1a", "docker-tier-1b", "nginx-tier-1"}
	for i, wantID := range wantOrder {
		if tiers[i].ID != wantID {
			t.Errorf("tiers[%d].ID = %q, want %q", i, tiers[i].ID, wantID)
		}
	}
	if tiers[2].EffectiveCategory() != "ckad" || tiers[3].EffectiveCategory() != "cka" || tiers[4].EffectiveCategory() != "cks" || tiers[5].EffectiveCategory() != "docker" || tiers[7].EffectiveCategory() != "nginx" {
		t.Errorf("failed to infer categories from subdirectories: %+v", tiers)
	}
	if tiers[1].Lessons[0].ID != "l2-1" || tiers[1].Lessons[1].ID != "l2-2" {
		t.Errorf("lessons not sorted by Order: %+v", tiers[1].Lessons)
	}
	if tiers[1].Lessons[0].TierID != "tier-2" {
		t.Errorf("expected TierID populated, got %q", tiers[1].Lessons[0].TierID)
	}

	flat := FlattenLessons(tiers)
	if len(flat) != 9 || flat[0].ID != "l1-1" || flat[1].ID != "l2-1" || flat[2].ID != "l2-2" {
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
	if _, ok := FindNextLesson(tiers, "ngx-1"); ok {
		t.Errorf("expected no next lesson after final lesson")
	}
	if _, ok := FindNextLesson(tiers, "nonexistent"); ok {
		t.Errorf("expected no next lesson for nonexistent ID")
	}
}

func TestLoadFromDiskAndErrors(t *testing.T) {
	tmp := t.TempDir()
	ckadDir := filepath.Join(tmp, "ckad")
	if err := os.MkdirAll(ckadDir, 0o755); err != nil {
		t.Fatalf("mkdir ckad: %v", err)
	}
	validJSON := `{"id":"t1","number":1,"lessons":[{"id":"a","order":1}]}`
	if err := os.WriteFile(filepath.Join(ckadDir, "t1.json"), []byte(validJSON), 0o644); err != nil {
		t.Fatalf("write json: %v", err)
	}
	tiers, err := LoadFromDisk(tmp)
	if err != nil || len(tiers) != 1 || len(tiers[0].Lessons) != 1 || tiers[0].EffectiveCategory() != "ckad" {
		t.Fatalf("LoadFromDisk nested valid failed: tiers=%+v err=%v", tiers, err)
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
