package mnema

import "testing"

func TestExplicitGatewayURLIsCheckedLikeBaseURL(t *testing.T) {
	cases := []struct {
		gw       string
		insecure bool
		ok       bool
	}{
		{"", false, true},
		{"wss://talk.example.org/gw", false, true},
		{"ws://talk.example.org/gw", false, false},
		{"ws://talk.example.org/gw", true, true},
		{"ws://localhost:8080/gw", false, true},
		{"ws://127.0.0.1:8080/gw", false, true},
		{"https://talk.example.org/gw", false, false},
		{"talk.example.org/gw", false, false},
	}
	for _, tc := range cases {
		_, err := New(Options{BaseURL: "https://talk.example.org", Token: testToken, GatewayURL: tc.gw, AllowInsecure: tc.insecure})
		if (err == nil) != tc.ok {
			t.Errorf("GatewayURL %q insecure=%v: err = %v, want ok=%v", tc.gw, tc.insecure, err, tc.ok)
		}
	}
}
