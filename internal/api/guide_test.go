package api

import (
	"context"
	"strings"
	"testing"
)

// The guide is a public page of the install, outside /api/v1: the token
// is not sent to it.
func TestGuide(t *testing.T) {
	c, srv := fixtureClient(t, "secret-token", "guide.ok")
	got, err := c.Guide(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "# Work with Trk\n") {
		t.Errorf("guide = %q", got)
	}
	r := srv.Requests()[0]
	if h := r.Header.Get("Authorization"); h != "" {
		t.Error("the token went with a public page's request")
	}
	if a := r.Header.Get("Accept"); a != "text/markdown" {
		t.Errorf("Accept = %q", a)
	}
}
