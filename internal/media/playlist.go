package media

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// FindSiblingMedia returns all video or audio files in the same directory as path,
// sorted naturally so episode numbers order properly (e.g. EP01, EP02, EP10).
func FindSiblingMedia(path string) []string {
	if path == "" || IsURL(path) {
		return nil
	}
	dir := filepath.Dir(path)
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	wantAudio := IsAudio(path)
	var out []string
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if wantAudio {
			if !IsAudio(name) {
				continue
			}
		} else {
			if !IsMedia(name) || IsAudio(name) {
				continue
			}
		}
		out = append(out, filepath.Join(dir, name))
	}
	sort.Slice(out, func(i, j int) bool {
		return naturalLess(strings.ToLower(filepath.Base(out[i])), strings.ToLower(filepath.Base(out[j])))
	})
	return out
}

// SaveM3U writes a simple UTF-8 M3U playlist file.
func SaveM3U(path string, sources []string) error {
	var b strings.Builder
	b.WriteString("#EXTM3U\n")
	for _, s := range sources {
		if strings.TrimSpace(s) == "" {
			continue
		}
		b.WriteString(s)
		b.WriteByte('\n')
	}
	return os.WriteFile(path, []byte(b.String()), 0o644)
}

// LoadM3U parses entries from an M3U/M3U8 playlist file, ignoring comment lines.
// Relative paths are resolved against the playlist file's directory.
func LoadM3U(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	dir := filepath.Dir(path)
	var out []string
	for _, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if !IsURL(line) && !filepath.IsAbs(line) {
			line = filepath.Join(dir, line)
		}
		out = append(out, line)
	}
	return out, nil
}

// MatchesFilter performs case-insensitive substring matching for search inputs.
func MatchesFilter(text, query string) bool {
	q := strings.TrimSpace(strings.ToLower(query))
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(text), q)
}

// naturalLess compares two strings with embedded decimal numbers compared numerically.
func naturalLess(a, b string) bool {
	ia, ib := 0, 0
	ra, rb := []rune(a), []rune(b)
	for ia < len(ra) && ib < len(rb) {
		if unicode.IsDigit(ra[ia]) && unicode.IsDigit(rb[ib]) {
			ja, jb := ia, ib
			for ja < len(ra) && unicode.IsDigit(ra[ja]) {
				ja++
			}
			for jb < len(rb) && unicode.IsDigit(rb[jb]) {
				jb++
			}
			na, errA := strconv.ParseUint(string(ra[ia:ja]), 10, 64)
			nb, errB := strconv.ParseUint(string(rb[ib:jb]), 10, 64)
			if errA == nil && errB == nil && na != nb {
				return na < nb
			}
			if ja-ia != jb-ib {
				return ja-ia < jb-ib
			}
			ia, ib = ja, jb
			continue
		}
		if ra[ia] != rb[ib] {
			return ra[ia] < rb[ib]
		}
		ia++
		ib++
	}
	return len(ra) < len(rb)
}
