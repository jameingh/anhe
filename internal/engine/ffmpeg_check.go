package engine

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
)

type ffmpegLib struct {
	name   string
	url    string
	sha256 string
}

// windowsFFmpegLibs mirrors nsgo-media v0.2.0 ffmpeg-9.0.2-4 windows_x64 manifest.
var windowsFFmpegLibs = []ffmpegLib{
	{
		name:   "avutil-61.dll",
		url:    "https://github.com/nsgo-dev/nsgo-media/releases/download/ffmpeg-9.0.2-4/windows_x64-avutil-61.dll",
		sha256: "d4434b250ebed3d5491443d60a318f55837766e9fb710f45ea2dee2508d50a5f",
	},
	{
		name:   "swresample-7.dll",
		url:    "https://github.com/nsgo-dev/nsgo-media/releases/download/ffmpeg-9.0.2-4/windows_x64-swresample-7.dll",
		sha256: "ac4f5f68564ed66d717a30b9160b61ddcd5ee206b4088ca302453d691cf2dd0e",
	},
	{
		name:   "swscale-10.dll",
		url:    "https://github.com/nsgo-dev/nsgo-media/releases/download/ffmpeg-9.0.2-4/windows_x64-swscale-10.dll",
		sha256: "c5c81ae8a4e5447fd5cc046b48d9eb3a60f2dfe29f2e021bae2e31d2e5abb925",
	},
	{
		name:   "avcodec-63.dll",
		url:    "https://github.com/nsgo-dev/nsgo-media/releases/download/ffmpeg-9.0.2-4/windows_x64-avcodec-63.dll",
		sha256: "e4f83d713a9d63bd743c31592647b09d7ec31b3fe18982e4bd4e23482763bc36",
	},
	{
		name:   "avformat-63.dll",
		url:    "https://github.com/nsgo-dev/nsgo-media/releases/download/ffmpeg-9.0.2-4/windows_x64-avformat-63.dll",
		sha256: "c7991ccd3f5926912b5cdee1ad2adaec180a534fff6b1fef753c2ca10be0bf84",
	},
	{
		name:   "avfilter-12.dll",
		url:    "https://github.com/nsgo-dev/nsgo-media/releases/download/ffmpeg-9.0.2-4/windows_x64-avfilter-12.dll",
		sha256: "56ed8b91c267a30645f193fd6499c703b997b152f77f2d39c241e40bb0660c35",
	},
}

// FFmpegDir returns the preferred directory for runtime FFmpeg DLLs on Windows.
func FFmpegDir() string {
	if env := os.Getenv("NSGO_MEDIA_FFMPEG"); env != "" {
		return env
	}
	if exe, err := os.Executable(); err == nil {
		return filepath.Dir(exe)
	}
	if wd, err := os.Getwd(); err == nil {
		return wd
	}
	return "."
}

// MissingFFmpegLibs returns filenames of required Windows FFmpeg DLLs not found on disk.
func MissingFFmpegLibs() []string {
	if runtime.GOOS != "windows" {
		return nil
	}
	dirs := []string{FFmpegDir()}
	if wd, err := os.Getwd(); err == nil && wd != dirs[0] {
		dirs = append(dirs, wd)
	}
	var missing []string
	for _, lib := range windowsFFmpegLibs {
		found := false
		for _, d := range dirs {
			if _, err := os.Stat(filepath.Join(d, lib.name)); err == nil {
				found = true
				break
			}
		}
		if !found {
			missing = append(missing, lib.name)
		}
	}
	return missing
}

// DownloadFFmpegLibs downloads and SHA-256 verifies missing Windows FFmpeg DLLs into destDir.
func DownloadFFmpegLibs(destDir string, onProgress func(done, total int, name string)) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	total := len(windowsFFmpegLibs)
	for i, lib := range windowsFFmpegLibs {
		dst := filepath.Join(destDir, lib.name)
		if existing, err := os.ReadFile(dst); err == nil {
			sum := sha256.Sum256(existing)
			if hex.EncodeToString(sum[:]) == lib.sha256 {
				if onProgress != nil {
					onProgress(i+1, total, lib.name)
				}
				continue
			}
		}
		if onProgress != nil {
			onProgress(i, total, lib.name)
		}
		resp, err := http.Get(lib.url)
		if err != nil {
			return fmt.Errorf("download %s: %w", lib.name, err)
		}
		body, readErr := io.ReadAll(resp.Body)
		resp.Body.Close()
		if readErr != nil || resp.StatusCode != http.StatusOK {
			return fmt.Errorf("download %s: status=%d err=%v", lib.name, resp.StatusCode, readErr)
		}
		sum := sha256.Sum256(body)
		if got := hex.EncodeToString(sum[:]); got != lib.sha256 {
			return fmt.Errorf("sha256 mismatch for %s", lib.name)
		}
		if err := os.WriteFile(dst, body, 0o644); err != nil {
			return fmt.Errorf("write %s: %w", lib.name, err)
		}
		if onProgress != nil {
			onProgress(i+1, total, lib.name)
		}
	}
	return nil
}
