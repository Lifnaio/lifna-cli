package cmd

import (
	"errors"
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
)

func newGitCmd() *cobra.Command {
	g := &cobra.Command{Use: "git", Short: "Work with a site's code repository"}
	g.AddCommand(&cobra.Command{
		Use:   "clone <site> [directory]",
		Short: "Clone a site's repository",
		Long: `Clone a site's repository with your own git credentials.

Sites imported from GitHub clone from GitHub. Lifna never hands out its own
copy of your GitHub token.`,
		Args: cobra.RangeArgs(1, 2),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := authedClient()
			if err != nil {
				return err
			}
			site, err := client.Site(args[0])
			if err != nil {
				return err
			}
			if site.GitURL == "" {
				return errors.New("this site isn't connected to a GitHub repository yet; connect one from the site's settings in Lifna")
			}
			dir := site.Slug
			if len(args) == 2 {
				dir = args[1]
			}
			fmt.Fprintf(os.Stderr, "Cloning %s into %s\n", site.GitURL, dir)
			git := exec.Command("git", "clone", "--", site.GitURL, dir)
			git.Stdin, git.Stdout, git.Stderr = os.Stdin, os.Stdout, os.Stderr
			if err := git.Run(); err != nil {
				var ee *exec.ExitError
				if errors.As(err, &ee) {
					return exitError{code: ee.ExitCode()}
				}
				return err
			}
			return nil
		},
	})
	return g
}
