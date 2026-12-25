package media

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"time"
)

var shiftTempSeq atomic.Uint64

// ShiftSubtitleFile reads an SRT or WebVTT file, shifts every cue timestamp by delay,
// and writes the shifted subtitle to a unique temp file path so players never serve a stale cached path.
func ShiftSubtitleFile(srcPath string, delay time.Duration) (string, error) {
	data, err := os.ReadFile(srcPath)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(filepath.Ext(srcPath))
	sep := ","
	if ext == ".vtt" {
		sep = "."
	}
	shifted := ShiftSubtitleText(DecodeSubtitleUTF8(data), delay, sep)
	seq := shiftTempSeq.Add(1)
	outPath := filepath.Join(os.TempDir(), fmt.Sprintf("anhe_sub_shifted_%d%s", seq, ext))
	if err := os.WriteFile(outPath, []byte(shifted), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}

// ShiftSubtitleText shifts SRT/VTT cue timing lines by delay.
func ShiftSubtitleText(text string, delay time.Duration, msSep string) string {
	if delay == 0 {
		return text
	}
	lines := strings.Split(text, "\n")
	for i, raw := range lines {
		cr := ""
		if strings.HasSuffix(raw, "\r") {
			cr = "\r"
			raw = strings.TrimSuffix(raw, "\r")
		}
		if !strings.Contains(raw, "-->") {
			continue
		}
		parts := strings.SplitN(raw, "-->", 2)
		startStr := strings.TrimSpace(parts[0])
		endRest := strings.TrimSpace(parts[1])
		endFields := strings.SplitN(endRest, " ", 2)
		endStr := endFields[0]
		tail := ""
		if len(endFields) > 1 {
			tail = " " + endFields[1]
		}
		s, ok1 := parseCueTime(startStr)
		e, ok2 := parseCueTime(endStr)
		if !ok1 || !ok2 {
			continue
		}
		s = max(s+delay, 0)
		e = max(e+delay, 0)
		lines[i] = formatCueTime(s, msSep) + " --> " + formatCueTime(e, msSep) + tail + cr
	}
	return strings.Join(lines, "\n")
}

func parseCueTime(s string) (time.Duration, bool) {
	s = strings.TrimSpace(s)
	// Support both HH:MM:SS,mmm (SRT) and HH:MM:SS.mmm / MM:SS.mmm (VTT)
	s = strings.Replace(s, ",", ".", 1)
	secParts := strings.SplitN(s, ".", 2)
	hms := strings.Split(secParts[0], ":")
	var h, m, sec, ms int
	var err error
	switch len(hms) {
	case 3:
		if h, err = strconv.Atoi(hms[0]); err != nil {
			return 0, false
		}
		if m, err = strconv.Atoi(hms[1]); err != nil {
			return 0, false
		}
		if sec, err = strconv.Atoi(hms[2]); err != nil {
			return 0, false
		}
	case 2:
		if m, err = strconv.Atoi(hms[0]); err != nil {
			return 0, false
		}
		if sec, err = strconv.Atoi(hms[1]); err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	if len(secParts) == 2 {
		msStr := secParts[1]
		if len(msStr) > 3 {
			msStr = msStr[:3]
		}
		for len(msStr) < 3 {
			msStr += "0"
		}
		if ms, err = strconv.Atoi(msStr); err != nil {
			return 0, false
		}
	}
	return time.Duration(h)*time.Hour +
		time.Duration(m)*time.Minute +
		time.Duration(sec)*time.Second +
		time.Duration(ms)*time.Millisecond, true
}

func formatCueTime(d time.Duration, msSep string) string {
	if d < 0 {
		d = 0
	}
	totalMS := int(d / time.Millisecond)
	h := totalMS / 3600000
	m := (totalMS % 3600000) / 60000
	s := (totalMS % 60000) / 1000
	ms := totalMS % 1000
	return fmt.Sprintf("%02d:%02d:%02d%s%03d", h, m, s, msSep, ms)
}
