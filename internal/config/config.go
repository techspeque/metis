// Package config handles loading and validating the .metis/project.yaml configuration.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config represents the full .metis/project.yaml configuration.
type Config struct {
	Version         int              `yaml:"version" json:"version"`
	Project         ProjectConfig    `yaml:"project" json:"project"`
	Agents          map[string]Agent `yaml:"agents" json:"agents"`
	Routing         RoutingConfig    `yaml:"routing" json:"routing"`
	HotPaths        []string         `yaml:"hot_paths,omitempty" json:"hot_paths,omitempty"`
	AccuracyRules   []string         `yaml:"accuracy_rules,omitempty" json:"accuracy_rules,omitempty"`
	NonGoals        []string         `yaml:"non_goals,omitempty" json:"non_goals,omitempty"`
	Testing         []string         `yaml:"testing,omitempty" json:"testing,omitempty"`
	Conventions     []string         `yaml:"conventions,omitempty" json:"conventions,omitempty"`
	ReviewChecklist []string         `yaml:"review_checklist,omitempty" json:"review_checklist,omitempty"`
	Commands        CommandsConfig   `yaml:"commands" json:"commands"`
	Commits         CommitsConfig    `yaml:"commits" json:"commits"`
	Paths           PathsConfig      `yaml:"paths" json:"paths"`
	Review          ReviewConfig     `yaml:"review,omitempty" json:"review,omitempty"`
	Auto            AutoConfig       `yaml:"auto,omitempty" json:"auto,omitempty"`
}

// ProjectConfig holds project-level settings.
type ProjectConfig struct {
	Name              string           `yaml:"name" json:"name"`
	IntegrationBranch string           `yaml:"integration_branch" json:"integration_branch"`
	ReleaseBranch     string           `yaml:"release_branch" json:"release_branch"`
	Overview          string           `yaml:"overview,omitempty" json:"overview,omitempty"`
	Technology        TechnologyConfig `yaml:"technology,omitempty" json:"technology,omitempty"`
}

// TechnologyConfig holds informational technology details.
type TechnologyConfig struct {
	Language    string `yaml:"language,omitempty" json:"language,omitempty"`
	BuildSystem string `yaml:"build_system,omitempty" json:"build_system,omitempty"`
	TestRunner  string `yaml:"test_runner,omitempty" json:"test_runner,omitempty"`
	Linter      string `yaml:"linter,omitempty" json:"linter,omitempty"`
}

// Agent describes one configured agent identity.
type Agent struct {
	Surface string `yaml:"surface" json:"surface"`
	Model   string `yaml:"model" json:"model"`
	Label   string `yaml:"label" json:"label"`
	// Launch is the argv that starts one headless session of this agent
	// ({prompt}, {prompt_file}, {model} and {slice} are substituted; no
	// shell). Unset means the built-in default for the surface, if any.
	Launch []string `yaml:"launch,omitempty" json:"launch,omitempty"`
	// RateLimit says how a session of this agent that failed on a usage
	// or rate limit is told from any other failure. Each unset key takes
	// the built-in default for the surface, if any.
	RateLimit *RateLimit `yaml:"rate_limit,omitempty" json:"rate_limit,omitempty"`
	// Remote says the launcher runs the agent in another checkout (on
	// another machine): the branch is pushed to origin before the session
	// and fetched, fast-forward only, after it.
	Remote bool `yaml:"remote,omitempty" json:"remote,omitempty"`
	// TransientExitCodes are the launcher's exit codes that mean "try
	// again later" and not "the agent failed": metis auto waits and runs
	// the session again, as it does for a rate limit.
	TransientExitCodes []int `yaml:"transient_exit_codes,omitempty" json:"transient_exit_codes,omitempty"`
}

// Transient reports whether an exit code is one of TransientExitCodes.
func (a *Agent) Transient(exitCode int) bool {
	for _, code := range a.TransientExitCodes {
		if code == exitCode {
			return true
		}
	}
	return false
}

// RateLimit recognises a session stopped by the agent's usage or rate
// limit: metis auto waits and runs it again instead of counting a failure.
type RateLimit struct {
	// ExitCodes are the agent's exit codes that mean limited.
	ExitCodes []int `yaml:"exit_codes,omitempty" json:"exit_codes,omitempty"`
	// Patterns are case-insensitive regular expressions; one matching the
	// end of the session log means limited.
	Patterns []string `yaml:"patterns,omitempty" json:"patterns,omitempty"`
	// ResetPattern is a case-insensitive regular expression whose first
	// non-empty capture group is when the limit resets: a clock time, a
	// duration, or a timestamp.
	ResetPattern string `yaml:"reset_pattern,omitempty" json:"reset_pattern,omitempty"`
}

// RoutingConfig determines which agents handle which risk levels.
type RoleRoutes struct {
	Planner  string `yaml:"planner,omitempty" json:"planner,omitempty"`
	Briefer  string `yaml:"briefer,omitempty" json:"briefer,omitempty"`
	Coder    string `yaml:"coder,omitempty" json:"coder,omitempty"`
	Reviewer string `yaml:"reviewer,omitempty" json:"reviewer,omitempty"`
}

type RoutingConfig struct {
	Roles  RoleRoutes            `yaml:"roles,omitempty" json:"roles,omitempty"`
	ByRisk map[string]RoleRoutes `yaml:"by_risk,omitempty" json:"by_risk,omitempty"`
	High   []string              `yaml:"high,omitempty" json:"high,omitempty"`
	Medium []string              `yaml:"medium,omitempty" json:"medium,omitempty"`
	Low    []string              `yaml:"low,omitempty" json:"low,omitempty"`
	Review string                `yaml:"review" json:"review"`
}

// CommandsConfig holds the technology-specific commands Metis wraps.
type CommandsConfig struct {
	Verify     string `yaml:"verify" json:"verify"`
	EnvCheck   string `yaml:"env_check,omitempty" json:"env_check,omitempty"`
	Interfaces string `yaml:"interfaces,omitempty" json:"interfaces,omitempty"`
	// Toolchain is the shell line an agent runs before any project command
	// it types itself (a test, a type check, a script), so the command
	// finds the project's pinned tools — a version manager's select, a
	// virtualenv's activate. The handoff prompts carry it; the configured
	// commands above select their own toolchain and do not use it.
	Toolchain string `yaml:"toolchain,omitempty" json:"toolchain,omitempty"`
	// Shell is the interpreter the commands run under, as a command line
	// prefix ("pwsh -NoProfile -Command"). Unset means sh -c, or on
	// Windows the bash Git installs when present and cmd /C otherwise.
	Shell string `yaml:"shell,omitempty" json:"shell,omitempty"`
	// TimeoutSeconds bounds each configured command; 0 means the runner
	// default (10 minutes).
	TimeoutSeconds int `yaml:"timeout_seconds,omitempty" json:"timeout_seconds,omitempty"`
	// VerifyCache reuses a green verify of the same working-tree content;
	// unset means on. Set false when the verify command's outcome depends
	// on more than the tree and the env check.
	VerifyCache *bool `yaml:"verify_cache,omitempty" json:"verify_cache,omitempty"`
	// VerifyScopes splits verify by the paths each part covers: a scope
	// whose paths' content already passed with its command is reused, a
	// changed scope runs its own command, and a change outside every scope
	// runs the whole verify. Unset means verify is one command.
	VerifyScopes []VerifyScope `yaml:"verify_scopes,omitempty" json:"verify_scopes,omitempty"`
}

// VerifyScope is one part of a scoped verify: the paths it answers for
// and the command that verifies them.
type VerifyScope struct {
	Name string `yaml:"name" json:"name"`
	// Paths are repository-relative: a directory (trailing slash or not),
	// a file, or a glob where * matches within a segment and ** across
	// segments. A path may belong to several scopes.
	Paths   []string `yaml:"paths" json:"paths"`
	Command string   `yaml:"command" json:"command"`
}

// VerifyCacheEnabled reports whether a green verify may be reused.
func (c *CommandsConfig) VerifyCacheEnabled() bool {
	return c.VerifyCache == nil || *c.VerifyCache
}

// CommandTimeout returns the configured command timeout, or 0 for the
// runner's default.
func (c *Config) CommandTimeout() time.Duration {
	return time.Duration(c.Commands.TimeoutSeconds) * time.Second
}

// CommitsConfig holds the commit convention settings.
type CommitsConfig struct {
	Prefixes       []string `yaml:"prefixes" json:"prefixes"`
	RequireSliceID bool     `yaml:"require_slice_id" json:"require_slice_id"`
	NoAttribution  bool     `yaml:"no_attribution" json:"no_attribution"`
	Format         string   `yaml:"format" json:"format"`
}

// PathsConfig holds the locations of Metis state files.
type PathsConfig struct {
	Ledger     string `yaml:"ledger" json:"ledger"`
	Archive    string `yaml:"archive" json:"archive"`
	Briefs     string `yaml:"briefs" json:"briefs"`
	Plans      string `yaml:"plans" json:"plans"`
	ADR        string `yaml:"adr" json:"adr"`
	Findings   string `yaml:"findings" json:"findings"`
	Runs       string `yaml:"runs" json:"runs"`
	Interfaces string `yaml:"interfaces" json:"interfaces"`
}

// DefaultConfig returns a Config with all default values applied.
// These match Appendix C of the spec.
func DefaultConfig() Config {
	return Config{
		Version: 1,
		Project: ProjectConfig{
			IntegrationBranch: "dev",
			ReleaseBranch:     "main",
		},
		Agents:  make(map[string]Agent),
		Routing: RoutingConfig{Review: "cross-vendor"},
		Commits: CommitsConfig{
			Prefixes:       []string{"feat", "fix", "refactor", "docs", "test", "chore"},
			RequireSliceID: true,
			NoAttribution:  true,
			Format:         "{prefix}({slice_id}): {message}",
		},
		Paths: PathsConfig{
			Ledger:     ".metis/slices.yaml",
			Archive:    ".metis/slices-done.yaml",
			Briefs:     ".metis/briefs/",
			Plans:      ".metis/plans/",
			ADR:        ".metis/adr/",
			Findings:   ".metis/findings.yaml",
			Runs:       ".metis/runs/",
			Interfaces: ".metis/interfaces.txt",
		},
	}
}

// SurfaceAdapterFiles are the agent surface files `metis surface generate`
// writes at the repo root. They are metis output, not project source: a hand
// edit is overwritten on the next generate, so the scope audit must not judge
// them against a slice's owned_paths.
var SurfaceAdapterFiles = []string{
	"CLAUDE.md",
	"AGENTS.md",
	"opencode.json",
	".claude/settings.json",
}

// ManagedPaths returns every path metis itself owns and writes: the .metis/
// state directory, each configured path (which may be relocated outside
// .metis/), the project overview, the generated surface adapters, and the
// legacy config location. Directory entries keep their trailing slash so
// IsManagedPath matches them by prefix.
//
// Slice commits touch these as a side effect of running metis — seeding a
// plan, regenerating the surface, amending the overview — so measuring them
// against the slice's declared scope reports violations for files the agent
// never chose to edit.
func (c *Config) ManagedPaths() []string {
	paths := []string{".metis/", LegacyFileName}
	paths = append(paths, SurfaceAdapterFiles...)
	if c == nil {
		return paths
	}
	if c.Project.Overview != "" {
		paths = append(paths, c.Project.Overview)
	}
	for _, p := range []string{
		c.Paths.Ledger, c.Paths.Archive, c.Paths.Briefs, c.Paths.Plans,
		c.Paths.ADR, c.Paths.Findings, c.Paths.Runs, c.Paths.Interfaces,
	} {
		if p != "" {
			paths = append(paths, p)
		}
	}
	return paths
}

// IsManagedPath reports whether a repo-relative file is one metis owns.
// Matching mirrors owned_paths: an exact hit, or any file beneath an entry
// treated as a directory.
func (c *Config) IsManagedPath(file string) bool {
	for _, p := range c.ManagedPaths() {
		if p == "" {
			continue
		}
		if file == strings.TrimSuffix(p, "/") {
			return true
		}
		if strings.HasPrefix(file, strings.TrimSuffix(p, "/")+"/") {
			return true
		}
	}
	return false
}

// FileName is the project configuration file, relative to the repo root.
// It lives inside .metis/ (project.yaml) alongside the rest of the project
// state; the file is distinct from the user-level ~/.metis/config.yaml.
const FileName = ".metis/project.yaml"

// LegacyFileName is the pre-v0.0.5 location at the repo root. Discovery
// still accepts it (with a deprecation warning); 'metis init' migrates it.
const LegacyFileName = "metis.yaml"

// IsLegacyPath reports whether a discovered config path uses the deprecated
// repo-root location.
func IsLegacyPath(path string) bool {
	return filepath.Base(filepath.Dir(path)) != ".metis"
}

// RootFromConfigPath returns the repo root for a discovered config path,
// handling both the current (.metis/project.yaml) and legacy (root
// metis.yaml) locations.
func RootFromConfigPath(cfgPath string) string {
	dir := filepath.Dir(cfgPath)
	if filepath.Base(dir) == ".metis" {
		return filepath.Dir(dir)
	}
	return dir
}

// FindConfigIn returns the config path directly under the given repo root,
// preferring the current location over the legacy one.
func FindConfigIn(root string) (string, error) {
	current := filepath.Join(root, FileName)
	if _, err := os.Stat(current); err == nil {
		return current, nil
	}
	legacy := filepath.Join(root, LegacyFileName)
	if _, err := os.Stat(legacy); err == nil {
		return legacy, nil
	}
	return "", fmt.Errorf("no %s (or legacy %s) found at %s", FileName, LegacyFileName, root)
}

// Load reads and parses a project configuration file, applying defaults for
// missing fields.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	return Parse(data)
}

// Parse parses project configuration content from bytes, applying defaults
// for missing fields.
func Parse(data []byte) (*Config, error) {
	cfg := DefaultConfig()

	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Ensure agents map is not nil even if empty in YAML
	if cfg.Agents == nil {
		cfg.Agents = make(map[string]Agent)
	}

	return &cfg, nil
}

// FindConfig searches for the project configuration starting from the given
// directory, walking up to the filesystem root. At each level the current
// location (.metis/project.yaml) is preferred over the legacy root metis.yaml.
func FindConfig(startDir string) (string, error) {
	dir, err := filepath.Abs(startDir)
	if err != nil {
		return "", fmt.Errorf("resolving path: %w", err)
	}

	for {
		if path, err := FindConfigIn(dir); err == nil {
			return path, nil
		}

		// Stop at filesystem root
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("%s not found (searched from %s to filesystem root)", FileName, startDir)
}

// LoadFromDir finds and loads the project configuration starting from the
// given directory.
func LoadFromDir(dir string) (*Config, error) {
	path, err := FindConfig(dir)
	if err != nil {
		return nil, err
	}
	return Load(path)
}
