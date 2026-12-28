package config

import (
	"os"
	"path/filepath"
	"testing"
)

func load(t *testing.T, file string) *Config {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.json")
	if file != "" {
		if err := os.WriteFile(p, []byte(file), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("LIFNA_CONFIG", p)
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLoadAPIURL(t *testing.T) {
	t.Setenv("LIFNA_API_URL", "")
	t.Setenv("LIFNA_TOKEN", "")
	cases := []struct{ name, file, url, token string }{
		{"no file", "", DefaultAPIURL, ""},
		{"retired address", `{"api_url":"https://app.lifna.io","token":"old"}`, DefaultAPIURL, ""},
		{"retired address with slash", `{"api_url":"https://app.lifna.io/","token":"old"}`, DefaultAPIURL, ""},
		{"self-hosted", `{"api_url":"https://lifna.example.com","token":"keep"}`, "https://lifna.example.com", "keep"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c := load(t, tc.file)
			if c.APIURL != tc.url || c.Token != tc.token {
				t.Errorf("got %q %q, want %q %q", c.APIURL, c.Token, tc.url, tc.token)
			}
		})
	}
}

func TestEnvironmentTokenSurvivesRetiredAddress(t *testing.T) {
	t.Setenv("LIFNA_API_URL", "")
	t.Setenv("LIFNA_TOKEN", "ci")
	c := load(t, `{"api_url":"https://app.lifna.io","token":"old"}`)
	if c.APIURL != DefaultAPIURL || c.Token != "ci" {
		t.Errorf("got %q %q", c.APIURL, c.Token)
	}
}
