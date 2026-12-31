package locale

import "testing"

func TestNormalize(t *testing.T) {
	for tag, want := range map[string]string{"zh-CN": "zh-CN", "zh_SG.UTF-8": "zh-CN", "zh-Hans-CN": "zh-CN", "zh-Hant-TW": "zh-TW", "zh-HK": "zh-HK", "zh-Hant-HK": "zh-HK", "zh-MO": "en", "fr-FR": "en", "ja-JP": "en", "": "en", "zh-TW": "zh-TW", "zh-Hans": "zh-CN", "en-US": "en"} {
		if got := normalize(tag); got != want {
			t.Errorf("%q %s", tag, got)
		}
	}
}
