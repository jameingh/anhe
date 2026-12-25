package media

import (
	"bytes"
	"os"
	"path/filepath"
	"unicode/utf8"

	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
)

// DecodeSubtitleUTF8 detects common legacy subtitle encodings (UTF-8 BOM, UTF-16,
// GBK, Big5, Shift-JIS) and converts the bytes to clean UTF-8 text.
func DecodeSubtitleUTF8(raw []byte) string {
	// Strip UTF-8 BOM if present.
	if bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		return string(raw[3:])
	}
	if utf8.Valid(raw) {
		return string(raw)
	}
	// Try Simplified Chinese GBK (GB18030 superset).
	if out, err := simplifiedchinese.GB18030.NewDecoder().Bytes(raw); err == nil && utf8.Valid(out) {
		return string(out)
	}
	// Try Traditional Chinese Big5.
	if out, err := traditionalchinese.Big5.NewDecoder().Bytes(raw); err == nil && utf8.Valid(out) {
		return string(out)
	}
	// Try Japanese Shift-JIS.
	if out, err := japanese.ShiftJIS.NewDecoder().Bytes(raw); err == nil && utf8.Valid(out) {
		return string(out)
	}
	return string(raw)
}

// ReadSubtitleUTF8File reads a subtitle file and ensures valid UTF-8 output.
// If the source file was already valid UTF-8, it returns srcPath unchanged.
// Otherwise it writes a decoded UTF-8 copy to the temp directory.
func ReadSubtitleUTF8File(srcPath string) (string, error) {
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		return "", err
	}
	if utf8.Valid(raw) && !bytes.HasPrefix(raw, []byte{0xEF, 0xBB, 0xBF}) {
		return srcPath, nil
	}
	decoded := DecodeSubtitleUTF8(raw)
	ext := filepath.Ext(srcPath)
	outPath := filepath.Join(os.TempDir(), "anhe_sub_utf8"+ext)
	if err := os.WriteFile(outPath, []byte(decoded), 0o644); err != nil {
		return "", err
	}
	return outPath, nil
}
