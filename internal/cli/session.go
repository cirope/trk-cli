package cli

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/cirope/trk-cli/internal/api"
	"github.com/cirope/trk-cli/internal/auth"
	"github.com/spf13/cobra"
)

// whoamiJSON is the --json shape of login and whoami.
type whoamiJSON struct {
	User         api.User         `json:"user"`
	Organization api.Organization `json:"organization"`
	Host         string           `json:"host"`
	Session      sessionJSON      `json:"session"`
}

type sessionJSON struct {
	Name      string    `json:"name"`
	ExpiresAt time.Time `json:"expires_at"`
	// Access is full or read; left out by a Trk that does not say.
	Access api.Access `json:"access,omitzero"`
}

func toWhoamiJSON(host string, me *api.Me) whoamiJSON {
	return whoamiJSON{
		User: me.User, Organization: me.Organization, Host: host,
		Session: sessionJSON{Name: me.Session.Name, ExpiresAt: me.Session.ExpiresAt.UTC(), Access: me.Session.Access},
	}
}

func newLoginCmd(a *app) *cobra.Command {
	var noBrowser, readOnly bool
	cmd := &cobra.Command{
		Use:   "login",
		Short: "Sign this machine in, by approving in the browser",
		Long: "Sign this machine in to Trk. trk shows a page to open (and opens it when\n" +
			"it can) to approve trk on this computer, picking the organization if you\n" +
			"have several; sign in to Trk there first if you need to.\n" +
			"No password or token is typed. Signing in again replaces the session.\n\n" +
			"--read-only asks for a session that can read and never change anything:\n" +
			"safer to hand to an agent. Without it, you choose in the browser. To\n" +
			"change what a session can do, sign in again.",
		Example: "  trk login\n" +
			"  trk login --read-only                  # it can never change anything\n" +
			"  trk login --no-browser                 # over SSH or in a container\n" +
			"  trk login --host https://trk.example.com",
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
			store, err := a.tokens()
			if err != nil {
				return err
			}
			name, err := a.env.Hostname()
			if err != nil || name == "" {
				name = "unknown"
			}

			var access api.Access
			if readOnly {
				access = api.AccessRead
			}
			grant, err := auth.Login(cmd.Context(), c, name, access, func(dc *api.DeviceCode) {
				fmt.Fprintf(a.env.Stderr, "Approve trk on this computer:\n  %s\n\n", dc.VerificationURIComplete)
				fmt.Fprintf(a.env.Stderr, "Check that the page shows the code %s.\n", dc.UserCode)
				if !noBrowser {
					_ = a.env.OpenBrowser(dc.VerificationURIComplete)
				}
				a.progress("Waiting for approval...")
			})
			if err != nil {
				a.progress("\n")
				return fmt.Errorf("signing in: %w", err)
			}
			a.progress(" done.\n")

			c, err = a.client(host, grant.AccessToken)
			if err != nil {
				return err
			}
			if readOnly {
				if err := checkReadOnly(cmd.Context(), c, host); err != nil {
					return err
				}
			}
			if err := store.Set(host, grant.AccessToken); err != nil {
				return fmt.Errorf("keeping the session: %w", err)
			}
			if a.flags.host != "" {
				cfg, err := auth.LoadConfig(a.configPath())
				if err == nil && cfg.Host != host {
					cfg.Host = host
					err = cfg.Save(a.configPath())
				}
				if err != nil {
					return fmt.Errorf("saving %s as the default host: %w", host, err)
				}
			}

			me, err := c.Me(cmd.Context())
			if err != nil {
				return err
			}
			if a.flags.json {
				return a.printJSON(toWhoamiJSON(host, me))
			}
			only := ""
			if me.Session.Access == api.AccessRead {
				only = ", read only"
			}
			a.result("Signed in as %s (%s)%s.\n", me.User.Name, me.Organization.Name, only)
			return nil
		},
	}
	cmd.Flags().BoolVar(&noBrowser, "no-browser", false, "never open a browser; only print the page")
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "ask for a session that can only read")
	return cmd
}

// checkReadOnly makes sure the new session only reads, before it is kept:
// a Trk older than read-only sessions ignores what was asked and gives
// one that can make changes. That one is ended.
func checkReadOnly(ctx context.Context, c *api.Client, host string) error {
	me, err := c.Me(ctx)
	if err == nil && me.Session.Access == api.AccessRead {
		return nil
	}
	if err == nil {
		err = refusedError{fmt.Errorf("%s cannot sign in read only, so nothing was kept; run trk login for a session that can make changes", host)}
	}
	if rerr := c.RevokeSession(ctx); rerr != nil {
		err = fmt.Errorf("%w (the new session was not revoked: %w)", err, rerr)
	}
	return err
}

func newWhoamiCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "whoami",
		Short: "Show who you are signed in as, where, and until when",
		Long: "Show who you are signed in as, where, and until when. It says so when the\n" +
			"session can only read.",
		Example: "  trk whoami\n" +
			"  trk whoami --json",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			host, c, err := a.signedIn()
			if err != nil {
				return err
			}
			me, err := c.Me(cmd.Context())
			if err != nil {
				return err
			}
			if a.flags.json {
				return a.printJSON(toWhoamiJSON(host, me))
			}
			exp := me.Session.ExpiresAt.Local()
			a.result("%s <%s>\n", me.User.Name, me.User.Email)
			a.result("Organization:     %s\n", me.Organization.Name)
			a.result("Host:             %s\n", host)
			if me.Session.Access == api.AccessRead {
				a.result("Access:           read only\n")
			}
			a.result("Session expires:  %s (%s)\n", exp.Format("Jan 2, 2006 15:04 MST"), relative(exp, a.env.Now()))
			return nil
		},
	}
}

func newLogoutCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "logout",
		Short: "Revoke this machine's session and forget it",
		Long: "Revoke the session on the server, then forget it here. When the server\n" +
			"cannot be reached the session is still forgotten here, and trk says so.",
		Example: "  trk logout\n" +
			"  trk logout --host https://trk.example.com",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			host, err := a.host()
			if err != nil {
				return err
			}
			tok, fromEnv, err := a.token(host)
			var ns notSignedIn
			if errors.As(err, &ns) {
				if a.flags.json {
					return a.printJSON(map[string]any{"host": host, "revoked": false, "signed_in": false})
				}
				a.result("Not signed in to %s.\n", host)
				return nil
			}
			if err != nil {
				return err
			}
			c, err := a.client(host, tok)
			if err != nil {
				return err
			}

			revoked := true
			if err := c.RevokeSession(cmd.Context()); err != nil {
				var apiErr *api.Error
				switch {
				case errors.Is(err, api.ErrUnauthorized):
					// Already expired or revoked: nothing left to revoke. A
					// lapsed single sign-on does not stop a revocation.
				case errors.As(err, &apiErr):
					revoked = false
					fmt.Fprintf(a.env.Stderr, "trk: the server did not revoke the session (%s); revoke it in Trk's account settings.\n", apiErr.Message)
				default:
					revoked = false
					fmt.Fprintf(a.env.Stderr, "trk: could not reach %s to revoke the session; revoke it in Trk's account settings.\n", host)
				}
			}
			if fromEnv {
				fmt.Fprintln(a.env.Stderr, "The token comes from TRK_TOKEN; unset it to stop using it.")
			} else {
				store, err := a.tokens()
				if err != nil {
					return err
				}
				if err := store.Delete(host); err != nil {
					return err
				}
			}
			if a.flags.json {
				return a.printJSON(map[string]any{"host": host, "revoked": revoked, "signed_in": false})
			}
			a.result("Signed out of %s.\n", host)
			return nil
		},
	}
}

// relative says how far t is from now, for people: "in 3 days", "2 hours ago".
func relative(t, now time.Time) string {
	d := t.Sub(now)
	future := d >= 0
	if !future {
		d = -d
	}
	var s string
	switch {
	case d < time.Minute:
		return "now"
	case d < time.Hour:
		s = plural(int(d/time.Minute), "minute")
	case d < 48*time.Hour:
		s = plural(int(d/time.Hour), "hour")
	default:
		s = plural(int(d/(24*time.Hour)), "day")
	}
	if future {
		return "in " + s
	}
	return s + " ago"
}

func plural(n int, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}
