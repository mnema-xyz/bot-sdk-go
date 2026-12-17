package mnema

import "testing"

func TestGatewayAndResumeAddressesNeverDowngradeTheScheme(t *testing.T) {
	cases := []struct {
		gw, base string
		want     bool
	}{
		{"wss://talk.example.org/gw", "https://talk.example.org", true},
		{"ws://talk.example.org:443/gw", "https://talk.example.org", false},
		{"ws://talk.example.org/gw", "https://talk.example.org", false},
		{"ws://talk.example.org/gw", "http://talk.example.org", true},
		{"wss://talk.example.org:80/gw", "http://talk.example.org", false},
		{"wss://talk.example.org/gw", "http://talk.example.org", false},
		{"http://talk.example.org/gw", "http://talk.example.org", false},
	}
	for _, tc := range cases {
		if got := gatewayOnConfiguredServer(tc.gw, tc.base); got != tc.want {
			t.Errorf("gatewayOnConfiguredServer(%q, %q) = %v, want %v", tc.gw, tc.base, got, tc.want)
		}
	}
	const base = "https://talk.example.org/talk/api/bot/v1/gateway"
	if got := sanitizeResumeURL("ws://talk.example.org/r?s=1", base); got != base {
		t.Errorf("downgraded resume = %q, want base unchanged", got)
	}
}
