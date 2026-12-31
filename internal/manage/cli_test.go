package manage

import "testing"

func TestCommands(t *testing.T) {
	for _, v := range []struct {
		name string
		args []string
		ok   bool
	}{
		{"service", []string{"service", "status", "RpcSs", "--json"}, true},
		{"service", []string{"open", "foo"}, false},
		{"service", []string{"status"}, false},
		{"service", []string{"stop", "RpcSs"}, false},
		{"startup", []string{"search", "some app"}, true},
		{"startup", []string{"list", "--json"}, true},
		{"startup", []string{"open", "--json"}, false},
		{"startup", []string{"search", "  "}, false},
		{"admin", nil, true},
		{"admin", []string{"check"}, true},
		{"admin", []string{"open"}, false},
		{"admin", []string{"status", "--json"}, true},
		{"admin", []string{"check", "extra"}, false},
	} {
		if _, e := Parse(v.name, v.args); (e == nil) != v.ok {
			t.Errorf("%s %v: %v", v.name, v.args, e)
		}
	}
}
func TestMatch(t *testing.T) {
	r := Request{Action: "status", Query: "rpc"}
	if r.Match("RpcSs", "RPC") || !r.Match("RPC", "") {
		t.Fatal("expected exact service name")
	}
	r.Action = "search"
	if !r.Match("test", "Rpc 服务") || r.Match("test", "服务") {
		t.Fatal("expected substring")
	}
}
