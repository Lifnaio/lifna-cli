// Package config stores the API URL and access token in the user's config dir.
package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
)

const DefaultAPIURL = "https://cloud.lifna.io"

// retiredAPIURL was the default up to v1.0.1, so login saved it to users' files.
const retiredAPIURL = "https://app.lifna.io"

type Config struct {
	APIURL string `json:"api_url"`
	Token  string `json:"token,omitempty"`
}

func Path() (string, error) {
	if p := os.Getenv("LIFNA_CONFIG"); p != "" {
		return p, nil
	}
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "lifna", "config.json"), nil
}

// Load reads the config file, then applies LIFNA_API_URL and LIFNA_TOKEN so CI
// jobs can run without a file.
func Load() (*Config, error) {
	c := &Config{}
	p, err := Path()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(p)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if len(data) > 0 {
		if err := json.Unmarshal(data, c); err != nil {
			return nil, err
		}
	}
	if strings.TrimRight(c.APIURL, "/") == retiredAPIURL {
		// Its tokens are not valid on the new address, so the user signs in again.
		c = &Config{}
	}
	if v := os.Getenv("LIFNA_API_URL"); v != "" {
		c.APIURL = v
	}
	if v := os.Getenv("LIFNA_TOKEN"); v != "" {
		c.Token = v
	}
	if c.APIURL == "" {
		c.APIURL = DefaultAPIURL
	}
	c.APIURL = strings.TrimRight(c.APIURL, "/")
	return c, nil
}

func (c *Config) Save() error {
	p, err := Path()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	// The token grants shell access to the user's sites: owner-only.
	return os.WriteFile(p, append(data, '\n'), 0o600)
}
