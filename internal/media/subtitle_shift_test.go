package media

import (
	"strings"
	"testing"
	"time"
)

func TestShiftSubtitleTextSRT(t *testing.T) {
	in := "1\n00:00:01,500 --> 00:00:03,200\nHello world\n"
	got := ShiftSubtitleText(in, 500*time.Millisecond, ",")
	if !strings.Contains(got, "00:00:02,000 --> 00:00:03,700") {
		t.Fatalf("unexpected shifted SRT: %q", got)
	}
}

func TestShiftSubtitleTextVTTClampZero(t *testing.T) {
	in := "WEBVTT\n\n00:00:00.400 --> 00:00:02.000 align:start\nLine\n"
	got := ShiftSubtitleText(in, -1*time.Second, ".")
	if !strings.Contains(got, "00:00:00.000 --> 00:00:01.000 align:start") {
		t.Fatalf("unexpected shifted VTT: %q", got)
	}
}
