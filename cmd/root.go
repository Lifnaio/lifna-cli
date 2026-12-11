// Package cmd defines the lifna command tree.
package cmd

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/Lifnaio/lifna-cli/internal/api"
	"github.com/Lifnaio/lifna-cli/internal/config"
	"github.com/spf13/cobra"
)

// Set by GoReleaser via -ldflags.
var (
	version = "dev"
	commit  = "none"
)

var apiURLFlag string

// exitError carries a remote command's exit code without printing anything.
type exitError struct{ code int }

func (e exitError) Error() string { return fmt.Sprintf("exit status %d", e.code) }

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:   "lifna",
		Short: "Work with your Lifna Drupal sites from the terminal",
		Long: `Work with your Lifna Drupal sites from the terminal.

Environments are addressed as <site>.<environment>, for example acme.main.
Start with "lifna login", then "lifna sites".`,
		SilenceUsage:  true,
		SilenceErrors: true,
		Version:       version,
	}
	root.SetVersionTemplate("lifna {{.Version}} (" + commit + ")\n")
	root.PersistentFlags().StringVar(&apiURLFlag, "api", "", "Lifna URL (default "+config.DefaultAPIURL+", or $LIFNA_API_URL)")
	_ = root.PersistentFlags().MarkHidden("api")

	root.AddCommand(
		newLoginCmd(), newLogoutCmd(), newWhoamiCmd(),
		newSitesCmd(), newEnvsCmd(),
		newShellCmd(), newDrushCmd(), newExecCmd(),
		newDBCmd(), newFilesCmd(), newGitCmd(),
	)
	return root
}

func Execute() int {
	err := newRoot().Execute()
	if err == nil {
		return 0
	}
	var ee exitError
	if errors.As(err, &ee) {
		return ee.code
	}
	fmt.Fprintln(os.Stderr, "lifna: "+err.Error())
	return 1
}

func userAgent() string { return "lifna-cli/" + version }

func loadConfig() (*config.Config, error) {
	cfg, err := config.Load()
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}
	if apiURLFlag != "" {
		cfg.APIURL = strings.TrimRight(apiURLFlag, "/")
	}
	return cfg, nil
}

func authedClient() (*api.Client, error) {
	cfg, err := loadConfig()
	if err != nil {
		return nil, err
	}
	if cfg.Token == "" {
		return nil, api.ErrUnauthorized
	}
	return api.New(cfg.APIURL, cfg.Token, userAgent()), nil
}

// parseTarget splits "site.env". The site slug is everything before the last
// dot so environment slugs stay unambiguous.
func parseTarget(client *api.Client, target string) (string, string, error) {
	i := strings.LastIndex(target, ".")
	if i > 0 && i < len(target)-1 {
		return target[:i], target[i+1:], nil
	}
	site := strings.TrimSuffix(target, ".")
	msg := fmt.Sprintf("specify an environment as %s.<environment>", site)
	if s, err := client.Site(site); err == nil && len(s.Environments) > 0 {
		names := make([]string, 0, len(s.Environments))
		for _, e := range s.Environments {
			names = append(names, site+"."+e.Slug)
		}
		msg += ", one of: " + strings.Join(names, ", ")
	}
	return "", "", errors.New(msg)
}

func warnIfOutdated(minVersion string) {
	if version == "dev" || minVersion == "" || !versionLess(version, minVersion) {
		return
	}
	fmt.Fprintf(os.Stderr, "Warning: lifna %s is older than the minimum supported %s. Update with `brew upgrade lifna` or re-run the install script.\n", version, minVersion)
}

func versionLess(a, b string) bool {
	pa, pb := versionParts(a), versionParts(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] < pb[i]
		}
	}
	return false
}

func versionParts(v string) [3]int {
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	var out [3]int
	for i, p := range strings.SplitN(v, ".", 3) {
		fmt.Sscanf(p, "%d", &out[i])
	}
	return out
}
