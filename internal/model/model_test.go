package model

import "testing"

func TestLangToggleAndBilingualText(t *testing.T) {
	if got := LangVI.Toggle(); got != LangEN {
		t.Errorf("LangVI.Toggle() = %q, want %q", got, LangEN)
	}
	if got := LangEN.Toggle(); got != LangVI {
		t.Errorf("LangEN.Toggle() = %q, want %q", got, LangVI)
	}

	both := BilingualText{EN: "Hello", VI: "Xin chào"}
	if got := both.Get(LangVI); got != "Xin chào" {
		t.Errorf("both.Get(VI) = %q", got)
	}
	if got := both.Get(LangEN); got != "Hello" {
		t.Errorf("both.Get(EN) = %q", got)
	}

	enOnly := BilingualText{EN: "Only EN"}
	if got := enOnly.Get(LangVI); got != "Only EN" {
		t.Errorf("enOnly.Get(VI) = %q, want fallback EN", got)
	}

	viOnly := BilingualText{VI: "Chỉ VI"}
	if got := viOnly.Get(LangEN); got != "Chỉ VI" {
		t.Errorf("viOnly.Get(EN) = %q, want fallback VI", got)
	}
}

func TestLessonTotalPar(t *testing.T) {
	lesson := Lesson{
		Exercises: []Exercise{
			{ParKeys: 5},
			{ParKeys: 12},
			{ParKeys: 8},
		},
	}
	if got := lesson.TotalPar(); got != 25 {
		t.Errorf("TotalPar() = %d, want 25", got)
	}
	if got := (Lesson{}).TotalPar(); got != 0 {
		t.Errorf("empty TotalPar() = %d, want 0", got)
	}
}

func TestMedalRankAndGameDifficulty(t *testing.T) {
	if MedalRank(MedalGold) != 3 || MedalRank(MedalSilver) != 2 || MedalRank(MedalBronze) != 1 || MedalRank(MedalNone) != 0 {
		t.Errorf("unexpected MedalRank values: gold=%d silver=%d bronze=%d none=%d",
			MedalRank(MedalGold), MedalRank(MedalSilver), MedalRank(MedalBronze), MedalRank(MedalNone))
	}

	for _, d := range []GameDifficulty{DiffBeginner, DiffIntermediate, DiffAdvanced, DiffMaster} {
		if !ValidGameDifficulty(d) {
			t.Errorf("expected %q to be valid difficulty", d)
		}
	}
	if ValidGameDifficulty("") || ValidGameDifficulty("impossible") {
		t.Errorf("expected invalid difficulties to return false")
	}

	t1 := RushTask{Difficulty: DiffMaster}
	if got := t1.EffectiveDifficulty(DiffBeginner); got != DiffMaster {
		t.Errorf("EffectiveDifficulty with task diff = %q, want master", got)
	}
	t2 := RushTask{}
	if got := t2.EffectiveDifficulty(DiffAdvanced); got != DiffAdvanced {
		t.Errorf("EffectiveDifficulty fallback pack diff = %q, want advanced", got)
	}
	if got := t2.EffectiveDifficulty(""); got != DiffIntermediate {
		t.Errorf("EffectiveDifficulty fallback default = %q, want intermediate", got)
	}
}

func TestRushPackDefaultsAndEffectiveHelpers(t *testing.T) {
	// Default Rush pack (nil DurationSec, nil Shuffle, StopOnComplete=false)
	p := RushPack{}
	if got := p.EffectiveDuration(); got != 60 {
		t.Errorf("nil DurationSec -> %d, want 60", got)
	}
	if !p.EffectiveShuffle() {
		t.Errorf("default Rush pack should shuffle")
	}
	opts := p.DefaultRunOptions()
	if opts.Difficulty != FilterFull || opts.DurationSec != 60 || opts.StopOnComplete || !opts.Shuffle || !opts.ShowHints {
		t.Errorf("unexpected default Rush options: %+v", opts)
	}

	// Negative duration clamped to 0 (untimed)
	neg := -10
	pNeg := RushPack{DurationSec: &neg}
	if got := pNeg.EffectiveDuration(); got != 0 {
		t.Errorf("negative DurationSec -> %d, want 0", got)
	}

	// Explicit Exam pack (StopOnComplete=true, explicit Shuffle=true, explicit Duration=180)
	d180 := 180
	shufTrue := true
	exam := RushPack{DurationSec: &d180, StopOnComplete: true, Shuffle: &shufTrue}
	if got := exam.EffectiveDuration(); got != 180 {
		t.Errorf("explicit DurationSec -> %d, want 180", got)
	}
	if !exam.EffectiveShuffle() {
		t.Errorf("explicit Shuffle=true should return true")
	}
	examOpts := exam.DefaultRunOptions()
	if examOpts.ShowHints {
		t.Errorf("Exam default ShowHints should be false")
	}

	// Exam pack with nil Shuffle defaults to false
	examNoShuf := RushPack{StopOnComplete: true}
	if examNoShuf.EffectiveShuffle() {
		t.Errorf("Exam with nil Shuffle should default to false")
	}

	// Category helpers on Tier and RushPack
	if got := (Tier{}).EffectiveCategory(); got != "vim" {
		t.Errorf("empty Tier.EffectiveCategory() = %q, want vim", got)
	}
	if got := (Tier{Category: "  CKS "}).EffectiveCategory(); got != "cks" {
		t.Errorf("Tier.EffectiveCategory() = %q, want cks", got)
	}
	if got := (RushPack{}).EffectiveCategory(); got != "general" {
		t.Errorf("empty RushPack.EffectiveCategory() = %q, want general", got)
	}
	if got := (RushPack{Category: " CKAD "}).EffectiveCategory(); got != "ckad" {
		t.Errorf("RushPack.EffectiveCategory() = %q, want ckad", got)
	}
}

func TestNewUserProgress(t *testing.T) {
	pDefault := NewUserProgress("")
	if pDefault.Lang != LangVI || pDefault.Lessons == nil || pDefault.Games == nil || pDefault.GameHistory == nil {
		t.Errorf("unexpected NewUserProgress(\"\"): %+v", pDefault)
	}
	pEN := NewUserProgress(LangEN)
	if pEN.Lang != LangEN {
		t.Errorf("expected LangEN, got %q", pEN.Lang)
	}
}
