package cmd

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"
)

func newDBCmd() *cobra.Command {
	db := &cobra.Command{Use: "db", Short: "Work with an environment's database"}
	db.AddCommand(newPullCmd("database", "Download a database dump", "acme.main -o acme.sql.gz"))
	return db
}

func newFilesCmd() *cobra.Command {
	files := &cobra.Command{Use: "files", Short: "Work with an environment's public files"}
	files.AddCommand(newPullCmd("files", "Download an archive of public files", "acme.main"))
	return files
}

func newPullCmd(kind, short, example string) *cobra.Command {
	var output string
	c := &cobra.Command{
		Use:     "pull <site>.<env>",
		Short:   short,
		Example: "  lifna " + map[string]string{"database": "db", "files": "files"}[kind] + " pull " + example,
		Args:    cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := authedClient()
			if err != nil {
				return err
			}
			site, env, err := parseTarget(client, args[0])
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "Preparing %s export of %s.%s...\n", kind, site, env)

			var written string
			n, err := client.Download(site, env, kind, func(suggested string) (io.WriteCloser, error) {
				if output == "-" {
					written = "stdout"
					return nopCloser{os.Stdout}, nil
				}
				name := output
				if name == "" {
					// Never trust a server path: keep only the base name.
					name = filepath.Base(filepath.Clean("/" + suggested))
					if name == "/" || name == "." || name == "" {
						name = fmt.Sprintf("%s-%s-%s", site, env, kind)
					}
				}
				written = name
				return os.OpenFile(name, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
			})
			if err != nil {
				return err
			}
			fmt.Fprintf(os.Stderr, "Saved %s (%s).\n", written, humanBytes(n))
			return nil
		},
	}
	c.Flags().StringVarP(&output, "output", "o", "", "file to write (default: name from Lifna; - for stdout)")
	return c
}

type nopCloser struct{ io.Writer }

func (nopCloser) Close() error { return nil }

func humanBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(n)/float64(div), "KMGTPE"[exp])
}
