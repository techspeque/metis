package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/pflag"
)

func resetFlags(t *testing.T, flags *pflag.FlagSet) {
	t.Helper()
	reset := func() {
		flags.VisitAll(func(f *pflag.Flag) {
			_ = f.Value.Set(f.DefValue)
			f.Changed = false
		})
	}
	reset()
	t.Cleanup(reset)
}

func TestHandoffJSON(t *testing.T) {
	makeGitProjectWithLedger(t)
	setOutputFlag(t, "json")
	resetFlags(t, handoffCmd.Flags())

	var out handoffResult
	captureJSON(t, handoffCmd, nil, &out)
	if out.Slice != "feat-0001" || out.Role != "Coder" || out.Template != "code" || out.AgentSlug != "claude-code/opus" {
		t.Errorf("handoff = %+v", out)
	}
	if !strings.Contains(out.Prompt, "metis brief feat-0001 --write") {
		t.Errorf("code prompt should ask for the brief:\n%s", out.Prompt)
	}

	_ = handoffCmd.Flags().Set("template", "review")
	captureJSON(t, handoffCmd, []string{"feat-0001"}, &out)
	if out.Role != "Reviewer" || out.AgentSlug != "opencode/opus" || out.Template != "review" {
		t.Errorf("forced review = %+v", out)
	}
}

func TestRoleRoutes(t *testing.T) {
	dir := makeGitProjectWithLedger(t)
	cfg := `version: 1
agents:
  plan: {surface: claude-code, model: opus, label: Planner}
  spec: {surface: claude-code, model: sonnet, label: Briefer}
  code: {surface: claude-code, model: haiku, label: Coder}
  review: {surface: codex, model: gpt, label: Reviewer}
routing:
  roles: {planner: plan, briefer: spec, coder: code, reviewer: review}
  by_risk:
    high: {coder: spec}
`
	if err := os.WriteFile(filepath.Join(dir, ".metis", "project.yaml"), []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	setOutputFlag(t, "json")
	resetFlags(t, planCmd.Flags())
	var h handoffResult
	captureJSON(t, planCmd, []string{"phase-2"}, &h)
	if h.AgentSlug != "plan" || !strings.Contains(h.Prompt, "phase-2.md --dry-run") {
		t.Fatal(h)
	}
	if err := planCmd.RunE(planCmd, []string{"../other"}); err == nil {
		t.Fatal("unsafe phase accepted")
	}
	resetFlags(t, seedCmd.Flags())
	_ = seedCmd.Flags().Set("dry-run", "true")
	plan := `## Phase 2 — Example
### Workstream 2.1: First
- **Risk:** low
- **Coder:** plan
### Workstream 2.2: Second
- **Risk:** high
### Workstream 2.3: Third
- **Risk:** low
`
	if err := os.WriteFile(filepath.Join(dir, "plan.md"), []byte(plan), 0644); err != nil {
		t.Fatal(err)
	}
	var result struct {
		Slices   []struct{ Coder, Reviewer, Briefer string }
		Problems []string
	}
	captureJSON(t, seedCmd, []string{"plan.md"}, &result)
	if len(result.Problems) != 0 || len(result.Slices) != 3 {
		t.Fatal(result)
	}
	for i, want := range []string{"plan", "spec", "code"} {
		if s := result.Slices[i]; s.Coder != want || s.Briefer != "spec" || s.Reviewer != "review" {
			t.Fatal(s)
		}
	}
	resetFlags(t, handoffCmd.Flags())
	captureJSON(t, handoffCmd, nil, &h)
	var next nextJSONOutput
	captureJSON(t, nextCmd, nil, &next)
	if next.AgentSlug != "spec" || h.AgentSlug != next.AgentSlug || h.Template != "brief" || h.Role != next.Role {
		t.Fatal(h, next)
	}
}

func TestLaunchDryRunAndNextAutoFields(t *testing.T) {
	dir := makeGitProjectWithLedger(t)
	cfg := "version: 1\nagents:\n  claude-code/opus: {surface: claude-code, model: opus, label: O}\n  opencode/opus: {surface: opencode, model: opus, label: OC}\n"
	if err := os.WriteFile(filepath.Join(dir, ".metis", "project.yaml"), []byte(cfg), 0o644); err != nil {
		t.Fatal(err)
	}
	setOutputFlag(t, "json")
	resetFlags(t, launchCmd.Flags())
	_ = launchCmd.Flags().Set("dry-run", "true")
	var v sessionView
	captureJSON(t, launchCmd, nil, &v)
	if v.AgentSlug != "claude-code/opus" || v.Model != "opus" || len(v.Argv) == 0 || v.Argv[0] != "claude" || v.Argv[2] != "{prompt}" {
		t.Errorf("dry run = %+v", v)
	}
	if !strings.HasSuffix(v.Log, filepath.Join("feat-0001", "auto", "1-coder.log")) {
		t.Errorf("log = %s", v.Log)
	}

	var next nextJSONOutput
	captureJSON(t, nextCmd, nil, &next)
	// The fixture slice has no plan section: auto would not run it.
	if next.Template != "code" || next.Auto != rulePlanning || next.AutoMode != "step" || next.AutoModeSource != "default" {
		t.Errorf("next = %+v", next)
	}
}
