package main

import "testing"

func TestSearch(t *testing.T) {
	apps := []app{{Name: "Visual Studio Code", Publisher: "Microsoft"}, {Name: "Code"}, {Name: "微信开发者工具"}, {Name: "Firefox"}, {Name: "C++ Builder"}}
	for q, first := range map[string]string{"code": "Code", "VSC": "Visual Studio Code", "micRosOft": "Visual Studio Code", "visual studio": "Visual Studio Code", "开发": "微信开发者工具", "firefx": "Firefox", "C++": "C++ Builder"} {
		got := search(apps, q)
		if len(got) == 0 || got[0].Name != first {
			t.Errorf("%s -> %v", q, got)
		}
	}
	if len(search(apps, " ")) != 0 || len(search(apps, "*")) != 0 {
		t.Fatal("empty search")
	}
}
