package state

import (
	"slices"
	"time"

	"github.com/nsgo-dev/nsgo/core"
)

// OSCLayout controls where IINA's On-Screen Controller is positioned.
type OSCLayout string

const (
	OSCFloating OSCLayout = "floating"
	OSCBottom   OSCLayout = "bottom"
)

// RepeatMode controls playlist looping behavior.
type RepeatMode string

const (
	RepeatOff RepeatMode = "off"
	RepeatOne RepeatMode = "one"
	RepeatAll RepeatMode = "all"
)

// EndAction controls what happens when the current media finishes playing.
type EndAction string

const (
	EndNext  EndAction = "next"
	EndStop  EndAction = "stop"
	EndClose EndAction = "close"
)

// AspectRatioMode overrides the displayed video aspect ratio.
type AspectRatioMode string

const (
	AspectDefault AspectRatioMode = "default"
	Aspect16x9    AspectRatioMode = "16:9"
	Aspect4x3     AspectRatioMode = "4:3"
	Aspect21x9    AspectRatioMode = "21:9"
	Aspect1x1     AspectRatioMode = "1:1"
)

// SidebarMode controls which slide-over drawer is open.
type SidebarMode string

const (
	SidebarNone     SidebarMode = ""
	SidebarPlaylist SidebarMode = "playlist"
	SidebarSettings SidebarMode = "settings"
)

// SettingsTab selects the active tab in the Quick Settings sidebar.
type SettingsTab string

const (
	TabVideo    SettingsTab = "video"
	TabAudio    SettingsTab = "audio"
	TabSubtitle SettingsTab = "subtitle"
)

// PlaylistTab selects Playlist vs Chapters inside the Playlist sidebar.
type PlaylistTab string

const (
	TabPlaylist PlaylistTab = "playlist"
	TabChapters PlaylistTab = "chapters"
)

// PlaylistItem represents a single entry in the playback queue.
type PlaylistItem struct {
	Source string `json:"source"`
	Title  string `json:"title"`
}

// HistoryEntry records a recently played source and its resume position.
type HistoryEntry struct {
	Source    string  `json:"source"`
	Title     string  `json:"title"`
	Position  float64 `json:"position"`  // seconds
	Duration  float64 `json:"duration"`  // seconds
	UpdatedAt int64   `json:"updatedAt"` // unix seconds
}

// Preferences holds user-configurable player settings persisted across launches.
type Preferences struct {
	// UI
	Language      string    `json:"language"` // "auto", "zh", "en"
	OSCLayout     OSCLayout `json:"oscLayout"`
	ShowRemaining bool      `json:"showRemaining"`
	AutoHideOSC   bool      `json:"autoHideOSC"`
	OSCHideDelay  int       `json:"oscHideDelay"` // seconds
	OSDDuration   float64   `json:"osdDuration"`  // seconds

	// Playback
	ResumePlayback   bool      `json:"resumePlayback"`
	RememberPlaylist bool      `json:"rememberPlaylist"`
	HardwareDecode   bool      `json:"hardwareDecode"`
	ExactSeek        bool      `json:"exactSeek"`
	EndAction        EndAction `json:"endAction"`
	AutoLoadPlaylist bool      `json:"autoLoadPlaylist"`

	// Audio
	Volume float64 `json:"volume"`

	// Video
	AspectRatio AspectRatioMode `json:"aspectRatio"`

	// Subtitle
	SubtitleFontSize  float32 `json:"subtitleFontSize"`
	SubtitleOffset    float32 `json:"subtitleOffset"`
	SubtitleColor     string  `json:"subtitleColor"`     // hex e.g. "#ffffff"
	SubtitleBgOpacity float32 `json:"subtitleBgOpacity"` // 0.0 - 0.85
	SubtitleShadow    float32 `json:"subtitleShadow"`    // 0 - 10
	AutoLoadSub       bool    `json:"autoLoadSub"`

	// Input
	DoubleClickFS bool              `json:"doubleClickFS"`
	WheelVolume   bool              `json:"wheelVolume"`
	KeyBindings   map[string]string `json:"keyBindings,omitempty"`
}

// DefaultPreferences returns sensible IINA-aligned defaults.
func DefaultPreferences() Preferences {
	return Preferences{
		Language:          "auto",
		OSCLayout:         OSCFloating,
		ShowRemaining:     false,
		AutoHideOSC:       true,
		OSCHideDelay:      3,
		OSDDuration:       1.2,
		ResumePlayback:    true,
		RememberPlaylist:  true,
		HardwareDecode:    true,
		ExactSeek:         false,
		EndAction:         EndNext,
		AutoLoadPlaylist:  false,
		Volume:            1.0,
		AspectRatio:       AspectDefault,
		SubtitleFontSize:  24,
		SubtitleOffset:    36,
		SubtitleColor:     "#ffffff",
		SubtitleBgOpacity: 0.0,
		SubtitleShadow:    5,
		AutoLoadSub:       true,
		DoubleClickFS:     true,
		WheelVolume:       true,
	}
}

const maxHistoryEntries = 30

// UpsertHistory inserts or moves entry to the front of list, capping its length.
func UpsertHistory(list []HistoryEntry, entry HistoryEntry) []HistoryEntry {
	if entry.Source == "" {
		return list
	}
	if entry.UpdatedAt == 0 {
		entry.UpdatedAt = time.Now().Unix()
	}
	out := make([]HistoryEntry, 0, min(len(list)+1, maxHistoryEntries))
	out = append(out, entry)
	for _, existing := range list {
		if existing.Source == entry.Source {
			continue
		}
		if len(out) >= maxHistoryEntries {
			break
		}
		out = append(out, existing)
	}
	return out
}

// FindHistory looks up a previously recorded position for source.
func FindHistory(list []HistoryEntry, source string) (HistoryEntry, bool) {
	idx := slices.IndexFunc(list, func(e HistoryEntry) bool { return e.Source == source })
	if idx < 0 {
		return HistoryEntry{}, false
	}
	return list[idx], true
}

// Store owns the persisted NSGo state for preferences, playback history, and playlist queue.
type Store struct {
	Prefs    *core.Persisted[Preferences]
	History  *core.Persisted[[]HistoryEntry]
	Playlist *core.Persisted[[]PlaylistItem]
}

// NewStore initializes persisted storage under cx.
func NewStore(cx *core.Scope) *Store {
	return &Store{
		Prefs:    core.NewPersisted(cx, "anhe.prefs", DefaultPreferences(), core.PersistOptions{Version: 1}),
		History:  core.NewPersisted(cx, "anhe.history", []HistoryEntry{}, core.PersistOptions{Version: 1}),
		Playlist: core.NewPersisted(cx, "anhe.playlist", []PlaylistItem{}, core.PersistOptions{Version: 1}),
	}
}
