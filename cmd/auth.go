package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"time"

	"github.com/Lifnaio/lifna-cli/internal/api"
	"github.com/spf13/cobra"
)

func newLoginCmd() *cobra.Command {
	var noBrowser bool
	c := &cobra.Command{
		Use:   "login",
		Short: "Sign this computer in to Lifna",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			client := api.New(cfg.APIURL, "", userAgent())
			if v, err := client.Version(); err == nil {
				warnIfOutdated(v.MinVersion)
			}

			host, _ := os.Hostname()
			if host == "" {
				host = runtime.GOOS
			}
			start, err := client.StartDevice(host)
			if err != nil {
				return fmt.Errorf("starting sign-in: %w", err)
			}

			fmt.Printf("Your sign-in code is %s\n", start.UserCode)
			fmt.Printf("Approve it at %s\n", start.VerificationURIComplete)
			if !noBrowser && openBrowser(start.VerificationURIComplete) == nil {
				fmt.Println("(opened in your browser)")
			}
			fmt.Println("Waiting for approval...")

			interval := time.Duration(max(start.Interval, 1)) * time.Second
			deadline := time.Now().Add(time.Duration(start.ExpiresIn) * time.Second)
			for time.Now().Before(deadline) {
				time.Sleep(interval)
				res, err := client.PollDevice(start.DeviceCode)
				if err != nil {
					var he *api.HTTPError
					if errors.As(err, &he) && he.Status == 429 {
						interval += time.Second
						continue
					}
					return err
				}
				switch res.Status {
				case "pending":
					continue
				case "denied":
					return errors.New("sign-in was denied in the browser")
				case "expired":
					return errors.New("sign-in code expired; run `lifna login` again")
				case "approved":
					cfg.Token = res.Token
					if err := cfg.Save(); err != nil {
						return fmt.Errorf("saving token: %w", err)
					}
					me, err := api.New(cfg.APIURL, cfg.Token, userAgent()).Me()
					if err == nil {
						fmt.Printf("Signed in as %s.\n", me.User.Email)
					} else {
						fmt.Println("Signed in.")
					}
					return nil
				}
			}
			return errors.New("sign-in code expired; run `lifna login` again")
		},
	}
	c.Flags().BoolVar(&noBrowser, "no-browser", false, "print the approval link without opening a browser")
	return c
}

func newLogoutCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Sign this computer out and revoke its token",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := loadConfig()
			if err != nil {
				return err
			}
			if cfg.Token == "" {
				fmt.Println("Not signed in.")
				return nil
			}
			if err := api.New(cfg.APIURL, cfg.Token, userAgent()).Logout(); err != nil && !errors.Is(err, api.ErrUnauthorized) {
				fmt.Fprintf(os.Stderr, "Could not revoke the token on Lifna (%v); removing it locally anyway.\n", err)
			}
			cfg.Token = ""
			if err := cfg.Save(); err != nil {
				return err
			}
			fmt.Println("Signed out.")
			return nil
		},
	}
}

func newWhoamiCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show who this computer is signed in as",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := authedClient()
			if err != nil {
				return err
			}
			me, err := client.Me()
			if err != nil {
				return err
			}
			warnIfOutdated(me.MinVersion)
			fmt.Printf("%s <%s>\n", me.User.Name, me.User.Email)
			if me.Token.ExpiresAt != "" {
				if t, err := time.Parse(time.RFC3339, me.Token.ExpiresAt); err == nil {
					fmt.Printf("Signed in until %s (%s)\n", t.Local().Format("2 Jan 2006"), client.BaseURL)
				}
			}
			return nil
		},
	}
}

func openBrowser(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Start()
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	default:
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
			return errors.New("no display")
		}
		return exec.Command("xdg-open", url).Start()
	}
}
