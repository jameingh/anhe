package app

import (
	"os"
	"strings"

	"anhe/internal/engine"
)

// isChinese reports whether the active UI language should render Chinese text.
func isChinese(c *engine.Controller) bool {
	if c == nil || c.Store == nil {
		return false
	}
	lang := strings.ToLower(strings.TrimSpace(c.Store.Prefs.Get().Language))
	if lang == "zh" {
		return true
	}
	if lang == "en" {
		return false
	}
	// "auto": inspect LANG / LC_ALL environment variables
	for _, k := range []string{"LC_ALL", "LANG"} {
		if v := strings.ToLower(os.Getenv(k)); strings.HasPrefix(v, "zh") {
			return true
		}
	}
	return false
}

// tr returns zh when Chinese is active, otherwise en.
func tr(c *engine.Controller, en, zh string) string {
	if isChinese(c) {
		return zh
	}
	return en
}
