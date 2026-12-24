package proxy

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/barnuri/ghx/internal/config"
)

const standInArg = "stand-in-token-command"

// TestMain lets the test binary stand in for a token command, so the tests need no other program.
func TestMain(m *testing.M) {
	if len(os.Args) == 3 && os.Args[1] == standInArg {
		os.Exit(standIn(os.Args[2]))
	}
	os.Exit(m.Run())
}

func standIn(mode string) int {
	switch mode {
	case "print":
		fmt.Println(" secret ")
	case "fail":
		fmt.Println("secret")
		fmt.Fprintln(os.Stderr, "vault is locked")
		return 1
	case "print marker":
		fmt.Println(os.Getenv(InTokenCommandEnv))
	}
	return 0
}

func standInCommand(mode string) []string {
	return []string{os.Args[0], standInArg, mode}
}

func TestNeedsToken(t *testing.T) {
	cases := map[string]struct {
		args []string
		want bool
	}{
		"no args":             {nil, true},
		"pr list":             {[]string{"pr", "list"}, true},
		"auth status":         {[]string{"auth", "status"}, false},
		"auth login":          {[]string{"auth", "login"}, false},
		"auth alone":          {[]string{"auth"}, false},
		"auth git-credential": {[]string{"auth", "git-credential", "get"}, true},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			if got := NeedsToken(tc.args); got != tc.want {
				t.Fatalf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFetchTokenFromCommand(t *testing.T) {
	cases := map[string]struct {
		mode string
		want string
	}{
		"trims the output":      {"print", "secret"},
		"marks the environment": {"print marker", "1"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			t.Setenv(InTokenCommandEnv, "")
			got, err := FetchToken("unused-gh", config.Profile{User: "me", TokenCommand: standInCommand(tc.mode)})
			if err != nil || got != tc.want {
				t.Fatalf("got %q, %v, want %q", got, err, tc.want)
			}
		})
	}
}

func TestFetchTokenFromCommandError(t *testing.T) {
	cases := map[string]struct {
		command []string
		want    string
	}{
		"command fails":   {standInCommand("fail"), "vault is locked"},
		"empty output":    {standInCommand("print nothing"), "it printed nothing"},
		"missing program": {[]string{"ghx-missing-program"}, "ghx-missing-program"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := FetchToken("unused-gh", config.Profile{User: "me", Host: "ghe.example.com", TokenCommand: tc.command})
			if err == nil {
				t.Fatal("expected error")
			}
			for _, want := range []string{"user me on ghe.example.com", tc.want} {
				if !strings.Contains(err.Error(), want) {
					t.Fatalf("got %q, want %q in it", err, want)
				}
			}
			if strings.Contains(err.Error(), "secret") {
				t.Fatalf("stdout in error: %q", err)
			}
		})
	}
}

func TestWithProfileReplacesExistingToken(t *testing.T) {
	env := WithProfile([]string{"PATH=/bin", "GH_TOKEN=old"}, config.Profile{User: "me"}, "new")
	if !slices.Equal(env, []string{"PATH=/bin", "GH_TOKEN=new"}) {
		t.Fatalf("got %v", env)
	}
}

func TestWithProfileEnterpriseHost(t *testing.T) {
	env := WithProfile([]string{"GH_HOST=other"}, config.Profile{User: "me", Host: "ghe.example.com"}, "tok")
	if !slices.Equal(env, []string{"GH_ENTERPRISE_TOKEN=tok", "GH_HOST=ghe.example.com"}) {
		t.Fatalf("got %v", env)
	}
}

func TestHasExplicitToken(t *testing.T) {
	if HasExplicitToken([]string{"GH_TOKEN="}) || !HasExplicitToken([]string{"GH_ENTERPRISE_TOKEN=x"}) {
		t.Fatal("unexpected explicit token detection")
	}
}
