package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestDownloadFFmpegLibsAtomicAndRollback(t *testing.T) {
	orig := windowsFFmpegLibs
	defer func() { windowsFFmpegLibs = orig }()

	payload := []byte("fake-ffmpeg-dll-content")
	sum := sha256.Sum256(payload)
	goodHash := hex.EncodeToString(sum[:])

	t.Run("success", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write(payload)
		}))
		defer srv.Close()

		windowsFFmpegLibs = []ffmpegLib{{
			name:   "test.dll",
			url:    srv.URL + "/test.dll",
			sha256: goodHash,
		}}
		dir := t.TempDir()
		var calls int
		if err := DownloadFFmpegLibs(dir, func(done, total int, label string) { calls++ }); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(filepath.Join(dir, "test.dll")); err != nil {
			t.Fatalf("expected test.dll to exist: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dir, "test.dll.part")); !os.IsNotExist(err) {
			t.Fatalf("expected .part file to be renamed away")
		}
		if calls == 0 {
			t.Fatal("expected progress callback to be invoked")
		}
	})

	t.Run("sha256 mismatch rolls back part file", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("corrupted"))
		}))
		defer srv.Close()

		windowsFFmpegLibs = []ffmpegLib{{
			name:   "bad.dll",
			url:    srv.URL + "/bad.dll",
			sha256: goodHash,
		}}
		dir := t.TempDir()
		if err := DownloadFFmpegLibs(dir, nil); err == nil {
			t.Fatal("expected sha256 mismatch error")
		}
		if _, err := os.Stat(filepath.Join(dir, "bad.dll")); !os.IsNotExist(err) {
			t.Fatalf("corrupted bad.dll must not be installed")
		}
		if _, err := os.Stat(filepath.Join(dir, "bad.dll.part")); !os.IsNotExist(err) {
			t.Fatalf("expected failed .part file to be removed")
		}
	})

	t.Run("http error fails cleanly", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusInternalServerError)
		}))
		defer srv.Close()

		windowsFFmpegLibs = []ffmpegLib{{
			name:   "err.dll",
			url:    srv.URL + "/err.dll",
			sha256: goodHash,
		}}
		dir := t.TempDir()
		if err := DownloadFFmpegLibs(dir, nil); err == nil {
			t.Fatal("expected HTTP error")
		}
	})
}
