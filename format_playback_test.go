package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/nsgo-dev/nsgo-media/player"
	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/nsgotest"
)

type formatCase struct {
	name      string
	file      string
	ffmpegArg []string
	hasVideo  bool
}

func waitUntil(t *testing.T, app *nsgotest.App, timeout time.Duration, cond func() bool) bool {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for !cond() {
		if time.Now().After(deadline) {
			return false
		}
		app.Advance(16 * time.Millisecond)
		time.Sleep(10 * time.Millisecond)
	}
	return true
}

func TestMainstreamVideoFormats(t *testing.T) {
	ffmpegPath, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("ffmpeg CLI not found on PATH; skipping format generation test")
	}

	// Point nsgo-media to the project directory where FFmpeg 9 DLLs live.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(cwd, "avcodec-63.dll")); err == nil {
		t.Setenv("NSGO_MEDIA_FFMPEG", cwd)
	}

	tmpDir := t.TempDir()

	cases := []formatCase{
		{
			name: "MP4 (H.264 + AAC)",
			file: "sample.mp4",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "MKV (H.264 + AAC)",
			file: "sample_h264.mkv",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "MKV (HEVC/H.265 + Opus)",
			file: "sample_hevc.mkv",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "libx265", "-pix_fmt", "yuv420p", "-c:a", "libopus", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "WebM (VP9 + Opus)",
			file: "sample.webm",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "libvpx-vp9", "-deadline", "realtime", "-cpu-used", "8", "-c:a", "libopus", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "MOV (H.264 + AAC)",
			file: "sample.mov",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "AVI (MPEG-4 + MP3)",
			file: "sample.avi",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "mpeg4", "-c:a", "libmp3lame", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "FLV (H.264 + AAC)",
			file: "sample.flv",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "MPEG-TS (.ts, H.264 + AAC)",
			file: "sample.ts",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "testsrc=duration=2:size=320x180:rate=25",
				"-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:v", "libx264", "-pix_fmt", "yuv420p", "-c:a", "aac", "-shortest",
			},
			hasVideo: true,
		},
		{
			name: "MP3 (Audio)",
			file: "sample.mp3",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:a", "libmp3lame",
			},
			hasVideo: false,
		},
		{
			name: "FLAC (Lossless Audio)",
			file: "sample.flac",
			ffmpegArg: []string{
				"-y", "-f", "lavfi", "-i", "sine=frequency=440:duration=2",
				"-c:a", "flac",
			},
			hasVideo: false,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			outPath := filepath.Join(tmpDir, tc.file)
			args := append(append([]string{}, tc.ffmpegArg...), outPath)
			if out, err := exec.Command(ffmpegPath, args...).CombinedOutput(); err != nil {
				t.Fatalf("ffmpeg generate %s failed: %v\n%s", tc.file, err, string(out))
			}

			var p *player.Player
			app := nsgotest.Start(t, func(cx *core.Scope) core.Node {
				p = player.New(cx)
				p.Open(outPath)
				p.Play()
				return player.View{Player: p, Style: core.Style{FlexGrow: 1}}
			})

			ok := waitUntil(t, app, 6*time.Second, func() bool {
				s := p.State()
				if s == player.Failed {
					return true
				}
				return p.Info() != nil && p.Position() >= 300*time.Millisecond
			})

			if p.State() == player.Failed {
				t.Fatalf("FAILED to open/play %s: %v", tc.name, p.Err())
			}
			if !ok {
				t.Fatalf("TIMEOUT playing %s: state=%v pos=%v dur=%v err=%v",
					tc.name, p.State(), p.Position(), p.Duration(), p.Err())
			}
			w, h := p.VideoSize()
			if tc.hasVideo && (w != 320 || h != 180) {
				t.Errorf("unexpected video size for %s: got %dx%d want 320x180", tc.name, w, h)
			}
			info := p.Info()
			t.Logf("PASS %-28s | format=%-16s | size=%dx%d | dur=%v | pos=%v | hw=%q | tracks=%d",
				tc.name, info.Format, w, h, info.Duration.Round(time.Millisecond),
				p.Position().Round(time.Millisecond), p.HardwareDevice(), len(info.Tracks))
		})
	}
}
