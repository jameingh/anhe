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
	"time"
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

var ffmpegHTTPClient = &http.Client{
	Timeout: 5 * time.Minute,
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

// verifyFileSHA256 reports whether the file at path matches expected hex SHA-256.
func verifyFileSHA256(path, expected string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return false
	}
	return hex.EncodeToString(h.Sum(nil)) == expected
}

// DownloadFFmpegLibs downloads and atomically verifies missing Windows FFmpeg DLLs into destDir.
// Each file is streamed to a .part file, checked against its SHA-256 digest, then renamed into place.
func DownloadFFmpegLibs(destDir string, onProgress func(done, total int, label string)) error {
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	total := len(windowsFFmpegLibs)
	for i, lib := range windowsFFmpegLibs {
		dst := filepath.Join(destDir, lib.name)
		if verifyFileSHA256(dst, lib.sha256) {
			if onProgress != nil {
				onProgress(i+1, total, lib.name)
			}
			continue
		}
		if onProgress != nil {
			onProgress(i, total, lib.name)
		}
		resp, err := ffmpegHTTPClient.Get(lib.url)
		if err != nil {
			return fmt.Errorf("download %s: %w", lib.name, err)
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			return fmt.Errorf("download %s: HTTP %d", lib.name, resp.StatusCode)
		}

		partPath := dst + ".part"
		out, err := os.Create(partPath)
		if err != nil {
			resp.Body.Close()
			return fmt.Errorf("create %s: %w", partPath, err)
		}

		hasher := sha256.New()
		buf := make([]byte, 64*1024)
		var written int64
		contentLen := resp.ContentLength
		lastPct := -1

		var copyErr error
		for {
			n, rErr := resp.Body.Read(buf)
			if n > 0 {
				if _, wErr := out.Write(buf[:n]); wErr != nil {
					copyErr = wErr
					break
				}
				_, _ = hasher.Write(buf[:n])
				written += int64(n)
				if onProgress != nil && contentLen > 0 {
					pct := int(written * 100 / contentLen)
					if pct/5 != lastPct/5 {
						lastPct = pct
						onProgress(i, total, fmt.Sprintf("%s (%d%%)", lib.name, pct))
					}
				}
			}
			if rErr == io.EOF {
				break
			}
			if rErr != nil {
				copyErr = rErr
				break
			}
		}
		resp.Body.Close()
		closeErr := out.Close()

		if copyErr != nil || closeErr != nil {
			_ = os.Remove(partPath)
			if copyErr != nil {
				return fmt.Errorf("stream %s: %w", lib.name, copyErr)
			}
			return fmt.Errorf("close %s: %w", lib.name, closeErr)
		}

		if got := hex.EncodeToString(hasher.Sum(nil)); got != lib.sha256 {
			_ = os.Remove(partPath)
			return fmt.Errorf("sha256 mismatch for %s", lib.name)
		}

		if err := os.Rename(partPath, dst); err != nil {
			_ = os.Remove(partPath)
			return fmt.Errorf("install %s: %w", lib.name, err)
		}
		if onProgress != nil {
			onProgress(i+1, total, lib.name)
		}
	}
	return nil
}
