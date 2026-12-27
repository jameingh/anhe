package engine

import (
	"bytes"
	"fmt"
	"image/png"
	// "os" is used for LANG check inside Controller.tr
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"

	"anhe/internal/media"
	"anhe/internal/state"
)

// PlaybackRates lists IINA-compatible playback speeds supported by nsgo-media.
var PlaybackRates = []float64{0.25, 0.5, 0.75, 1.0, 1.25, 1.5, 2.0, 3.0, 4.0}

// Controller is the NSGo equivalent of IINA's PlayerCore:
// it wraps nsgo-media's Player with reactive playlist, A-B loop, OSD messages,
// persisted history/resume, sibling subtitle auto-discovery, KeepAwake, and NowPlaying.
type Controller struct {
	cx     *core.Scope
	Player *player.Player
	Store  *state.Store

	// Reactive UI state signals
	Source       *core.Signal[string]
	Title        *core.Signal[string]
	Fit          *core.Signal[player.Fit]
	Playlist     *core.Signal[[]state.PlaylistItem]
	CurrentIndex *core.Signal[int]
	RepeatMode   *core.Signal[state.RepeatMode]
	Shuffle      *core.Signal[bool]
	MusicMode    *core.Signal[bool]
	AlwaysOnTop  *core.Signal[bool]
	Sidebar      *core.Signal[state.SidebarMode]
	SettingsTab  *core.Signal[state.SettingsTab]
	PlaylistTab  *core.Signal[state.PlaylistTab]
	OSCVisible   *core.Signal[bool]
	URLInput     *core.Signal[string]

	// IINA parity modals & filters
	PreferencesOpen *core.Signal[bool]
	PreferencesTab  *core.Signal[string]
	InspectorOpen   *core.Signal[bool]
	InspectorTab    *core.Signal[string]
	PlaylistQuery   *core.Signal[string]

	// Video geometry & color adjustments (L1 real-time view transforms & filters)
	AspectRatio *core.Signal[state.AspectRatioMode]
	Rotation    *core.Signal[int]     // 0, 90, 180, 270 degrees
	FlipH       *core.Signal[bool]    // mirror horizontal
	FlipV       *core.Signal[bool]    // mirror vertical
	Brightness  *core.Signal[float32] // 0.5 - 1.5 (1.0 default)
	Contrast    *core.Signal[float32] // 0.5 - 1.5 (1.0 default)
	Saturation  *core.Signal[float32] // 0.0 - 2.0 (1.0 default)
	Hue         *core.Signal[float32] // -180 - 180 (0.0 default)

	// Subtitle delay (L1 adjustment control + live external SRT/VTT shift)
	SubtitleDelay  *core.Signal[time.Duration]
	LastExtSub     string
	lastShiftedSub string

	// FFmpeg runtime status
	FFmpegMissing     *core.Signal[bool]
	FFmpegDownloading *core.Signal[bool]
	FFmpegStatus      *core.Signal[string]

	// Update checker status
	UpdateChecking *core.Signal[bool]
	UpdateStatus   *core.Signal[string]

	// A-B Loop points (-1 means unset)
	LoopA *core.Signal[time.Duration]
	LoopB *core.Signal[time.Duration]

	// OSD transient feedback
	OSDText    *core.Signal[string]
	OSDVisible *core.Signal[bool]

	// Internal timers & bookkeeping
	osdSeq         int
	oscSeq         int
	pendingResume  time.Duration
	pendingSubAuto string
	releaseAwake   func()
	lastSavedSec   int
}

// cleanupOrphanedShiftFiles removes stale temporary shifted subtitle files left by prior sessions.
func cleanupOrphanedShiftFiles() {
	matches, err := filepath.Glob(filepath.Join(os.TempDir(), "anhe_sub_shifted_*"))
	if err != nil {
		return
	}
	for _, m := range matches {
		_ = os.Remove(m)
	}
}

// New creates a Controller owned by cx.
func New(cx *core.Scope) *Controller {
	cleanupOrphanedShiftFiles()
	store := state.NewStore(cx)
	prefs := store.Prefs.GetUntracked()

	var opts []player.Option
	if !prefs.HardwareDecode {
		opts = append(opts, player.Software())
	}
	p := player.New(cx, opts...)
	if prefs.Volume >= 0 && prefs.Volume <= 1 {
		p.SetVolume(prefs.Volume)
	}

	initialQueue := []state.PlaylistItem{}
	if prefs.RememberPlaylist {
		if saved := store.Playlist.GetUntracked(); len(saved) > 0 {
			initialQueue = slices.Clone(saved)
		}
	}

	c := &Controller{
		cx:           cx,
		Player:       p,
		Store:        store,
		Source:       core.NewSignal(cx, ""),
		Title:        core.NewSignal(cx, "Anhe Player"),
		Fit:          core.NewSignal(cx, player.Contain),
		Playlist:     core.NewSignalFunc(cx, initialQueue, slices.Equal[[]state.PlaylistItem]),
		CurrentIndex: core.NewSignal(cx, -1),
		RepeatMode:   core.NewSignal(cx, state.RepeatOff),
		Shuffle:      core.NewSignal(cx, false),
		MusicMode:    core.NewSignal(cx, false),
		AlwaysOnTop:  core.NewSignal(cx, false),
		Sidebar:      core.NewSignal(cx, state.SidebarNone),
		SettingsTab:  core.NewSignal(cx, state.TabVideo),
		PlaylistTab:  core.NewSignal(cx, state.TabPlaylist),
		OSCVisible:      core.NewSignal(cx, true),
		URLInput:        core.NewSignal(cx, ""),
		PreferencesOpen: core.NewSignal(cx, false),
		PreferencesTab:  core.NewSignal(cx, "general"),
		InspectorOpen:   core.NewSignal(cx, false),
		InspectorTab:    core.NewSignal(cx, "general"),
		PlaylistQuery:   core.NewSignal(cx, ""),
		AspectRatio:     core.NewSignal(cx, prefs.AspectRatio),
		Rotation:        core.NewSignal(cx, 0),
		FlipH:           core.NewSignal(cx, false),
		FlipV:           core.NewSignal(cx, false),
		Brightness:      core.NewSignal(cx, float32(1.0)),
		Contrast:        core.NewSignal(cx, float32(1.0)),
		Saturation:      core.NewSignal(cx, float32(1.0)),
		Hue:             core.NewSignal(cx, float32(0.0)),
		SubtitleDelay:     core.NewSignal(cx, time.Duration(0)),
		FFmpegMissing:     core.NewSignal(cx, len(MissingFFmpegLibs()) > 0),
		FFmpegDownloading: core.NewSignal(cx, false),
		FFmpegStatus:      core.NewSignal(cx, ""),
		UpdateChecking:    core.NewSignal(cx, false),
		UpdateStatus:      core.NewSignal(cx, ""),
		LoopA:             core.NewSignal(cx, time.Duration(-1)),
		LoopB:        core.NewSignal(cx, time.Duration(-1)),
		OSDText:      core.NewSignal(cx, ""),
		OSDVisible:   core.NewSignal(cx, false),
	}

	c.setupEffects()
	c.setupMediaCommands()
	return c
}

// IsPlaying reports whether the player is actively playing or buffering to play.
func (c *Controller) IsPlaying() bool {
	s := c.Player.State()
	return s == player.Playing || s == player.Buffering
}

// HasMedia reports whether a media source has been loaded.
func (c *Controller) HasMedia() bool {
	return c.Source.Get() != ""
}

// tr localizes transient OSD messages based on the persisted language preference.
func (c *Controller) tr(en, zh string) string {
	lang := strings.ToLower(strings.TrimSpace(c.Store.Prefs.GetUntracked().Language))
	if lang == "zh" {
		return zh
	}
	if lang == "en" {
		return en
	}
	for _, k := range []string{"LC_ALL", "LANG"} {
		if v := strings.ToLower(os.Getenv(k)); strings.HasPrefix(v, "zh") {
			return zh
		}
	}
	return en
}

// ShowOSD displays a brief IINA-style on-screen notification.
func (c *Controller) ShowOSD(text string) {
	c.osdSeq++
	seq := c.osdSeq
	c.OSDText.Set(text)
	c.OSDVisible.Set(true)
	dur := c.Store.Prefs.GetUntracked().OSDDuration
	if dur < 0.4 {
		dur = 1.2
	}
	time.AfterFunc(time.Duration(dur*float64(time.Second)), func() {
		c.cx.Post(func() {
			if c.osdSeq == seq {
				c.OSDVisible.Set(false)
			}
		})
	})
}

// BumpOSC shows the On-Screen Controller and schedules auto-hide while playing.
func (c *Controller) BumpOSC() {
	c.oscSeq++
	seq := c.oscSeq
	c.OSCVisible.Set(true)
	prefs := c.Store.Prefs.GetUntracked()
	if !prefs.AutoHideOSC {
		return
	}
	delay := prefs.OSCHideDelay
	if delay < 1 {
		delay = 3
	}
	time.AfterFunc(time.Duration(delay)*time.Second, func() {
		c.cx.Post(func() {
			if c.oscSeq == seq && c.IsPlaying() && c.Sidebar.GetUntracked() == state.SidebarNone && !c.MusicMode.GetUntracked() {
				c.OSCVisible.Set(false)
			}
		})
	})
}

// Open opens a media file, streaming URL, or external subtitle file.
func (c *Controller) Open(source string) {
	source = media.NormalizeDroppedURI(source)
	if source == "" {
		return
	}
	if media.IsSubtitle(source) {
		c.LoadSubtitle(source)
		return
	}

	c.saveCurrentProgress()

	// Ensure source is in the playlist
	items := slices.Clone(c.Playlist.GetUntracked())
	idx := slices.IndexFunc(items, func(it state.PlaylistItem) bool { return it.Source == source })
	if idx < 0 {
		items = append(items, state.PlaylistItem{
			Source: source,
			Title:  media.DisplayTitle(source),
		})
		idx = len(items) - 1
		c.Playlist.Set(items)
	}
	c.openAtIndex(idx)
}

// OpenFiles adds multiple files to the playlist (loading subtitles directly if dropped alongside)
// and begins playing the first media file.
func (c *Controller) OpenFiles(paths []string) {
	var firstMedia string
	items := slices.Clone(c.Playlist.GetUntracked())
	for _, raw := range paths {
		p := media.NormalizeDroppedURI(raw)
		if p == "" {
			continue
		}
		if media.IsSubtitle(p) {
			c.LoadSubtitle(p)
			continue
		}
		if firstMedia == "" {
			firstMedia = p
		}
		if !slices.ContainsFunc(items, func(it state.PlaylistItem) bool { return it.Source == p }) {
			items = append(items, state.PlaylistItem{
				Source: p,
				Title:  media.DisplayTitle(p),
			})
		}
	}
	if len(items) != len(c.Playlist.GetUntracked()) {
		c.Playlist.Set(items)
	}
	if firstMedia != "" {
		c.Open(firstMedia)
	}
}

func (c *Controller) openAtIndex(idx int) {
	items := c.Playlist.GetUntracked()
	if idx < 0 || idx >= len(items) {
		return
	}
	item := items[idx]
	c.CurrentIndex.Set(idx)
	c.Source.Set(item.Source)
	c.Title.Set(item.Title)
	c.LoopA.Set(-1)
	c.LoopB.Set(-1)
	c.lastSavedSec = -1

	prefs := c.Store.Prefs.GetUntracked()
	c.pendingResume = 0
	if prefs.ResumePlayback {
		if h, ok := state.FindHistory(c.Store.History.GetUntracked(), item.Source); ok {
			if h.Position > 3 && (h.Duration <= 0 || h.Position < h.Duration-5) {
				c.pendingResume = time.Duration(h.Position * float64(time.Second))
			}
		}
	}
	if prefs.AutoLoadSub && !media.IsURL(item.Source) {
		c.pendingSubAuto = item.Source
	} else {
		c.pendingSubAuto = ""
	}

	c.Player.Open(item.Source)
	c.Player.Play()
	c.BumpOSC()
	c.ShowOSD(item.Title)
}

// RevealSource opens the system file manager with the local media file selected.
func (c *Controller) RevealSource(source string) {
	p := media.NormalizeDroppedURI(source)
	if p == "" || media.IsURL(p) {
		c.ShowOSD("Cannot reveal remote stream URL")
		return
	}
	desktop.RevealFile(c.cx, p, func(err error) {
		if err != nil {
			c.ShowOSD("Reveal failed: " + err.Error())
		}
	})
}

// RemoveHistoryItem deletes a single entry from persisted recent playback history.
func (c *Controller) RemoveHistoryItem(source string) {
	cur := c.Store.History.GetUntracked()
	next := make([]state.HistoryEntry, 0, len(cur))
	for _, e := range cur {
		if e.Source != source {
			next = append(next, e)
		}
	}
	_ = c.Store.History.Set(next)
}

// LoadSubtitle attaches an external subtitle file and selects it.
func (c *Controller) LoadSubtitle(path string) {
	path = media.NormalizeDroppedURI(path)
	if !c.HasMedia() {
		c.ShowOSD("Open a video before loading subtitles")
		return
	}
	c.LastExtSub = path
	loadPath := path
	if delay := c.SubtitleDelay.GetUntracked(); delay != 0 {
		ext := strings.ToLower(filepath.Ext(path))
		if ext == ".srt" || ext == ".vtt" {
			if shifted, err := media.ShiftSubtitleFile(path, delay); err == nil {
				loadPath = shifted
			}
		}
	} else if decoded, err := media.ReadSubtitleUTF8File(path); err == nil {
		loadPath = decoded
	}
	beforeCount := 0
	if info := c.Player.Info(); info != nil {
		beforeCount = len(info.Tracks)
	}
	if err := c.Player.AddSubtitles(loadPath); err != nil {
		c.ShowOSD("Subtitle error: " + err.Error())
		return
	}
	if info := c.Player.Info(); info != nil && len(info.Tracks) > beforeCount {
		_ = c.Player.SelectSubtitle(info.Tracks[beforeCount].ID)
	}
	c.ShowOSD("Subtitle: " + filepath.Base(path))
}

// TogglePlay pauses if playing/buffering, otherwise starts playback.
func (c *Controller) TogglePlay() {
	if !c.HasMedia() {
		return
	}
	if c.IsPlaying() {
		c.Player.Pause()
		c.OSCVisible.Set(true)
		c.ShowOSD(c.tr("Paused", "已暂停"))
	} else {
		c.Player.Play()
		c.BumpOSC()
		c.ShowOSD(c.tr("Playing", "播放中"))
	}
}

// SeekRelative jumps forward or backward by delta.
func (c *Controller) SeekRelative(delta time.Duration) {
	if !c.HasMedia() {
		return
	}
	target := c.Player.Position() + delta
	if target < 0 {
		target = 0
	}
	if dur := c.Player.Duration(); dur > 0 && target > dur {
		target = dur
	}
	mode := player.Fast
	if c.Store.Prefs.GetUntracked().ExactSeek {
		mode = player.Exact
	}
	c.Player.Seek(target, mode)
	c.BumpOSC()
	sign := "+"
	if delta < 0 {
		sign = ""
	}
	c.ShowOSD(fmt.Sprintf("Seek %s%ds (%s)", sign, int(delta.Seconds()), media.FormatClock(target)))
}

// SeekTo jumps to an exact absolute timestamp.
func (c *Controller) SeekTo(t time.Duration) {
	if !c.HasMedia() {
		return
	}
	if t < 0 {
		t = 0
	}
	mode := player.Fast
	if c.Store.Prefs.GetUntracked().ExactSeek {
		mode = player.Exact
	}
	c.Player.Seek(t, mode)
	c.BumpOSC()
}

// StepForward advances by one frame while paused.
func (c *Controller) StepForward() {
	if !c.HasMedia() {
		return
	}
	c.Player.Pause()
	c.Player.StepForward()
	c.ShowOSD("Next Frame")
}

// StepBackward steps back by one frame while paused.
func (c *Controller) StepBackward() {
	if !c.HasMedia() {
		return
	}
	c.Player.Pause()
	c.Player.StepBackward()
	c.ShowOSD("Previous Frame")
}

// AdjustVolume changes volume by delta in [-1, 1] and persists it.
func (c *Controller) AdjustVolume(delta float64) {
	v := math.Max(0, math.Min(1, c.Player.Volume()+delta))
	c.SetVolume(v)
}

// SetVolume sets volume in [0, 1], unmutes if positive, and persists it.
func (c *Controller) SetVolume(v float64) {
	v = math.Max(0, math.Min(1, v))
	if v > 0 && c.Player.Muted() {
		c.Player.SetMuted(false)
	}
	c.Player.SetVolume(v)
	_ = c.Store.Prefs.Update(func(p state.Preferences) state.Preferences {
		p.Volume = v
		return p
	})
	c.ShowOSD(fmt.Sprintf("Volume: %d%%", int(math.Round(v*100))))
}

// ToggleMute toggles audio mute state.
func (c *Controller) ToggleMute() {
	next := !c.Player.Muted()
	c.Player.SetMuted(next)
	if next {
		c.ShowOSD("Muted")
	} else {
		c.ShowOSD(fmt.Sprintf("Volume: %d%%", int(math.Round(c.Player.Volume()*100))))
	}
}

// SetRate sets playback rate within [0.25, 4.0].
func (c *Controller) SetRate(r float64) {
	r = math.Max(0.25, math.Min(4.0, r))
	c.Player.SetRate(r)
	c.ShowOSD(fmt.Sprintf("Speed: %g×", r))
}

// StepRate moves to the next slower or faster preset speed.
func (c *Controller) StepRate(dir int) {
	cur := c.Player.Rate()
	best := 3 // 1.0x
	bestDist := math.Abs(PlaybackRates[best] - cur)
	for i, r := range PlaybackRates {
		if d := math.Abs(r - cur); d < bestDist {
			best = i
			bestDist = d
		}
	}
	next := max(0, min(len(PlaybackRates)-1, best+dir))
	c.SetRate(PlaybackRates[next])
}

// CycleABLoop mirrors IINA's 3-state A-B loop toggle: Set A -> Set B -> Clear.
func (c *Controller) CycleABLoop() {
	if !c.HasMedia() {
		return
	}
	a, b := c.LoopA.GetUntracked(), c.LoopB.GetUntracked()
	pos := c.Player.Position()
	switch {
	case a < 0:
		c.LoopA.Set(pos)
		c.ShowOSD("A-B Loop: A = " + media.FormatClock(pos))
	case b < 0:
		if pos <= a {
			c.LoopA.Set(-1)
			c.ShowOSD("A-B Loop: Cleared")
			return
		}
		c.LoopB.Set(pos)
		c.ShowOSD(fmt.Sprintf("A-B Loop: %s → %s", media.FormatClock(a), media.FormatClock(pos)))
	default:
		c.LoopA.Set(-1)
		c.LoopB.Set(-1)
		c.ShowOSD("A-B Loop: Off")
	}
}

// CycleRepeatMode cycles Off -> Repeat All -> Repeat One.
func (c *Controller) CycleRepeatMode() {
	switch c.RepeatMode.GetUntracked() {
	case state.RepeatOff:
		c.RepeatMode.Set(state.RepeatAll)
		c.Player.SetLoop(false)
		c.ShowOSD("Repeat: All")
	case state.RepeatAll:
		c.RepeatMode.Set(state.RepeatOne)
		c.Player.SetLoop(true)
		c.ShowOSD("Repeat: One")
	default:
		c.RepeatMode.Set(state.RepeatOff)
		c.Player.SetLoop(false)
		c.ShowOSD("Repeat: Off")
	}
}

// ToggleShuffle toggles playlist shuffle.
func (c *Controller) ToggleShuffle() {
	next := !c.Shuffle.GetUntracked()
	c.Shuffle.Set(next)
	if next {
		c.ShowOSD("Shuffle: On")
	} else {
		c.ShowOSD("Shuffle: Off")
	}
}

// PlayIndex plays item at index idx in the playlist.
func (c *Controller) PlayIndex(idx int) {
	c.saveCurrentProgress()
	c.openAtIndex(idx)
}

// PlayNext advances to the next item in the playlist.
func (c *Controller) PlayNext() {
	items := c.Playlist.GetUntracked()
	if len(items) == 0 {
		return
	}
	cur := c.CurrentIndex.GetUntracked()
	var next int
	if c.Shuffle.GetUntracked() && len(items) > 1 {
		next = rand.IntN(len(items) - 1)
		if next >= cur {
			next++
		}
	} else {
		next = cur + 1
		if next >= len(items) {
			if c.RepeatMode.GetUntracked() == state.RepeatAll {
				next = 0
			} else {
				return
			}
		}
	}
	c.PlayIndex(next)
}

// PlayPrevious moves to the previous item (or restarts current if > 3s in).
func (c *Controller) PlayPrevious() {
	items := c.Playlist.GetUntracked()
	if len(items) == 0 {
		return
	}
	if c.Player.Position() > 3*time.Second {
		c.SeekTo(0)
		c.ShowOSD("Restarted")
		return
	}
	cur := c.CurrentIndex.GetUntracked()
	prev := cur - 1
	if prev < 0 {
		if c.RepeatMode.GetUntracked() == state.RepeatAll {
			prev = len(items) - 1
		} else {
			prev = 0
		}
	}
	c.PlayIndex(prev)
}

// RemovePlaylistItem removes the item at idx from the playlist.
func (c *Controller) RemovePlaylistItem(idx int) {
	items := slices.Clone(c.Playlist.GetUntracked())
	if idx < 0 || idx >= len(items) {
		return
	}
	items = slices.Delete(items, idx, idx+1)
	cur := c.CurrentIndex.GetUntracked()
	c.Playlist.Set(items)
	if idx < cur {
		c.CurrentIndex.Set(cur - 1)
	} else if idx == cur {
		if len(items) == 0 {
			c.CurrentIndex.Set(-1)
			c.Player.Stop()
			c.Source.Set("")
			c.Title.Set("Anhe Player")
		} else {
			c.openAtIndex(min(idx, len(items)-1))
		}
	}
}

// ClearPlaylist clears all items except the currently playing one (or all if idle).
func (c *Controller) ClearPlaylist() {
	cur := c.CurrentIndex.GetUntracked()
	items := c.Playlist.GetUntracked()
	if cur >= 0 && cur < len(items) {
		c.Playlist.Set([]state.PlaylistItem{items[cur]})
		c.CurrentIndex.Set(0)
	} else {
		c.Playlist.Set([]state.PlaylistItem{})
		c.CurrentIndex.Set(-1)
	}
	c.ShowOSD("Playlist Cleared")
}

// ToggleSidebar opens or closes the requested sidebar drawer.
func (c *Controller) ToggleSidebar(mode state.SidebarMode) {
	if c.Sidebar.GetUntracked() == mode {
		c.Sidebar.Set(state.SidebarNone)
	} else {
		c.Sidebar.Set(mode)
		c.OSCVisible.Set(true)
	}
}

// OpenSettingsTab opens the Quick Settings sidebar on a specific tab.
func (c *Controller) OpenSettingsTab(tab state.SettingsTab) {
	if c.Sidebar.GetUntracked() == state.SidebarSettings && c.SettingsTab.GetUntracked() == tab {
		c.Sidebar.Set(state.SidebarNone)
		return
	}
	c.SettingsTab.Set(tab)
	c.Sidebar.Set(state.SidebarSettings)
	c.OSCVisible.Set(true)
}

// ToggleMusicMode switches between full Video Mode and IINA's compact Music Mode.
func (c *Controller) ToggleMusicMode() {
	next := !c.MusicMode.GetUntracked()
	c.MusicMode.Set(next)
	if next {
		c.Sidebar.Set(state.SidebarNone)
		c.ShowOSD("Music Mode")
	} else {
		c.ShowOSD("Video Mode")
	}
}

// ToggleFullScreen toggles native fullscreen on desktop platforms.
func (c *Controller) ToggleFullScreen() {
	if desktop.CanFullScreen(c.cx) {
		desktop.ToggleFullScreen(c.cx)
	}
}

// ToggleAlwaysOnTop floats the window above others on desktop platforms.
func (c *Controller) ToggleAlwaysOnTop() {
	if !desktop.CanSetWindowLevel(c.cx) {
		return
	}
	next := !c.AlwaysOnTop.GetUntracked()
	c.AlwaysOnTop.Set(next)
	if next {
		desktop.SetWindowLevel(c.cx, desktop.WindowLevelFloating)
		c.ShowOSD("Float on Top: On")
	} else {
		desktop.SetWindowLevel(c.cx, desktop.WindowLevelNormal)
		c.ShowOSD("Float on Top: Off")
	}
}

// SaveSnapshot captures the current video frame as a PNG file.
func (c *Controller) SaveSnapshot() {
	if !c.HasMedia() {
		return
	}
	img, err := c.Player.Snapshot(0, 0)
	if err != nil {
		c.ShowOSD("Snapshot failed")
		return
	}
	name := strings.ReplaceAll(c.Title.GetUntracked(), " ", "_") + "_" + time.Now().Format("20060102_150405") + ".png"
	go func() {
		var buf bytes.Buffer
		if png.Encode(&buf, img) != nil {
			return
		}
		c.cx.Post(func() {
			c.cx.SaveFile(core.SaveOptions{Name: name, Data: buf.Bytes()}, func(saved bool, _ string, err error) {
				if saved && err == nil {
					c.ShowOSD("Snapshot saved")
				}
			})
		})
	}()
}

// CloseMedia stops playback, saves history, and returns to the welcome screen.
func (c *Controller) CloseMedia() {
	c.saveCurrentProgress()
	c.Player.Stop()
	c.Player.Close()
	c.Source.Set("")
	c.Title.Set("Anhe Player")
	c.CurrentIndex.Set(-1)
	c.LoopA.Set(-1)
	c.LoopB.Set(-1)
	if c.lastShiftedSub != "" {
		_ = os.Remove(c.lastShiftedSub)
		c.lastShiftedSub = ""
	}
	c.MusicMode.Set(false)
	c.InspectorOpen.Set(false)
}

// TogglePreferences opens or closes the IINA-style Preferences dialog.
func (c *Controller) TogglePreferences() {
	c.PreferencesOpen.Set(!c.PreferencesOpen.GetUntracked())
}

// OpenPreferencesTab opens Preferences focused on tab.
func (c *Controller) OpenPreferencesTab(tab string) {
	c.PreferencesTab.Set(tab)
	c.PreferencesOpen.Set(true)
}

// ToggleInspector opens or closes the detailed Media Inspector dialog.
func (c *Controller) ToggleInspector() {
	c.InspectorOpen.Set(!c.InspectorOpen.GetUntracked())
}

// NextChapter jumps to the next chapter marker if available.
func (c *Controller) NextChapter() {
	info := c.Player.Info()
	if info == nil || len(info.Chapters) == 0 {
		c.ShowOSD("No chapters")
		return
	}
	cur := c.CurrentChapterIndex()
	if cur+1 < len(info.Chapters) {
		ch := info.Chapters[cur+1]
		c.SeekTo(ch.Start)
		name := ch.Title
		if name == "" {
			name = fmt.Sprintf("Chapter %d", cur+2)
		}
		c.ShowOSD(name)
	}
}

// PrevChapter jumps to the previous chapter marker if available.
func (c *Controller) PrevChapter() {
	info := c.Player.Info()
	if info == nil || len(info.Chapters) == 0 {
		c.ShowOSD("No chapters")
		return
	}
	cur := c.CurrentChapterIndex()
	if cur > 0 {
		ch := info.Chapters[cur-1]
		c.SeekTo(ch.Start)
		name := ch.Title
		if name == "" {
			name = fmt.Sprintf("Chapter %d", cur)
		}
		c.ShowOSD(name)
	} else {
		c.SeekTo(0)
	}
}

// RotateVideoCW rotates the video surface 90 degrees clockwise.
func (c *Controller) RotateVideoCW() {
	next := (c.Rotation.GetUntracked() + 90) % 360
	c.Rotation.Set(next)
	c.ShowOSD(fmt.Sprintf(c.tr("Rotate: %d°", "旋转：%d°"), next))
}

// ToggleFlipH mirrors the video horizontally.
func (c *Controller) ToggleFlipH() {
	on := !c.FlipH.GetUntracked()
	c.FlipH.Set(on)
	if on {
		c.ShowOSD("Mirror Horizontal: On")
	} else {
		c.ShowOSD("Mirror Horizontal: Off")
	}
}

// ToggleFlipV flips the video vertically.
func (c *Controller) ToggleFlipV() {
	on := !c.FlipV.GetUntracked()
	c.FlipV.Set(on)
	if on {
		c.ShowOSD("Flip Vertical: On")
	} else {
		c.ShowOSD("Flip Vertical: Off")
	}
}

// ResetVideoAdjustments resets aspect ratio, rotation, mirror, and color sliders.
func (c *Controller) ResetVideoAdjustments() {
	c.AspectRatio.Set(state.AspectDefault)
	c.Rotation.Set(0)
	c.FlipH.Set(false)
	c.FlipV.Set(false)
	c.Brightness.Set(1.0)
	c.Contrast.Set(1.0)
	c.Saturation.Set(1.0)
	c.Hue.Set(0.0)
	c.ShowOSD(c.tr("Video Adjustments Reset", "已重置画面调节"))
}

// AdjustSubtitleDelay nudges subtitle timing offset and reloads the shifted external SRT/VTT if active.
func (c *Controller) AdjustSubtitleDelay(delta time.Duration) {
	next := c.SubtitleDelay.GetUntracked() + delta
	c.SubtitleDelay.Set(next)
	c.applyShiftedExternalSubtitle(next)
	c.ShowOSD(fmt.Sprintf(c.tr("Subtitle Delay: %+.1fs", "字幕延迟：%+.1fs"), next.Seconds()))
}

// ResetSubtitleDelay clears subtitle timing offset.
func (c *Controller) ResetSubtitleDelay() {
	c.SubtitleDelay.Set(0)
	c.applyShiftedExternalSubtitle(0)
	c.ShowOSD(c.tr("Subtitle Delay: 0.0s", "字幕延迟：0.0s"))
}

func (c *Controller) applyShiftedExternalSubtitle(delay time.Duration) {
	if c.LastExtSub == "" || !c.HasMedia() {
		return
	}
	ext := strings.ToLower(filepath.Ext(c.LastExtSub))
	if ext != ".srt" && ext != ".vtt" {
		return
	}
	target := c.LastExtSub
	if delay != 0 {
		shifted, err := media.ShiftSubtitleFile(c.LastExtSub, delay)
		if err != nil {
			return
		}
		if c.lastShiftedSub != "" && c.lastShiftedSub != shifted {
			_ = os.Remove(c.lastShiftedSub)
		}
		c.lastShiftedSub = shifted
		target = shifted
	} else if c.lastShiftedSub != "" {
		_ = os.Remove(c.lastShiftedSub)
		c.lastShiftedSub = ""
	}
	before := 0
	if info := c.Player.Info(); info != nil {
		before = len(info.Tracks)
	}
	if c.Player.AddSubtitles(target) == nil {
		if info := c.Player.Info(); info != nil && len(info.Tracks) > before {
			_ = c.Player.SelectSubtitle(info.Tracks[before].ID)
		}
	}
}

// CheckForUpdatesAsync queries GitHub Releases for a newer version without blocking the UI.
func (c *Controller) CheckForUpdatesAsync() {
	if c.UpdateChecking.GetUntracked() {
		return
	}
	c.UpdateChecking.Set(true)
	c.UpdateStatus.Set(c.tr("Checking…", "正在检查更新…"))
	go func() {
		has, latest, _, err := CheckForUpdate("", AppVersion)
		c.cx.Post(func() {
			c.UpdateChecking.Set(false)
			if err != nil {
				Log().Warn("update check failed", "err", err)
				c.UpdateStatus.Set(c.tr("Check failed", "检查失败"))
				return
			}
			if has {
				msg := fmt.Sprintf(c.tr("New version available: %s", "发现新版本：%s"), latest)
				c.UpdateStatus.Set(msg)
				c.ShowOSD(msg)
			} else {
				c.UpdateStatus.Set(fmt.Sprintf(c.tr("Up to date (v%s)", "已是最新版本 (v%s)"), AppVersion))
			}
		})
	}()
}

// StartFFmpegDownload fetches missing Windows FFmpeg DLLs asynchronously with status updates.
func (c *Controller) StartFFmpegDownload() {
	if c.FFmpegDownloading.GetUntracked() {
		return
	}
	c.FFmpegDownloading.Set(true)
	c.FFmpegStatus.Set("Preparing download…")
	go func() {
		err := DownloadFFmpegLibs(FFmpegDir(), func(done, total int, name string) {
			c.cx.Post(func() {
				c.FFmpegStatus.Set(fmt.Sprintf("(%d/%d) %s", done, total, name))
			})
		})
		c.cx.Post(func() {
			c.FFmpegDownloading.Set(false)
			if err != nil {
				c.FFmpegStatus.Set("Error: " + err.Error())
				c.ShowOSD("FFmpeg download failed")
				return
			}
			c.FFmpegMissing.Set(false)
			c.FFmpegStatus.Set("Ready")
			c.ShowOSD("FFmpeg ready — restart if needed")
		})
	}()
}

// MovePlaylistItemToTop moves the playlist item at idx to position 0.
func (c *Controller) MovePlaylistItemToTop(idx int) {
	items := slices.Clone(c.Playlist.GetUntracked())
	if idx <= 0 || idx >= len(items) {
		return
	}
	it := items[idx]
	copy(items[1:idx+1], items[0:idx])
	items[0] = it
	cur := c.CurrentIndex.GetUntracked()
	if cur == idx {
		c.CurrentIndex.Set(0)
	} else if cur >= 0 && cur < idx {
		c.CurrentIndex.Set(cur + 1)
	}
	c.Playlist.Set(items)
}

// LoadSiblingPlaylist scans the current media file's directory and appends adjacent episodes.
func (c *Controller) LoadSiblingPlaylist() {
	src := c.Source.GetUntracked()
	if src == "" || media.IsURL(src) {
		c.ShowOSD("No local folder to scan")
		return
	}
	siblings := media.FindSiblingMedia(src)
	if len(siblings) == 0 {
		c.ShowOSD("No sibling media found")
		return
	}
	items := slices.Clone(c.Playlist.GetUntracked())
	added := 0
	for _, s := range siblings {
		if !slices.ContainsFunc(items, func(it state.PlaylistItem) bool { return it.Source == s }) {
			items = append(items, state.PlaylistItem{
				Source: s,
				Title:  media.DisplayTitle(s),
			})
			added++
		}
	}
	c.Playlist.Set(items)
	if idx := slices.IndexFunc(items, func(it state.PlaylistItem) bool { return it.Source == src }); idx >= 0 {
		c.CurrentIndex.Set(idx)
	}
	c.ShowOSD(fmt.Sprintf("Loaded %d sibling files", added))
}

// ClearHistory removes all persisted playback history entries.
func (c *Controller) ClearHistory() {
	_ = c.Store.History.Set([]state.HistoryEntry{})
	c.ShowOSD(c.tr("History Cleared", "历史记录已清空"))
}

// IsSourceMissing reports whether a local history entry no longer exists on disk.
func IsSourceMissing(source string) bool {
	if source == "" || media.IsURL(source) {
		return false
	}
	_, err := os.Stat(media.NormalizeDroppedURI(source))
	return os.IsNotExist(err)
}

// HasMissingHistory reports whether any persisted history entry points to a missing local file.
func (c *Controller) HasMissingHistory() bool {
	for _, e := range c.Store.History.Get() {
		if IsSourceMissing(e.Source) {
			return true
		}
	}
	return false
}

// PruneMissingHistory removes all history entries whose local files no longer exist.
func (c *Controller) PruneMissingHistory() {
	cur := c.Store.History.GetUntracked()
	next := make([]state.HistoryEntry, 0, len(cur))
	removed := 0
	for _, e := range cur {
		if IsSourceMissing(e.Source) {
			removed++
			continue
		}
		next = append(next, e)
	}
	_ = c.Store.History.Set(next)
	if removed > 0 {
		Log().Info("pruned missing history entries", "count", removed)
		c.ShowOSD(fmt.Sprintf(c.tr("Removed %d missing entries", "已清理 %d 条失效记录"), removed))
	}
}

// ImportPlaylistM3U opens a native file picker for M3U/M3U8 playlists and loads them.
func (c *Controller) ImportPlaylistM3U() {
	c.cx.PickFiles(core.PickFilesOptions{}, func(files []core.File, err error) {
		if err != nil || len(files) == 0 || files[0].Path == "" {
			return
		}
		entries, err := media.LoadM3U(files[0].Path)
		if err != nil || len(entries) == 0 {
			c.ShowOSD(c.tr("Playlist import failed", "导入播放列表失败"))
			return
		}
		c.OpenFiles(entries)
		c.ShowOSD(fmt.Sprintf(c.tr("Imported %d items", "已导入 %d 项"), len(entries)))
	})
}

// ExportPlaylistM3U saves the active playlist queue to an M3U file.
func (c *Controller) ExportPlaylistM3U() {
	items := c.Playlist.GetUntracked()
	if len(items) == 0 {
		c.ShowOSD(c.tr("Playlist is empty", "播放列表为空"))
		return
	}
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, it := range items {
		b.WriteString(it.Source)
		b.WriteByte('\n')
	}
	c.cx.SaveFile(core.SaveOptions{
		Name: "playlist.m3u",
		Data: []byte(b.String()),
	}, func(saved bool, _ string, err error) {
		if err != nil {
			c.ShowOSD(c.tr("Export failed", "导出失败"))
			return
		}
		if saved {
			c.ShowOSD(c.tr("Playlist exported", "播放列表已导出"))
		}
	})
}

// PickAndOpenMedia opens the native file picker for videos/audio.
func (c *Controller) PickAndOpenMedia() {
	c.cx.PickFiles(core.PickFilesOptions{Multiple: true}, func(files []core.File, err error) {
		if err != nil || len(files) == 0 {
			return
		}
		paths := make([]string, 0, len(files))
		for _, f := range files {
			if f.Path != "" {
				paths = append(paths, f.Path)
			}
		}
		c.OpenFiles(paths)
	})
}

// PickAndLoadSubtitle opens the native file picker for external subtitles.
func (c *Controller) PickAndLoadSubtitle() {
	c.cx.PickFiles(core.PickFilesOptions{}, func(files []core.File, err error) {
		if err == nil && len(files) > 0 && files[0].Path != "" {
			c.LoadSubtitle(files[0].Path)
		}
	})
}

// CurrentChapterIndex returns the index of the active chapter, or -1.
func (c *Controller) CurrentChapterIndex() int {
	info := c.Player.Info()
	if info == nil || len(info.Chapters) == 0 {
		return -1
	}
	pos := c.Player.Position()
	cur := -1
	for i, ch := range info.Chapters {
		if ch.Start <= pos {
			cur = i
		}
	}
	return cur
}

// saveCurrentProgress persists playback position to recent history.
func (c *Controller) saveCurrentProgress() {
	src := c.Source.GetUntracked()
	if src == "" {
		return
	}
	pos := c.Player.Position().Seconds()
	dur := c.Player.Duration().Seconds()
	title := c.Title.GetUntracked()
	_ = c.Store.History.Update(func(list []state.HistoryEntry) []state.HistoryEntry {
		return state.UpsertHistory(list, state.HistoryEntry{
			Source:    src,
			Title:     title,
			Position:  pos,
			Duration:  dur,
			UpdatedAt: time.Now().Unix(),
		})
	})
}

func (c *Controller) setupEffects() {
	// 1. Keep display awake while playing, release when paused/idle.
	c.cx.Effect(func() {
		playing := c.IsPlaying()
		if playing {
			if c.releaseAwake == nil {
				c.releaseAwake = c.cx.KeepAwake("Video playback", core.KeepAwakeOptions{Display: true})
			}
		} else if c.releaseAwake != nil {
			c.releaseAwake()
			c.releaseAwake = nil
		}
	})

	// 2. React to media open: apply resume position, auto-load sibling subtitles, sync history.
	c.cx.Effect(func() {
		info := c.Player.Info()
		if info == nil {
			return
		}
		if c.pendingResume > 0 && info.Seekable {
			target := c.pendingResume
			c.pendingResume = 0
			c.Player.Seek(target, player.Fast)
			c.ShowOSD("Resumed at " + media.FormatClock(target))
		}
		if c.pendingSubAuto != "" {
			videoPath := c.pendingSubAuto
			c.pendingSubAuto = ""
			subs := media.FindSiblingSubtitles(videoPath)
			for i, sub := range subs {
				before := len(c.Player.Info().Tracks)
				if c.Player.AddSubtitles(sub) == nil && i == 0 && c.Player.SubtitleTrack() < 0 {
					if updated := c.Player.Info(); updated != nil && len(updated.Tracks) > before {
						_ = c.Player.SelectSubtitle(updated.Tracks[before].ID)
					}
				}
			}
		}
		if c.Store.Prefs.GetUntracked().AutoLoadPlaylist {
			c.LoadSiblingPlaylist()
		}
		c.saveCurrentProgress()
	})

	// 3. A-B Loop enforcement & periodic history checkpointing every 5 seconds.
	c.cx.Effect(func() {
		pos := c.Player.Position()
		a := c.LoopA.Get()
		b := c.LoopB.Get()
		if a >= 0 && b > a && pos >= b {
			c.Player.Seek(a, player.Exact)
		}
		sec := int(pos.Seconds())
		if sec > 0 && sec/5 != c.lastSavedSec/5 {
			c.lastSavedSec = sec
			c.saveCurrentProgress()
		}
	})

	// 4. Auto-advance / stop / close when playback ends based on user preference.
	c.cx.Effect(func() {
		if c.Player.State() == player.Ended && c.RepeatMode.GetUntracked() != state.RepeatOne {
			switch c.Store.Prefs.GetUntracked().EndAction {
			case state.EndStop:
				return
			case state.EndClose:
				c.CloseMedia()
			default:
				c.PlayNext()
			}
		}
	})

	// 5. Publish system Now Playing metadata (macOS Control Center, Windows SMTC, Linux MPRIS, iOS Lock Screen).
	c.cx.Effect(func() {
		if !c.HasMedia() {
			c.cx.ClearNowPlaying()
			return
		}
		rate := float32(0)
		if c.IsPlaying() {
			rate = float32(c.Player.Rate())
		}
		c.cx.SetNowPlaying(core.NowPlaying{
			Title:    c.Title.Get(),
			Duration: c.Player.Duration(),
			Position: c.Player.Position(),
			Rate:     rate,
			Commands: []core.MediaCommandKind{
				core.MediaPlay,
				core.MediaPause,
				core.MediaTogglePlayPause,
				core.MediaNext,
				core.MediaPrevious,
				core.MediaSeek,
			},
		})
	})

	// 6. Sync native window title with playing media.
	c.cx.Effect(func() {
		title := c.Title.Get()
		if title == "" {
			title = "Anhe Player"
		}
		desktop.SetTitle(c.cx, title)
	})

	// 7. Persist playlist queue when RememberPlaylist is enabled.
	c.cx.Effect(func() {
		items := c.Playlist.Get()
		if c.Store.Prefs.Get().RememberPlaylist {
			_ = c.Store.Playlist.Set(slices.Clone(items))
		}
	})

	// 8. Log playback failures for diagnostics.
	c.cx.Effect(func() {
		if c.Player.State() == player.Failed {
			Log().Error("playback failed", "source", c.Source.GetUntracked(), "err", c.Player.Err())
		}
	})
}

func (c *Controller) setupMediaCommands() {
	c.cx.OnMediaCommand(func(cmd core.MediaCommand) {
		switch cmd.Kind {
		case core.MediaPlay:
			c.Player.Play()
		case core.MediaPause:
			c.Player.Pause()
		case core.MediaTogglePlayPause:
			c.TogglePlay()
		case core.MediaNext:
			c.PlayNext()
		case core.MediaPrevious:
			c.PlayPrevious()
		case core.MediaSeek:
			c.SeekTo(cmd.Position)
		}
	})
}
