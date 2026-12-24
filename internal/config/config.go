package config

import (
	"errors"
	"fmt"
	"os"
	"path"

	"go.yaml.in/yaml/v3"
)

type Config struct {
	ManageGh           bool               `yaml:"manage_gh"`
	DisableUpdates     bool               `yaml:"disable_updates"`
	Default            string             `yaml:"default"`
	Profiles           map[string]Profile `yaml:"profiles"`
	Dirs               map[string]string  `yaml:"dirs"`
	SSHHosts           map[string]string  `yaml:"ssh_hosts"`
	Orgs               map[string]string  `yaml:"orgs"`
	RemoteUser         bool               `yaml:"remote_user"`
	Name               string             `yaml:"name"`
	Email              string             `yaml:"email"`
	GitIdentity        string             `yaml:"git_identity"`
	IdentityFromGithub bool               `yaml:"identity_from_github"`
}

// Load returns an empty Config when the file does not exist, so ghx acts as plain gh.
func Load(path string) (Config, error) {
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("read config %s: %w", path, err)
	}
	return Parse(content)
}

func Parse(content []byte) (Config, error) {
	var parsed Config
	if err := yaml.Unmarshal(content, &parsed); err != nil {
		return Config{}, fmt.Errorf("parse config: %w", err)
	}
	if err := parsed.validate(); err != nil {
		return Config{}, err
	}
	return parsed, nil
}

func (cfg Config) validate() error {
	for name, profile := range cfg.Profiles {
		if profile.User == "" {
			return fmt.Errorf("profile %q: user is required", name)
		}
		if profile.TokenCommand != nil && (len(profile.TokenCommand) == 0 || profile.TokenCommand[0] == "") {
			return fmt.Errorf("profile %q: token_command must start with a program", name)
		}
		if !validIdentityMode(profile.GitIdentity) {
			return fmt.Errorf("profile %q: git_identity must be %q or %q, got %q", name, IdentityOnce, IdentityAlways, profile.GitIdentity)
		}
	}
	if !validIdentityMode(cfg.GitIdentity) {
		return fmt.Errorf("git_identity must be %q or %q, got %q", IdentityOnce, IdentityAlways, cfg.GitIdentity)
	}
	for dir, profileName := range cfg.Dirs {
		if _, ok := cfg.Profiles[profileName]; !ok {
			return fmt.Errorf("dir %q: unknown profile %q", dir, profileName)
		}
	}
	for host, profileName := range cfg.SSHHosts {
		if _, ok := cfg.Profiles[profileName]; !ok {
			return fmt.Errorf("ssh host %q: unknown profile %q", host, profileName)
		}
	}
	for org, profileName := range cfg.Orgs {
		if _, err := path.Match(org, ""); err != nil {
			return fmt.Errorf("org %q: invalid pattern: %w", org, err)
		}
		if _, ok := cfg.Profiles[profileName]; !ok {
			return fmt.Errorf("org %q: unknown profile %q", org, profileName)
		}
	}
	if _, ok := cfg.Profiles[cfg.Default]; cfg.Default != "" && !ok {
		return fmt.Errorf("default: unknown profile %q", cfg.Default)
	}
	return nil
}
