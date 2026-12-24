package main

import (
	"testing"

	"github.com/barnuri/ghx/internal/config"
	"github.com/barnuri/ghx/internal/proxy"
)

func TestMatchProfileInsideTokenCommand(t *testing.T) {
	cfg := config.Config{Profiles: map[string]config.Profile{"work": {User: "me"}}}
	cwd := t.TempDir()
	t.Setenv(profileOverrideEnv, "work")
	t.Setenv(proxy.InTokenCommandEnv, "")
	if got := matchProfile(cfg, cwd); got.ProfileName != "work" {
		t.Fatalf("outside: got %+v", got)
	}
	t.Setenv(proxy.InTokenCommandEnv, "1")
	if got := matchProfile(cfg, cwd); got.Found() {
		t.Fatalf("inside: got %+v", got)
	}
}
