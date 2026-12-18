package domain

import "time"

const (
	WorkspaceSchemaVersion = 1
	SettingsSchemaVersion  = 1
	DefaultListName        = "待办"
)

type SortMode string

const (
	SortModeManual   SortMode = "manual"
	SortModePriority SortMode = "priority"
	SortModeDueTime  SortMode = "dueTime"
)

func (s SortMode) Valid() bool {
	switch s {
	case SortModeManual, SortModePriority, SortModeDueTime:
		return true
	default:
		return false
	}
}

type Priority string

const (
	PriorityHigh   Priority = "high"
	PriorityMedium Priority = "medium"
	PriorityLow    Priority = "low"
)

func (p Priority) Valid() bool {
	switch p {
	case PriorityHigh, PriorityMedium, PriorityLow:
		return true
	default:
		return false
	}
}

func (p Priority) Rank() int {
	switch p {
	case PriorityHigh:
		return 0
	case PriorityMedium:
		return 1
	case PriorityLow:
		return 2
	default:
		return 1
	}
}

type PinMode string

const (
	PinModeDesktop PinMode = "desktop"
	PinModeTopmost PinMode = "topmost"
)

func (m PinMode) Valid() bool {
	return m == PinModeDesktop || m == PinModeTopmost
}

type ThemeMode string

const (
	ThemeSystem ThemeMode = "system"
	ThemeDark   ThemeMode = "dark"
	ThemeLight  ThemeMode = "light"
)

func (t ThemeMode) Valid() bool {
	return t == ThemeSystem || t == ThemeDark || t == ThemeLight
}

type WorkspaceData struct {
	SchemaVersion int        `json:"schemaVersion"`
	ActiveListID  string     `json:"activeListId"`
	Lists         []TaskList `json:"lists"`
	Tasks         []Task     `json:"tasks"`
}

type TaskList struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	SortMode  SortMode  `json:"sortMode"`
	Order     int       `json:"order"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type Task struct {
	ID          string     `json:"id"`
	ListID      string     `json:"listId"`
	Title       string     `json:"title"`
	Completed   bool       `json:"completed"`
	CompletedAt *time.Time `json:"completedAt,omitempty"`
	Priority    Priority   `json:"priority"`
	Notes       string     `json:"notes"`
	Subtasks    []Subtask  `json:"subtasks"`
	DueAt       *time.Time `json:"dueAt,omitempty"`
	Reminder    Reminder   `json:"reminder"`
	Order       int        `json:"order"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
}

type Subtask struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
	Order     int    `json:"order"`
}

type Reminder struct {
	Enabled      bool       `json:"enabled"`
	LeadMinutes  int        `json:"leadMinutes"`
	RemindAt     *time.Time `json:"remindAt,omitempty"`
	NotifiedAt   *time.Time `json:"notifiedAt,omitempty"`
	SnoozedUntil *time.Time `json:"snoozedUntil,omitempty"`
}

type WindowBounds struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

type HotkeyConfig struct {
	QuickAdd  string `json:"quickAdd"`
	TogglePin string `json:"togglePin"`
}

type Settings struct {
	SchemaVersion  int          `json:"schemaVersion"`
	Bounds         WindowBounds `json:"bounds"`
	ExpandedHeight int          `json:"expandedHeight"`
	PinMode        PinMode      `json:"pinMode"`
	PositionLocked bool         `json:"positionLocked"`
	Collapsed      bool         `json:"collapsed"`
	Opacity        float64      `json:"opacity"`
	Theme          ThemeMode    `json:"theme"`
	Hotkeys        HotkeyConfig `json:"hotkeys"`
	AutoStart      bool         `json:"autoStart"`
	DataPath       string       `json:"dataPath"`
}

func DefaultSettings() Settings {
	return Settings{
		SchemaVersion: SettingsSchemaVersion,
		Bounds: WindowBounds{
			X:      80,
			Y:      80,
			Width:  360,
			Height: 540,
		},
		ExpandedHeight: 540,
		PinMode:        PinModeDesktop,
		PositionLocked: false,
		Collapsed:      false,
		Opacity:        0.78,
		Theme:          ThemeSystem,
		Hotkeys: HotkeyConfig{
			QuickAdd:  "Ctrl+Alt+N",
			TogglePin: "Ctrl+Alt+P",
		},
		AutoStart: false,
		DataPath:  "",
	}
}

func ClampOpacity(v float64) float64 {
	if v < 0.25 {
		return 0.25
	}
	if v > 0.98 {
		return 0.98
	}
	return v
}

func NormalizeSettings(s Settings) Settings {
	def := DefaultSettings()
	if s.SchemaVersion <= 0 {
		s.SchemaVersion = SettingsSchemaVersion
	}
	if s.Bounds.Width < 300 {
		s.Bounds.Width = def.Bounds.Width
	}
	if s.Bounds.Height < 44 {
		s.Bounds.Height = def.Bounds.Height
	}
	if s.ExpandedHeight < 260 {
		if s.Bounds.Height >= 260 {
			s.ExpandedHeight = s.Bounds.Height
		} else {
			s.ExpandedHeight = def.ExpandedHeight
		}
	}
	if !s.PinMode.Valid() {
		s.PinMode = def.PinMode
	}
	if s.Opacity == 0 {
		s.Opacity = def.Opacity
	} else {
		s.Opacity = ClampOpacity(s.Opacity)
	}
	if !s.Theme.Valid() {
		s.Theme = def.Theme
	}
	if s.Hotkeys.QuickAdd == "" {
		s.Hotkeys.QuickAdd = def.Hotkeys.QuickAdd
	}
	if s.Hotkeys.TogglePin == "" {
		s.Hotkeys.TogglePin = def.Hotkeys.TogglePin
	}
	return s
}

type CreateTaskInput struct {
	ListID          string     `json:"listId"`
	Title           string     `json:"title"`
	Priority        Priority   `json:"priority"`
	Notes           string     `json:"notes"`
	DueAt           *time.Time `json:"dueAt,omitempty"`
	ReminderEnabled bool       `json:"reminderEnabled"`
	LeadMinutes     int        `json:"leadMinutes"`
}

type UpdateTaskInput struct {
	Title           *string    `json:"title,omitempty"`
	Priority        *Priority  `json:"priority,omitempty"`
	Notes           *string    `json:"notes,omitempty"`
	DueAtSet        bool       `json:"dueAtSet"`
	DueAt           *time.Time `json:"dueAt,omitempty"`
	ReminderEnabled *bool      `json:"reminderEnabled,omitempty"`
	LeadMinutes     *int       `json:"leadMinutes,omitempty"`
}

type ListView struct {
	List      TaskList `json:"list"`
	Active    []Task   `json:"active"`
	Completed []Task   `json:"completed"`
}
