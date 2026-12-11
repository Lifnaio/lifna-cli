package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/spf13/cobra"
)

func newSitesCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sites",
		Short: "List your sites and their environments",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			client, err := authedClient()
			if err != nil {
				return err
			}
			sites, err := client.Sites()
			if err != nil {
				return err
			}
			if len(sites) == 0 {
				fmt.Println("No sites yet.")
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "SITE\tNAME\tENVIRONMENTS")
			for _, s := range sites {
				envs := ""
				for i, e := range s.Environments {
					if i > 0 {
						envs += ", "
					}
					envs += e.Slug
				}
				fmt.Fprintf(w, "%s\t%s\t%s\n", s.Slug, s.Name, envs)
			}
			return w.Flush()
		},
	}
}

func newEnvsCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "envs <site>",
		Aliases: []string{"environments"},
		Short:   "List a site's environments",
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := authedClient()
			if err != nil {
				return err
			}
			site, err := client.Site(args[0])
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
			fmt.Fprintln(w, "TARGET\tNAME\tBRANCH\tSTATUS\tURL")
			for _, e := range site.Environments {
				fmt.Fprintf(w, "%s.%s\t%s\t%s\t%s\t%s\n", site.Slug, e.Slug, e.Name, e.Branch, e.Status, e.URL)
			}
			if err := w.Flush(); err != nil {
				return err
			}
			if site.GitURL != "" {
				fmt.Printf("\nGit: %s\n", site.GitURL)
			}
			return nil
		},
	}
}
