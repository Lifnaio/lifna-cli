package cmd

import "testing"

func TestVersionLess(t *testing.T) {
	cases := []struct {
		a, b string
		want bool
	}{
		{"0.1.0", "0.2.0", true},
		{"v0.10.0", "0.9.9", false},
		{"1.0.0", "1.0.0", false},
		{"1.0.0-rc1", "1.0.1", true},
		{"2.0.0", "1.9.9", false},
	}
	for _, c := range cases {
		if got := versionLess(c.a, c.b); got != c.want {
			t.Errorf("versionLess(%q, %q) = %v, want %v", c.a, c.b, got, c.want)
		}
	}
}

func TestParseTargetSplitsOnLastDot(t *testing.T) {
	site, env, err := parseTarget(nil, "acme.main")
	if err != nil || site != "acme" || env != "main" {
		t.Fatalf("got %q %q %v", site, env, err)
	}
}
