package locale

import "testing"

func TestNormalize(t *testing.T) {
	for tag, want := range map[string]string{"zh-CN": "zh-CN", "zh_SG.UTF-8": "zh-CN", "zh-Hans-CN": "zh-CN", "zh-Hant-TW": "zh-TW", "zh-HK": "zh-HK", "zh-Hant-HK": "zh-HK", "zh-MO": "en", "fr-FR": "en", "ja-JP": "en", "": "en", "zh-TW": "zh-TW", "zh-Hans": "zh-CN", "en-US": "en"} {
		if got := normalize(tag); got != want {
			t.Errorf("%q %s", tag, got)
		}
	}
}

func TestPreference(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("APPDATA", dir)
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	if Preference() != "auto" {
		t.Fatal("default")
	}
	for _, tag := range []string{"zh-CN", "zh-TW", "zh-HK", "en", "auto"} {
		if e := SavePreference(tag); e != nil || Preference() != tag {
			t.Fatal(tag, e)
		}
	}
	if SavePreference("en\nzh-CN") == nil {
		t.Fatal("invalid setting accepted")
	}
	t.Setenv("RINB_LANG", "auto")
	if Language() != systemLanguage {
		t.Fatal("auto")
	}
}
