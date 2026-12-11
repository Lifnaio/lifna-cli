// Package api is a small client for Lifna's /api/cli/v1 endpoints.
package api

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

var ErrUnauthorized = errors.New("not signed in, or your session expired: run `lifna login`")

type Client struct {
	BaseURL   string
	Token     string
	UserAgent string
	HTTP      *http.Client
}

func New(baseURL, token, userAgent string) *Client {
	return &Client{BaseURL: baseURL, Token: token, UserAgent: userAgent, HTTP: &http.Client{Timeout: 60 * time.Second}}
}

type Environment struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	Branch     string `json:"branch"`
	Status     string `json:"status"`
	URL        string `json:"url"`
	DeployMode string `json:"deploy_mode"`
}

type Site struct {
	Slug         string        `json:"slug"`
	Name         string        `json:"name"`
	GitURL       string        `json:"git_url"`
	Environments []Environment `json:"environments"`
}

type DeviceStart struct {
	DeviceCode              string `json:"device_code"`
	UserCode                string `json:"user_code"`
	VerificationURI         string `json:"verification_uri"`
	VerificationURIComplete string `json:"verification_uri_complete"`
	Interval                int    `json:"interval"`
	ExpiresIn               int    `json:"expires_in"`
}

type DeviceResult struct {
	Status    string `json:"status"`
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
}

type Me struct {
	User struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	} `json:"user"`
	Token struct {
		Name      string `json:"name"`
		ExpiresAt string `json:"expires_at"`
	} `json:"token"`
	MinVersion string `json:"min_version"`
}

type ShellTicket struct {
	WSURL     string `json:"ws_url"`
	Token     string `json:"token"`
	ExpiresAt string `json:"expires_at"`
	EnvName   string `json:"env_name"`
	SiteName  string `json:"site_name"`
}

type Version struct {
	API        string `json:"api"`
	MinVersion string `json:"min_version"`
}

func (c *Client) Version() (*Version, error) {
	var v Version
	return &v, c.do(http.MethodGet, "/api/cli/v1/version", nil, &v)
}

func (c *Client) StartDevice(clientName string) (*DeviceStart, error) {
	var d DeviceStart
	return &d, c.do(http.MethodPost, "/api/cli/v1/auth/device", map[string]string{"client_name": clientName}, &d)
}

// PollDevice returns the device status. Denied and expired codes come back as
// HTTP 410 with a status body, which is not an error here.
func (c *Client) PollDevice(deviceCode string) (*DeviceResult, error) {
	var r DeviceResult
	err := c.do(http.MethodPost, "/api/cli/v1/auth/token", map[string]string{"device_code": deviceCode}, &r)
	var he *HTTPError
	if errors.As(err, &he) && he.Status == http.StatusGone && r.Status != "" {
		return &r, nil
	}
	return &r, err
}

func (c *Client) Logout() error {
	return c.do(http.MethodDelete, "/api/cli/v1/auth/token", nil, nil)
}

func (c *Client) Me() (*Me, error) {
	var m Me
	return &m, c.do(http.MethodGet, "/api/cli/v1/me", nil, &m)
}

func (c *Client) Sites() ([]Site, error) {
	var r struct {
		Sites []Site `json:"sites"`
	}
	return r.Sites, c.do(http.MethodGet, "/api/cli/v1/sites", nil, &r)
}

func (c *Client) Site(slug string) (*Site, error) {
	var r struct {
		Site Site `json:"site"`
	}
	return &r.Site, c.do(http.MethodGet, "/api/cli/v1/sites/"+url.PathEscape(slug), nil, &r)
}

func (c *Client) StartShell(site, env string, command []string, tty bool) (*ShellTicket, error) {
	body := map[string]any{"tty": tty}
	if len(command) > 0 {
		body["command"] = command
	}
	var t ShellTicket
	path := fmt.Sprintf("/api/cli/v1/sites/%s/environments/%s/shell", url.PathEscape(site), url.PathEscape(env))
	return &t, c.do(http.MethodPost, path, body, &t)
}

// Download streams a DDEV pull endpoint (database or files) to w and returns
// the server's suggested filename.
func (c *Client) Download(site, env, kind string, w func(filename string) (io.WriteCloser, error)) (int64, error) {
	path := fmt.Sprintf("/api/ddev/v1/sites/%s/environments/%s/pull/%s", url.PathEscape(site), url.PathEscape(env), kind)
	req, err := c.request(http.MethodGet, path, nil)
	if err != nil {
		return 0, err
	}
	httpClient := *c.HTTP
	httpClient.Timeout = 0
	resp, err := httpClient.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return 0, decodeError(resp)
	}
	filename := ""
	if _, params, err := parseDisposition(resp.Header.Get("Content-Disposition")); err == nil {
		filename = params["filename"]
	}
	out, err := w(filename)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, resp.Body)
	closeErr := out.Close()
	if copyErr != nil {
		return n, copyErr
	}
	return n, closeErr
}

type HTTPError struct {
	Status  int
	Message string
}

func (e *HTTPError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return fmt.Sprintf("Lifna API returned HTTP %d", e.Status)
}

func (c *Client) request(method, path string, body any) (*http.Request, error) {
	var r io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		r = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, c.BaseURL+path, r)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.UserAgent)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	return req, nil
}

func (c *Client) do(method, path string, body, out any) error {
	req, err := c.request(method, path, body)
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return err
	}
	if out != nil && len(data) > 0 {
		_ = json.Unmarshal(data, out)
	}
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	if resp.StatusCode >= 300 {
		return errorFromBody(resp.StatusCode, data)
	}
	return nil
}

func decodeError(resp *http.Response) error {
	if resp.StatusCode == http.StatusUnauthorized {
		return ErrUnauthorized
	}
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	return errorFromBody(resp.StatusCode, data)
}

func errorFromBody(status int, data []byte) error {
	var e struct {
		Error   string `json:"error"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(data, &e)
	msg := e.Error
	if msg == "" {
		msg = e.Message
	}
	switch {
	case msg != "":
	case status == http.StatusForbidden:
		msg = "you don't have permission to do that on this site"
	case status == http.StatusNotFound:
		msg = "site or environment not found"
	}
	return &HTTPError{Status: status, Message: msg}
}
