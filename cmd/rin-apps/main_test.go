package main

import "testing"

func TestSelection(t *testing.T) {
	chosen := app{Name: "Demo", Scope: "user", Code: "ABC", Version: "1"}
	changed := chosen
	changed.Version = "2"
	for _, test := range []struct {
		name          string
		confirm       bool
		before, after []app
		ran, success  bool
	}{
		{"cancel", false, []app{chosen}, nil, false, false},
		{"ambiguous", true, []app{chosen, changed}, nil, false, false},
		{"changed", true, []app{changed}, nil, false, false},
		{"missing", true, nil, nil, false, false},
		{"still-present", true, []app{chosen}, []app{chosen}, true, false},
		{"verified", true, []app{chosen}, nil, true, true},
	} {
		t.Run(test.name, func(t *testing.T) {
			ran := false
			b := backend{
				list: func() ([]app, error) {
					if ran {
						return test.after, nil
					}
					return test.before, nil
				},
				confirm: func(string, string) bool { return test.confirm },
				uninstall: func(a app) error {
					if a != chosen {
						t.Fatal(a)
					}
					ran = true
					return nil
				},
			}
			err := b.remove(chosen)
			if (err == nil) != test.success || ran != test.ran {
				t.Fatal(err, ran)
			}
		})
	}
}
