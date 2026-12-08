package main

import "testing"

func TestDesktopOnlyAllowsOwnNumericLoopback(t *testing.T) {
	const app = "http://127.0.0.1:49123"
	for _, tc := range []struct {
		url  string
		want bool
	}{
		{app + "/", true}, {app + "/api/audit/live?x=y", true}, {app + "/#networks", true},
		{"https://127.0.0.1:49123/", false}, {"http://127.0.0.1:49124/", false},
		{"http://localhost:49123/", false}, {"http://127.0.0.1:49123@outside.invalid/", false},
		{"http://other@127.0.0.1:49123/", false}, {"http://[::1]:49123/", false},
		{"file:///test", false}, {"data:text/html,Example", false}, {"/api/settings", false},
		{"http://127.0.0.1:49123.invalid/", false},
	} {
		if got := sameDesktopOrigin(tc.url, app); got != tc.want {
			t.Errorf("%s allowed=%v, want %v", tc.url, got, tc.want)
		}
	}
}
