package domain

import "time"

const (
	WorkspaceSchemaVersion = 1
	SettingsSchemaVersion  = 2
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

type CollapseStyle string

const (
	CollapseStyleBar     CollapseStyle = "bar"
	CollapseStyleCapsule CollapseStyle = "capsule"
)

func (c CollapseStyle) Valid() bool {
	return c == CollapseStyleBar || c == CollapseStyleCapsule
}

type AnchorCorner string

const (
	AnchorTopLeft     AnchorCorner = "top-left"
	AnchorTopRight    AnchorCorner = "top-right"
	AnchorBottomLeft  AnchorCorner = "bottom-left"
	AnchorBottomRight AnchorCorner = "bottom-right"
	AnchorCenter      AnchorCorner = "center"
)

func (a AnchorCorner) Valid() bool {
	switch a {
	case AnchorTopLeft, AnchorTopRight, AnchorBottomLeft, AnchorBottomRight, AnchorCenter:
		return true
	default:
		return false
	}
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

type TaskLink struct {
	ID     string `json:"id"`
	Label  string `json:"label"`
	Target string `json:"target"`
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
	Links       []TaskLink `json:"links,omitempty"`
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
	SchemaVersion  int           `json:"schemaVersion"`
	Bounds         WindowBounds  `json:"bounds"`
	ExpandedBounds WindowBounds  `json:"expandedBounds"`
	ExpandedHeight int           `json:"expandedHeight"`
	PinMode        PinMode       `json:"pinMode"`
	PositionLocked bool          `json:"positionLocked"`
	Collapsed      bool          `json:"collapsed"`
	CollapseStyle  CollapseStyle `json:"collapseStyle"`
	AutoEdgeHide   bool          `json:"autoEdgeHide"`
	EdgeDocked     bool          `json:"edgeDocked"`
	DockSide       string        `json:"dockSide"` // "left" | "right" | "top"
	Opacity        float64       `json:"opacity"`
	FocusOpaque    bool          `json:"focusOpaque"`
	Theme          ThemeMode     `json:"theme"`
	Hotkeys        HotkeyConfig  `json:"hotkeys"`
	AutoStart      bool          `json:"autoStart"`
	DataPath       string        `json:"dataPath"`
}

func DefaultSettings() Settings {
	defBounds := WindowBounds{
		X:      80,
		Y:      80,
		Width:  360,
		Height: 540,
	}
	return Settings{
		SchemaVersion:  SettingsSchemaVersion,
		Bounds:         defBounds,
		ExpandedBounds: defBounds,
		ExpandedHeight: 540,
		PinMode:        PinModeDesktop,
		PositionLocked: false,
		Collapsed:      false,
		CollapseStyle:  CollapseStyleBar,
		AutoEdgeHide:   true,
		EdgeDocked:     false,
		DockSide:       "right",
		Opacity:        0.78,
		FocusOpaque:    true,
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
	if s.SchemaVersion < 2 {
		s.AutoEdgeHide = true
		s.SchemaVersion = SettingsSchemaVersion
	}
	if s.Bounds.Width < 20 {
		s.Bounds.Width = def.Bounds.Width
	}
	if s.Bounds.Height < 20 {
		s.Bounds.Height = def.Bounds.Height
	}
	if s.ExpandedHeight < 260 {
		if s.Bounds.Height >= 260 {
			s.ExpandedHeight = s.Bounds.Height
		} else {
			s.ExpandedHeight = def.ExpandedHeight
		}
	}
	if s.ExpandedBounds.Width < 300 || s.ExpandedBounds.Height < 260 {
		if !s.Collapsed && !s.EdgeDocked && s.Bounds.Width >= 300 && s.Bounds.Height >= 260 {
			s.ExpandedBounds = s.Bounds
		} else {
			s.ExpandedBounds = WindowBounds{
				X:      s.Bounds.X,
				Y:      s.Bounds.Y,
				Width:  def.Bounds.Width,
				Height: s.ExpandedHeight,
			}
		}
	}
	if !s.PinMode.Valid() {
		s.PinMode = def.PinMode
	}
	if !s.CollapseStyle.Valid() {
		s.CollapseStyle = def.CollapseStyle
	}
	if s.DockSide != "left" && s.DockSide != "right" && s.DockSide != "top" {
		s.DockSide = def.DockSide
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
