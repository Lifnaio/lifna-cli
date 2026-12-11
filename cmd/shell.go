package cmd

import (
	"fmt"
	"os"

	"github.com/Lifnaio/lifna-cli/internal/remote"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func newShellCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "shell <site>.<env>",
		Aliases: []string{"ssh"},
		Short:   "Open an interactive shell in an environment",
		Example: "  lifna shell acme.main",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if !term.IsTerminal(int(os.Stdin.Fd())) {
				return fmt.Errorf("lifna shell needs a terminal; to run a command use `lifna exec %s -- <command>`", args[0])
			}
			return runRemote(args[0], nil, true)
		},
	}
}

func newDrushCmd() *cobra.Command {
	var tty, noTTY bool
	c := &cobra.Command{
		Use:   "drush <site>.<env> [drush arguments...]",
		Short: "Run Drush in an environment",
		Example: `  lifna drush acme.main status
  lifna drush acme.main cr
  lifna drush acme.main sql-dump > acme.sql`,
		Args:               cobra.MinimumNArgs(1),
		DisableFlagParsing: false,
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRemote(args[0], append([]string{"drush"}, args[1:]...), wantTTY(tty, noTTY))
		},
	}
	addTTYFlags(c, &tty, &noTTY)
	c.Flags().SetInterspersed(false)
	return c
}

func newExecCmd() *cobra.Command {
	var tty, noTTY bool
	c := &cobra.Command{
		Use:   "exec <site>.<env> -- <command> [args...]",
		Short: "Run a command in an environment",
		Example: `  lifna exec acme.main -- ls web/sites/default
  lifna exec acme.main -- php -v`,
		Args: cobra.MinimumNArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			return runRemote(args[0], args[1:], wantTTY(tty, noTTY))
		},
	}
	addTTYFlags(c, &tty, &noTTY)
	c.Flags().SetInterspersed(false)
	return c
}

func addTTYFlags(c *cobra.Command, tty, noTTY *bool) {
	c.Flags().BoolVarP(tty, "tty", "t", false, "force an interactive terminal")
	c.Flags().BoolVarP(noTTY, "no-tty", "T", false, "never allocate a terminal (byte-exact output for pipes)")
}

// Interactive only when both ends are a terminal, so redirects and pipes get
// clean, separate stdout and stderr.
func wantTTY(force, never bool) bool {
	if never {
		return false
	}
	if force {
		return true
	}
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func runRemote(target string, command []string, tty bool) error {
	client, err := authedClient()
	if err != nil {
		return err
	}
	site, env, err := parseTarget(client, target)
	if err != nil {
		return err
	}
	ticket, err := client.StartShell(site, env, command, tty)
	if err != nil {
		return err
	}

	var code int
	if tty {
		code, err = remote.Interactive(ticket.WSURL, ticket.Token, userAgent())
	} else {
		var stdin *os.File
		if !term.IsTerminal(int(os.Stdin.Fd())) {
			stdin = os.Stdin
		}
		if stdin != nil {
			code, err = remote.Piped(ticket.WSURL, ticket.Token, userAgent(), stdin, os.Stdout, os.Stderr)
		} else {
			code, err = remote.Piped(ticket.WSURL, ticket.Token, userAgent(), nil, os.Stdout, os.Stderr)
		}
	}
	if err != nil {
		return err
	}
	if code != 0 {
		return exitError{code: code}
	}
	return nil
}
