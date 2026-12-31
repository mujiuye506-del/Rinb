package dialog

import (
	"bytes"
	"strings"
	"testing"
)

func TestChoice(t *testing.T) {
	t.Setenv("RINB_LANG", "zh-CN")
	for _, c := range []struct {
		name string
		keys []key
		want bool
	}{
		{"default", []key{enter}, false},
		{"confirm", []key{yes, enter}, true},
		{"escape", []key{yes, cancel}, false},
		{"undo", []key{yes, no, enter}, false},
		{"unexpected", []key{yes, reset, enter}, false},
		{"disconnect", []key{yes}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			var b bytes.Buffer
			i := 0
			got := selectOption(&b, "确认？", "说明", func() key {
				if i >= len(c.keys) {
					return cancel
				}
				i++
				return c.keys[i-1]
			}, false)
			if got != c.want || !strings.Contains(b.String(), "> [ 否 ]（默认）") || strings.Contains(b.String(), "\x1b") {
				t.Fatal(got, b.String())
			}
		})
	}
}

func TestPromptSafety(t *testing.T) {
	if strings.ContainsAny(Path("a\n\x1b[31m\u202e"), "\n\x1b\u202e") {
		t.Fatal("control character in path")
	}
	t.Setenv("RIN_MCP", "1")
	if Interactive() || Ask("test", "test") {
		t.Fatal("MCP confirmation")
	}
}

func TestLocalizedChoice(t *testing.T) {
	for tag, label := range map[string]string{"de-DE": "> [ No ] (default)", "zh-HK": "> [ 否 ]（默認）", "zh-TW": "> [ 否 ]（預設）"} {
		t.Setenv("RINB_LANG", tag)
		var b bytes.Buffer
		if selectOption(&b, "", "", func() key { return enter }, false) || !strings.Contains(b.String(), label) {
			t.Fatal(tag, b.String())
		}
	}
}
