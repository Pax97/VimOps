package ui

import "vimops/internal/model"

// Strings holds all localized UI copy for the Bubble Tea shell.
type Strings struct {
	AppTagline         string
	MenuTutorTitle     string
	MenuTutorDesc      string
	MenuGameTitle      string
	MenuGameDesc       string
	MenuStatsTitle     string
	MenuStatsDesc      string
	MenuLangTitle      string
	MenuLangDesc       string
	MenuQuitTitle      string
	MenuQuitDesc       string
	EnvReady           string
	EnvMissing         string
	EnvInstallHint     string
	ProgressSummary    string
	RankLabel          string
	FooterHome         string
	FooterTutorList    string
	FooterTheory       string
	FooterGameMenu     string
	FooterRushSetup    string
	FooterResult       string
	FooterStats        string
	FooterStatsHistory string
	TutorHeader        string
	TheoryHeader       string
	KeysCheatsheet     string
	ObjectiveLabel     string
	ReferenceLabel     string
	ParLabel           string
	BestLabel            string
	InProgressFmt        string
	StartPractice        string
	StartResumeFmt       string
	GameHeader        string
	GameRushSection   string
	GameAuthorHint    string
	RushScoreLabel    string
	RushClearedLabel  string
	RushComboLabel    string
	RushSkipsLabel    string
	RushFinishedTitle      string
	RushPausedTitleFmt     string
	RushKeysLabel          string
	DifficultyLabel    string
	DiffFull           string
	DiffBeginner       string
	DiffIntermediate   string
	DiffAdvanced       string
	DiffMaster         string
	SetupHeader        string
	SetupDifficulty    string
	SetupDuration      string
	SetupMode          string
	SetupOrder         string
	SetupHints         string
	SetupHintsOn       string
	SetupHintsOff      string
	SetupModeRush          string
	SetupModeExam          string
	SetupModeExamPerTask   string
	SetupOrderShuffle      string
	SetupOrderSeq          string
	SetupUntimed           string
	SetupMatchingTasks     string
	SetupEmptyWarn         string
	SetupResetHint         string
	SetupCheckpointFmt     string
	SetupCheckpointDiffFmt string
	SetupStartPrompt       string
	SetupResumePromptFmt   string
	ResultPassed         string
	ResultPausedFmt      string
	ResultAborted        string
	ResultExercisesLabel string
	ResultKeys           string
	ResultTime           string
	ResultMedal          string
	ResultXPGained       string
	ResultArrowWarn      string
	ActionNext           string
	ActionRetry          string
	ActionResumeFmt      string
	ActionResumeTaskFmt  string
	ActionBack           string
	StatsHeader        string
	StatsTabOverview   string
	StatsTabAnalytics  string
	StatsTabHistory    string
	StatsTutorByTier   string
	StatsGameRecords   string
	StatsByDifficulty  string
	StatsByDuration    string
	StatsHistoryTitle   string
	StatsTutorHistTitle string
	StatsHistorySource  string
	StatsSourceAll      string
	StatsSourceTutor    string
	StatsSourceGame     string
	StatsHistoryFilter  string
	StatsFilterAll      string
	StatsNoHistory      string
	StatsNoTutorHistory string
	StatsNotPlayed     string
	ErrorTitle         string
	CategoryLabel      string
	CategoryAll        string
}

func getStrings(lang model.Lang) Strings {
	if lang == model.LangVI {
		return Strings{
			AppTagline:         "Học Vim & Cấu hình DevOps (CKAD/CKA/CKS) từ Cơ bản đến Master",
			MenuTutorTitle:     "1. Tutor — Học Lý thuyết & Thực hành (Vim + DevOps Config)",
			MenuTutorDesc:      "Giáo trình song ngữ VI/EN: Vim Mastery + Kubernetes CKAD / CKA / CKS (lọc theo Tab)",
			MenuGameTitle:      "2. Rush & Exams — Luyện Phản xạ & Đề thi Thực chiến",
			MenuGameDesc:       "Rèn tốc độ, tối ưu thao tác & kiểm định kỹ năng đa lĩnh vực",
			MenuStatsTitle:     "3. Thống kê & Huy chương",
			MenuStatsDesc:      "Theo dõi tiến độ từng Chặng, XP, huy chương Vàng/Bạc/Đồng và kỷ lục Game",
			MenuLangTitle:      "4. Ngôn ngữ: Tiếng Việt (VI) ⇄ English (EN)",
			MenuLangDesc:       "Đổi tức thì giao diện, lý thuyết và HUD trong Neovim",
			MenuQuitTitle:      "5. Thoát",
			MenuQuitDesc:       "Lưu tiến độ và đóng VimOps",
			EnvReady:           "Neovim sẵn sàng",
			EnvMissing:         "Chưa tìm thấy Neovim (nvim) trong PATH",
			EnvInstallHint:     "Cài đặt trên macOS: brew install neovim  (sau đó mở lại app để vào thực hành)",
			ProgressSummary:    "Tiến độ Tutor",
			RankLabel:          "Cấp bậc",
			FooterHome:         "↑/↓ hoặc j/k: Chọn  •  Enter: Mở  •  L: Đổi VI/EN  •  q: Thoát",
			FooterTutorList:    "↑/↓ j/k: Chọn  •  Tab: Lọc nhóm  •  Enter: Lý thuyết  •  p: Thực hành  •  L: VI/EN  •  Esc/b: Menu",
			FooterTheory:       "Enter: Bắt đầu thực hành trong Neovim  •  L: Đổi VI/EN  •  Esc/b: Danh sách bài",
			FooterGameMenu:     "↑/↓ j/k: Chọn gói  •  Tab: Lọc nhóm  •  Enter: Cấu hình & Chơi  •  L: VI/EN  •  Esc/b: Menu",
			FooterRushSetup:    "↑/↓: Chọn  •  ←/→ h/l: Đổi  •  Enter: Chạy/Tiếp  •  n: Phiên mới  •  r: Mặc định  •  Esc/b: Quay lại",
			FooterResult:       "n: Gói/Bài kế tiếp  •  r: Chơi lại  •  Enter/b: Quay lại",
			FooterStats:        "Tab hoặc 1/2/3 hoặc ←/→: Đổi tab  •  j/k: Cuộn  •  L: VI/EN  •  Esc/b: Về Menu",
			FooterStatsHistory: "Tab hoặc 1/2/3: Đổi tab  •  m: Nguồn  •  f: Lọc Rush  •  j/k: Cuộn  •  L: VI/EN  •  Esc/b: Menu",
			TutorHeader:        "TUTOR — GIÁO TRÌNH TỪ CƠ BẢN ĐẾN MASTER",
			TheoryHeader:       "LÝ THUYẾT & HƯỚNG DẪN",
			KeysCheatsheet:     "Phím tắt trọng tâm",
			ObjectiveLabel:     "Mục tiêu thực hành",
			ReferenceLabel:     "Tài liệu gốc",
			ParLabel:           "Phím chuẩn (Par)",
			BestLabel:            "Kỷ lục cá nhân",
			InProgressFmt:        "Đang học (%d/%d bài tập)",
			StartPractice:        "▶ Nhấn [Enter] để mở Neovim và bắt đầu thực hành!",
			StartResumeFmt:       "▶ [Enter] Tiếp tục từ bài %d/%d  •  [r] Làm lại từ đầu",
			GameHeader:        "RUSH & EXAMS — LUYỆN PHẢN XẠ & KIỂM TRA (CƠ BẢN → MASTER)",
			GameRushSection:   "⚡ GÓI GAME RUSH & BÀI KIỂM TRA (games/*.json)",
			GameAuthorHint:    "Thêm đề mới: thả file .json vào ./games/ (xem games/AUTHORING_GUIDE.md)",
			RushScoreLabel:    "Tổng điểm (Score)",
			RushClearedLabel:  "Số câu hoàn thành",
			RushComboLabel:    "Max Combo",
			RushSkipsLabel:    "Bỏ qua (Skip)",
			RushFinishedTitle:      "HOÀN TẤT PHIÊN RUSH / EXAM!",
			RushPausedTitleFmt:     "ĐÃ LƯU CHECKPOINT (CÂU %d/%d)",
			RushKeysLabel:          "Bộ phím 80/20 khuyên dùng",
			DifficultyLabel:    "Độ khó",
			DiffFull:           "Full (Tất cả)",
			DiffBeginner:       "Cơ bản",
			DiffIntermediate:   "Trung cấp",
			DiffAdvanced:       "Nâng cao",
			DiffMaster:         "Master",
			SetupHeader:        "CẤU HÌNH PHIÊN RUSH / EXAM",
			SetupDifficulty:    "Cấp độ câu hỏi",
			SetupDuration:      "Thời lượng",
			SetupMode:          "Chế độ chơi",
			SetupOrder:         "Thứ tự câu",
			SetupHints:         "Gợi ý (Hint)",
			SetupHintsOn:       "Bật (Hiện gợi ý)",
			SetupHintsOff:      "Tắt (Tự nhớ phím)",
			SetupModeRush:          "Endless Rush",
			SetupModeExam:          "Exam (Tổng giờ)",
			SetupModeExamPerTask:   "Exam (Từng câu)",
			SetupOrderShuffle:      "Xáo trộn (Shuffle)",
			SetupOrderSeq:          "Tuần tự (Sequential)",
			SetupUntimed:           "∞ (Không giới hạn)",
			SetupMatchingTasks:     "Số câu phù hợp",
			SetupEmptyWarn:         "Không có câu hỏi nào ở cấp độ này trong gói hiện tại — hãy chọn cấp độ khác!",
			SetupResetHint:         "Cấu hình tạm thời cho phiên này — tự trở về mặc định của gói khi thoát Rush.",
			SetupCheckpointFmt:     "🔖 Checkpoint: Câu %d/%d (%d đã qua • %d pts • x%d)  •  [n] Phiên mới",
			SetupCheckpointDiffFmt: "🔖 Có Checkpoint (Câu %d/%d) — [c] Tiếp tục  •  [Enter] Chơi mới",
			SetupStartPrompt:       "▶ Nhấn [Enter] để bắt đầu trong Neovim!",
			SetupResumePromptFmt:   "▶ Nhấn [Enter] để tiếp tục từ Checkpoint (Câu %d/%d)!",
			ResultPassed:         "HOÀN THÀNH XUẤT SẮC!",
			ResultPausedFmt:      "TẠM DỪNG PHIÊN HỌC (%d/%d bài tập)",
			ResultAborted:        "ĐÃ DỪNG PHIÊN LUYỆN TẬP",
			ResultExercisesLabel: "Tiến độ bài tập",
			ResultKeys:           "Số phím đã bấm",
			ResultTime:           "Thời gian",
			ResultMedal:          "Huy chương",
			ResultXPGained:       "Điểm kinh nghiệm",
			ResultArrowWarn:      "Lưu ý: Bạn đã bấm phím mũi tên %d lần — hãy tập dùng h/j/k/l để tăng tốc!",
			ActionNext:           "[n] Bài tiếp theo",
			ActionRetry:          "[r] Thử lại để lấy Huy chương Vàng",
			ActionResumeFmt:      "[r] Tiếp tục từ bài %d/%d",
			ActionResumeTaskFmt:  "[r] Tiếp tục từ Checkpoint (Câu %d/%d)",
			ActionBack:           "[b] Quay lại",
			StatsHeader:          "THỐNG KÊ HỌC TẬP, PHÂN TÍCH & LỊCH SỬ",
			StatsTabOverview:     "1. Tổng quan",
			StatsTabAnalytics:    "2. Phân tích Rush",
			StatsTabHistory:      "3. Lịch sử",
			StatsTutorByTier:     "Tiến độ Giáo trình theo Chặng",
			StatsGameRecords:     "Kỷ lục Game Rush & Exam",
			StatsByDifficulty:    "Thống kê theo Cấp độ (Difficulty)",
			StatsByDuration:      "Thống kê theo Thời lượng (Duration)",
			StatsHistoryTitle:    "Lịch sử các phiên Rush / Exam gần đây",
			StatsTutorHistTitle:  "Lịch sử học Tutor gần đây",
			StatsHistorySource:   "Nguồn (m)",
			StatsSourceAll:       "Tất cả",
			StatsSourceTutor:     "Tutor",
			StatsSourceGame:      "Rush & Exam",
			StatsHistoryFilter:   "Cấp độ Rush (f)",
			StatsFilterAll:       "Tất cả",
			StatsNoHistory:       "Chưa có lịch sử chơi Rush/Exam nào. Hãy thử 1 phiên ở mục 2!",
			StatsNoTutorHistory:  "Chưa có lịch sử học Tutor nào. Hoàn thành ít nhất 1 bài tập ở mục 1!",
			StatsNotPlayed:     "Chưa chơi",
			ErrorTitle:         "Không thể khởi chạy Neovim",
			CategoryLabel:      "Nhóm (Tab)",
			CategoryAll:        "Tất cả",
		}
	}

	return Strings{
		AppTagline:         "Master Vim & DevOps Config Authoring (CKAD/CKA/CKS)",
		MenuTutorTitle:     "1. Tutor — Theory & Guided Practice (Vim + DevOps Config)",
		MenuTutorDesc:      "Bilingual VI/EN curriculum: Vim Mastery + Kubernetes CKAD / CKA / CKS (Tab to filter)",
		MenuGameTitle:      "2. Rush & Exams — Reflex Drills & Certification Mock Exams",
		MenuGameDesc:       "Build speed, optimize keystrokes & benchmark real-world skills",
		MenuStatsTitle:     "3. Progress & Medals",
		MenuStatsDesc:      "Track completion by Tier, XP, Gold/Silver/Bronze medals & Game records",
		MenuLangTitle:      "4. Language: English (EN) ⇄ Tiếng Việt (VI)",
		MenuLangDesc:       "Instantly toggle UI, lesson theory, and in-Neovim HUD language",
		MenuQuitTitle:      "5. Quit",
		MenuQuitDesc:       "Save progress and exit VimOps",
		EnvReady:           "Neovim ready",
		EnvMissing:         "Neovim (nvim) not found in PATH",
		EnvInstallHint:     "Install on macOS: brew install neovim  (then restart to launch exercises)",
		ProgressSummary:    "Tutor Progress",
		RankLabel:          "Rank",
		FooterHome:         "↑/↓ or j/k: Navigate  •  Enter: Select  •  L: Toggle VI/EN  •  q: Quit",
		FooterTutorList:    "↑/↓ j/k: Select  •  Tab: Filter track  •  Enter: Theory  •  p: Practice  •  L: VI/EN  •  Esc/b: Home",
		FooterTheory:       "Enter: Launch Practice in Neovim  •  L: Toggle VI/EN  •  Esc/b: Lesson list",
		FooterGameMenu:     "↑/↓ j/k: Select pack  •  Tab: Filter track  •  Enter: Setup & Play  •  L: VI/EN  •  Esc/b: Home",
		FooterRushSetup:    "↑/↓: Select  •  ←/→ h/l: Change  •  Enter: Start/Resume  •  n: New Run  •  r: Reset  •  Esc/b: Back",
		FooterResult:       "n: Next  •  r: Retry  •  Enter/b: Back",
		FooterStats:        "Tab or 1/2/3 or ←/→: Switch tab  •  j/k: Scroll  •  L: VI/EN  •  Esc/b: Home",
		FooterStatsHistory: "Tab or 1/2/3: Switch tab  •  m: Source  •  f: Filter Rush  •  j/k: Scroll  •  L: VI/EN  •  Esc/b: Home",
		TutorHeader:        "TUTOR — CURRICULUM FROM BASIC TO MASTER",
		TheoryHeader:       "THEORY & REFERENCE",
		KeysCheatsheet:     "Keybinding Cheatsheet",
		ObjectiveLabel:     "Practice Objective",
		ReferenceLabel:     "Official Reference",
		ParLabel:           "Par Keystrokes",
		BestLabel:            "Personal Best",
		InProgressFmt:        "In progress (%d/%d exercises)",
		StartPractice:        "▶ Press [Enter] to launch real Neovim and practice!",
		StartResumeFmt:       "▶ [Enter] Resume at Exercise %d/%d  •  [r] Restart from beginning",
		GameHeader:        "RUSH & EXAMS — REFLEX DRILLS & LEVEL ASSESSMENTS",
		GameRushSection:   "⚡ RUSH PACKS & SKILL EXAMS (games/*.json)",
		GameAuthorHint:    "Add custom packs: drop a .json file in ./games/ (see games/AUTHORING_GUIDE.md)",
		RushScoreLabel:    "Total Score",
		RushClearedLabel:  "Tasks Cleared",
		RushComboLabel:    "Max Combo",
		RushSkipsLabel:    "Skips",
		RushFinishedTitle:      "RUSH / EXAM SESSION COMPLETE!",
		RushPausedTitleFmt:     "CHECKPOINT SAVED (TASK %d/%d)",
		RushKeysLabel:          "Recommended 80/20 Keys",
		DifficultyLabel:    "Difficulty",
		DiffFull:           "Full (All)",
		DiffBeginner:       "Beginner",
		DiffIntermediate:   "Intermediate",
		DiffAdvanced:       "Advanced",
		DiffMaster:         "Master",
		SetupHeader:        "RUSH / EXAM SESSION SETUP",
		SetupDifficulty:    "Task Difficulty",
		SetupDuration:      "Duration",
		SetupMode:          "Play Mode",
		SetupOrder:         "Task Order",
		SetupHints:         "Hints",
		SetupHintsOn:       "On (Show hints)",
		SetupHintsOff:      "Off (No spoilers)",
		SetupModeRush:          "Endless Rush",
		SetupModeExam:          "Exam (Total)",
		SetupModeExamPerTask:   "Exam (Per-Task)",
		SetupOrderShuffle:      "Shuffle",
		SetupOrderSeq:          "Sequential",
		SetupUntimed:           "∞ (Untimed)",
		SetupMatchingTasks:     "Matching Tasks",
		SetupEmptyWarn:         "No tasks match this difficulty in this pack — pick another difficulty!",
		SetupResetHint:         "Temporary session settings — automatically reset to pack defaults on exit.",
		SetupCheckpointFmt:     "🔖 Checkpoint: Task %d/%d (%d cleared • %d pts • x%d)  •  [n] New Run",
		SetupCheckpointDiffFmt: "🔖 Saved Checkpoint (Task %d/%d) — [c] Resume  •  [Enter] Start New",
		SetupStartPrompt:       "▶ Press [Enter] to launch in Neovim!",
		SetupResumePromptFmt:   "▶ Press [Enter] to resume Checkpoint (Task %d/%d)!",
		ResultPassed:         "CHALLENGE PASSED!",
		ResultPausedFmt:      "SESSION PAUSED (%d/%d exercises)",
		ResultAborted:        "SESSION EXITED EARLY",
		ResultExercisesLabel: "Exercises done",
		ResultKeys:           "Keystrokes",
		ResultTime:           "Elapsed Time",
		ResultMedal:          "Medal",
		ResultXPGained:       "XP Earned",
		ResultArrowWarn:      "Coaching tip: You pressed arrow keys %d time(s) — practice h/j/k/l for speed!",
		ActionNext:           "[n] Next Lesson",
		ActionRetry:          "[r] Retry for Gold Medal",
		ActionResumeFmt:      "[r] Resume at Exercise %d/%d",
		ActionResumeTaskFmt:  "[r] Resume from Checkpoint (Task %d/%d)",
		ActionBack:           "[b] Back",
		StatsHeader:          "LEARNING STATS, ANALYTICS & HISTORY",
		StatsTabOverview:     "1. Overview",
		StatsTabAnalytics:    "2. Rush Analytics",
		StatsTabHistory:      "3. History",
		StatsTutorByTier:     "Curriculum Progress by Tier",
		StatsGameRecords:     "Rush & Exam High Scores",
		StatsByDifficulty:    "Analytics by Difficulty",
		StatsByDuration:      "Analytics by Duration",
		StatsHistoryTitle:    "Recent Rush / Exam Match History",
		StatsTutorHistTitle:  "Recent Tutor Learning History",
		StatsHistorySource:   "Source (m)",
		StatsSourceAll:       "All",
		StatsSourceTutor:     "Tutor",
		StatsSourceGame:      "Rush & Exam",
		StatsHistoryFilter:   "Rush filter (f)",
		StatsFilterAll:       "All",
		StatsNoHistory:       "No Rush/Exam match history yet. Play a session in Rush & Exams!",
		StatsNoTutorHistory:  "No Tutor learning history yet. Clear at least 1 exercise in Tutor!",
		StatsNotPlayed:     "Not played yet",
		ErrorTitle:         "Unable to launch Neovim",
		CategoryLabel:      "Track (Tab)",
		CategoryAll:        "All",
	}
}

func getRank(xp int, lang model.Lang) string {
	switch {
	case xp >= 1800:
		if lang == model.LangVI {
			return "Vim Master (Bậc thầy)"
		}
		return "Vim Master"
	case xp >= 1000:
		if lang == model.LangVI {
			return "Nghệ nhân Vim (Craftsman)"
		}
		return "Vim Craftsman"
	case xp >= 450:
		if lang == model.LangVI {
			return "Lữ khách Modal (Journeyman)"
		}
		return "Modal Journeyman"
	default:
		if lang == model.LangVI {
			return "Tân binh Vim (Apprentice)"
		}
		return "Vim Apprentice"
	}
}
