package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

// guideJSON is the --json shape of guide.
type guideJSON struct {
	URL      string `json:"url"`
	Markdown string `json:"markdown"`
}

func newGuideCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "guide",
		Short: "Show Trk's guide for agents",
		Long: "Show Trk's guide for agents, as Markdown: how to connect, the everyday\n" +
			"tasks with their commands, what to ask a person first, and the limits.\n" +
			"It is the page Trk serves at /agents.md. No need to be signed in.",
		Example: "  trk guide\n" +
			"  trk guide | claude -p \"Follow this guide and list my overdue cards\"",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			host, err := a.host()
			if err != nil {
				return err
			}
			c, err := a.client(host, "")
			if err != nil {
				return err
			}
			md, err := c.Guide(cmd.Context())
			if err != nil {
				return err
			}
			if a.flags.json {
				return a.printJSON(guideJSON{URL: host + "/agents.md", Markdown: md})
			}
			_, err = fmt.Fprint(a.env.Stdout, md)
			return err
		},
	}
}
