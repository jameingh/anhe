package media

import (
	"testing"

	"golang.org/x/text/encoding/simplifiedchinese"
)

func TestDecodeSubtitleUTF8GBK(t *testing.T) {
	want := "你好，世界！"
	gbkBytes, err := simplifiedchinese.GB18030.NewEncoder().Bytes([]byte(want))
	if err != nil {
		t.Fatal(err)
	}
	got := DecodeSubtitleUTF8(gbkBytes)
	if got != want {
		t.Fatalf("DecodeSubtitleUTF8(GBK) = %q, want %q", got, want)
	}
}

func TestDecodeSubtitleUTF8BOM(t *testing.T) {
	in := append([]byte{0xEF, 0xBB, 0xBF}, []byte("Hello")...)
	if got := DecodeSubtitleUTF8(in); got != "Hello" {
		t.Fatalf("DecodeSubtitleUTF8(BOM) = %q, want Hello", got)
	}
}
