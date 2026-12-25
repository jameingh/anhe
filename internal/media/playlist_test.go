package media

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFindSiblingMediaNaturalOrder(t *testing.T) {
	dir := t.TempDir()
	files := []string{"EP10.mp4", "EP2.mp4", "EP1.mkv", "note.txt", "song.mp3"}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := FindSiblingMedia(filepath.Join(dir, "EP1.mkv"))
	want := []string{
		filepath.Join(dir, "EP1.mkv"),
		filepath.Join(dir, "EP2.mp4"),
		filepath.Join(dir, "EP10.mp4"),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("FindSiblingMedia = %v, want %v", got, want)
	}
}

func TestSaveAndLoadM3U(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "list.m3u")
	src := []string{
		filepath.Join(dir, "a.mp4"),
		"https://example.invalid/stream.m3u8",
	}
	if err := SaveM3U(p, src); err != nil {
		t.Fatal(err)
	}
	got, err := LoadM3U(p)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(got, src) {
		t.Fatalf("LoadM3U = %v, want %v", got, src)
	}
}
