package media

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

var videoExts = map[string]bool{
	".mp4": true, ".mkv": true, ".mov": true, ".webm": true,
	".avi": true, ".flv": true, ".wmv": true, ".m4v": true,
	".ts": true, ".m2ts": true, ".mpg": true, ".mpeg": true,
	".3gp": true, ".ogv": true, ".m3u8": true, ".mpd": true,
}

var audioExts = map[string]bool{
	".mp3": true, ".flac": true, ".wav": true, ".aac": true,
	".m4a": true, ".ogg": true, ".opus": true, ".wma": true,
	".alac": true, ".aiff": true,
}

var subtitleExts = map[string]bool{
	".srt": true, ".vtt": true, ".ass": true, ".ssa": true, ".idx": true,
}

// IsSubtitle reports whether path has a supported subtitle extension.
func IsSubtitle(path string) bool {
	return subtitleExts[strings.ToLower(filepath.Ext(path))]
}

// IsAudio reports whether path has a recognized audio-only extension.
func IsAudio(path string) bool {
	return audioExts[strings.ToLower(filepath.Ext(path))]
}

// IsMedia reports whether path is a recognized video or audio file.
func IsMedia(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return videoExts[ext] || audioExts[ext]
}

// IsURL reports whether source looks like an HTTP(S) or streaming URL.
func IsURL(source string) bool {
	lower := strings.ToLower(strings.TrimSpace(source))
	return strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://")
}

// NormalizeDroppedURI converts a file:// URI from drag-and-drop into a local path.
func NormalizeDroppedURI(raw string) string {
	s := strings.TrimSpace(raw)
	if !strings.HasPrefix(strings.ToLower(s), "file://") {
		return s
	}
	u, err := url.Parse(s)
	if err != nil {
		return strings.TrimPrefix(s, "file://")
	}
	p := u.Path
	// On Windows file:///C:/foo parses with a leading slash.
	if len(p) >= 3 && p[0] == '/' && p[2] == ':' {
		p = p[1:]
	}
	return filepath.FromSlash(p)
}

// DisplayTitle extracts a human-readable title from a local file path or URL.
func DisplayTitle(source string) string {
	s := strings.TrimSpace(source)
	if s == "" {
		return "Anhe Player"
	}
	if IsURL(s) {
		if u, err := url.Parse(s); err == nil {
			base := filepath.Base(u.Path)
			if base != "" && base != "/" && base != "." {
				return base
			}
			if u.Host != "" {
				return u.Host
			}
		}
		return s
	}
	base := filepath.Base(s)
	ext := filepath.Ext(base)
	if ext != "" && len(ext) < len(base) {
		return strings.TrimSuffix(base, ext)
	}
	return base
}

// FormatClock formats d as m:ss or h:mm:ss. Negative values are prefixed with "-".
func FormatClock(d time.Duration) string {
	neg := d < 0
	if neg {
		d = -d
	}
	total := int(d.Seconds())
	h := total / 3600
	m := (total % 3600) / 60
	s := total % 60
	var out string
	if h > 0 {
		out = fmt.Sprintf("%d:%02d:%02d", h, m, s)
	} else {
		out = fmt.Sprintf("%d:%02d", m, s)
	}
	if neg {
		return "-" + out
	}
	return out
}

// FindSiblingSubtitles discovers external subtitle files in the same directory
// whose filename shares the video's base stem (e.g. Movie.srt, Movie.zh-CN.ass),
// mirroring IINA's intelligent local subtitle auto-loading.
func FindSiblingSubtitles(videoPath string) []string {
	if videoPath == "" || IsURL(videoPath) {
		return nil
	}
	dir := filepath.Dir(videoPath)
	base := filepath.Base(videoPath)
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	if stem == "" {
		return nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	lowerStem := strings.ToLower(stem)
	var matches []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !IsSubtitle(name) {
			continue
		}
		lowerName := strings.ToLower(name)
		if lowerName == lowerStem+strings.ToLower(filepath.Ext(name)) ||
			strings.HasPrefix(lowerName, lowerStem+".") ||
			strings.HasPrefix(lowerName, lowerStem+"_") ||
			strings.HasPrefix(lowerName, lowerStem+" ") {
			matches = append(matches, filepath.Join(dir, name))
		}
	}
	slices.Sort(matches)
	return matches
}

// ListSiblingMedia returns sorted media files in the same directory as path.
func ListSiblingMedia(path string) []string {
	if path == "" || IsURL(path) {
		return nil
	}
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		full := filepath.Join(dir, e.Name())
		if IsMedia(full) {
			files = append(files, full)
		}
	}
	slices.Sort(files)
	return files
}
