// Package locale chooses the user interface language independently of the
// MSYS runtime's LANG setting. Command names and machine-readable output stay stable.
package locale

import (
	"os"
	"strings"
	"sync"
)

func normalize(tag string) string {
	tag, _, _ = strings.Cut(tag, ".")
	tag = strings.ToLower(strings.ReplaceAll(tag, "_", "-"))
	switch tag {
	case "zh-cn", "zh-sg", "zh-hans", "zh-hans-cn", "zh-hans-sg", "zh-chs":
		return "zh-CN"
	case "zh-tw", "zh-hant-tw":
		return "zh-TW"
	case "zh-hk", "zh-hant-hk":
		return "zh-HK"
	}
	return "en"
}

// Each tool invocation reads the preference at most once.
var savedLanguage = sync.OnceValue(Preference)

func Language() string {
	tag := os.Getenv("RINB_LANG")
	if tag == "" {
		tag = savedLanguage()
	}
	return Resolve(tag)
}
func Resolve(tag string) string {
	if tag == "auto" {
		return systemLanguage
	}
	return normalize(tag)
}

var systemLanguage = normalize(systemTag())

func Pick(en, cn, tw, hk string) string {
	switch Language() {
	case "zh-CN":
		return cn
	case "zh-TW":
		return tw
	case "zh-HK":
		return hk
	}
	return en
}
