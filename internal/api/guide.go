package api

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

// Guide returns the install's guide for agents, as Markdown, in English.
// It is a public page outside /api/v1, asked for without the token.
func (c *Client) Guide(ctx context.Context) (string, error) {
	public := *c
	public.o.Token = ""
	base := *c.base
	base.Path = strings.TrimSuffix(base.Path, "/api/v1")
	public.base = &base

	data, err := public.send(ctx, http.MethodGet, "/agents.md", url.Values{"lang": {"en"}}, nil, "text/markdown")
	if err != nil {
		return "", fmt.Errorf("getting the guide: %w", err)
	}
	return string(data), nil
}
