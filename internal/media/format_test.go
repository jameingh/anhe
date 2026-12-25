package media

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFormatClock(t *testing.T) {
	cases := []struct {
		in   time.Duration
		want string
	}{
		{0, "0:00"},
		{65 * time.Second, "1:05"},
		{3661 * time.Second, "1:01:01"},
		{-12 * time.Second, "-0:12"},
	}
	for _, tc := range cases {
		if got := FormatClock(tc.in); got != tc.want {
			t.Errorf("FormatClock(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestDisplayTitle(t *testing.T) {
	if got := DisplayTitle(`/movies/Inception.2010.mkv`); got != "Inception.2010" {
		t.Errorf("got %q", got)
	}
	if got := DisplayTitle(`https://cdn.example.com/hls/master.m3u8`); got != "master.m3u8" {
		t.Errorf("got %q", got)
	}
	if got := DisplayTitle(""); got != "Anhe Player" {
		t.Errorf("got %q", got)
	}
}

func TestFindSiblingSubtitles(t *testing.T) {
	dir := t.TempDir()
	video := filepath.Join(dir, "Dune.mkv")
	files := []string{
		"Dune.mkv",
		"Dune.srt",
		"Dune.zh-CN.ass",
		"OtherMovie.srt",
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("test"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	subs := FindSiblingSubtitles(video)
	if len(subs) != 2 {
		t.Fatalf("expected 2 sibling subtitles, got %v", subs)
	}
}
