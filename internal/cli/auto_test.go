package cli

import (
	"bytes"
	stdcontext "context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/techspeque/metis/internal/config"
)

var (
	buildOnce sync.Once
	binDir    string
	buildErr  error
)

// metisBinary builds the metis binary once per test run: the fake agents
// call it like a real agent would.
func metisBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		_, file, _, _ := runtime.Caller(0)
		root := filepath.Join(filepath.Dir(file), "..", "..")
		binDir, buildErr = os.MkdirTemp("", "metis-bin-")
		if buildErr != nil {
			return
		}
		cmd := exec.Command("go", "build", "-o", filepath.Join(binDir, "metis"), "./cmd/metis")
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			buildErr = &buildError{err, string(out)}
		}
	})
	if buildErr != nil {
		t.Fatalf("building metis: %v", buildErr)
	}
	return binDir
}

type buildError struct {
	err error
	out string
}

func (e *buildError) Error() string { return e.err.Error() + "\n" + e.out }

func fakeAgentPath(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("the fake agent is a POSIX shell script")
	}
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", "fake-agent.sh")
}

type autoSlice struct {
	id, plan, typ, reviewer, mode string
	blockedBy                     string // "s-1, s-2"
}

// makeAutoProject creates a git project on dev whose agents are fake
// agents playing the given actions, one per session.
func makeAutoProject(t *testing.T, autoYAML string, slices []autoSlice, actions ...string) string {
	t.Helper()
	bin := metisBinary(t)
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	agent := fakeAgentPath(t)
	cfg := `version: 1
project:
  name: autotest
  integration_branch: dev
agents:
  coder/a:
    surface: fake
    model: m-a
    label: Coder A
    launch: [sh, "` + agent + `", "{prompt_file}", coder/a]
    rate_limit:
      patterns: ["usage limit reached"]
      reset_pattern: "resets in ([^.]+)"
  reviewer/b:
    surface: fake
    model: m-b
    label: Reviewer B
    launch: [sh, "` + agent + `", "{prompt_file}", reviewer/b]
    rate_limit:
      patterns: ["usage limit reached"]
      reset_pattern: "resets in ([^.]+)"
  human:
    surface: human
    model: human
    label: Human
commands:
  verify: "true"
auto:
` + autoYAML + "\n"
	var ledger strings.Builder
	ledger.WriteString("version: 1\nslices:\n")
	for _, s := range slices {
		if s.plan == "" {
			s.plan = ".metis/plans/phase-1.md"
		}
		if s.typ == "" {
			s.typ = "feat"
		}
		if s.reviewer == "" {
			s.reviewer = "reviewer/b"
		}
		ledger.WriteString("  - id: " + s.id + "\n    title: " + s.id + "\n    type: " + s.typ +
			"\n    priority: p2\n    risk: low\n    coder: coder/a\n    reviewer: " + s.reviewer +
			"\n    plan: " + s.plan + "\n    plan_section: §1\n    coded: false\n    reviewed: false\n    review_cycles: 0\n    created: 2026-10-01\n")
		if s.mode != "" {
			ledger.WriteString("    auto_mode: " + s.mode + "\n")
		}
		if s.blockedBy != "" {
			ledger.WriteString("    blocked_by: [" + s.blockedBy + "]\n")
		}
	}
	for path, content := range map[string]string{
		".metis/project.yaml": cfg,
		".metis/slices.yaml":  ledger.String(),
		".gitignore":          ".metis/runs/\n.metis/.lock\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, path)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, path), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"init", "-q", "-b", "dev"},
		{"config", "user.email", "t@t.co"},
		{"config", "user.name", "T"},
		{"add", "-A"},
		{"commit", "-qm", "chore: fixture"},
	} {
		gitOut(t, dir, args...)
	}

	state := t.TempDir()
	script := filepath.Join(state, "script")
	if err := os.WriteFile(script, []byte(strings.Join(actions, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("FAKE_SCRIPT", script)
	t.Setenv("FAKE_STATE", state)
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	useBuiltMetisAsMergeDriver(t)
	t.Chdir(dir)
	return dir
}

// runAuto runs metis auto in-process and returns its output and exit code.
func runAuto(t *testing.T, args ...string) (string, int) {
	t.Helper()
	setOutputFlag(t, "")
	resetFlags(t, autoCmd.Flags())
	var out bytes.Buffer
	autoCmd.SetOut(&out)
	rootCmd.SetArgs(append([]string{"auto"}, args...))
	t.Cleanup(func() {
		rootCmd.SetArgs([]string{})
		autoCmd.SetOut(nil)
	})
	err := rootCmd.Execute()
	return out.String(), resolveExitCode(err)
}

func sessions(t *testing.T) int {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(os.Getenv("FAKE_STATE"), "count"))
	n := 0
	for _, c := range strings.TrimSpace(string(data)) {
		n = n*10 + int(c-'0')
	}
	return n
}

func archivedIDs(t *testing.T, dir string) string {
	t.Helper()
	data, _ := os.ReadFile(filepath.Join(dir, ".metis", "slices-done.yaml"))
	return string(data)
}

func expectStop(t *testing.T, out string, code, wantCode int, rule string) {
	t.Helper()
	if code != wantCode || !strings.Contains(out, "stopped ("+rule+")") {
		t.Fatalf("want stop %s (exit %d), got exit %d:\n%s", rule, wantCode, code, out)
	}
}

func TestAutoBriefRevision(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off\nrouting:\n  roles: {briefer: coder/a}", []autoSlice{{id: "s-1"}},
		"brief", "code", "rebrief", "brief", "code", "pass")
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if sessions(t) != 6 || strings.Count(out, "briefer coder/a (brief)") != 2 || !strings.Contains(out, "coder coder/a (rework)") {
		t.Fatal(out)
	}
	if a := archivedIDs(t, dir); !strings.Contains(a, "review_cycles: 1") || strings.Contains(a, "brief_request:") {
		t.Fatal(a)
	}
}

func TestAutoCleanPass(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code", "pass")
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if !strings.Contains(archivedIDs(t, dir), "id: s-1") {
		t.Errorf("s-1 not archived")
	}
	if sessions(t) != 2 {
		t.Errorf("sessions = %d, want 2", sessions(t))
	}
	log, _ := os.ReadFile(filepath.Join(dir, ".metis", "runs", "auto.jsonl"))
	if strings.Count(string(log), `"event":"session"`) != 2 || !strings.Contains(string(log), `"agent":"reviewer/b","model":"m-b"`) {
		t.Errorf("run log:\n%s", log)
	}
	if status := gitOut(t, dir, "status", "--short"); strings.TrimSpace(status) != "" {
		t.Errorf("tree dirty after the run:\n%s", status)
	}
}

func TestAutoBlockThenPass(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}},
		"code", "block:src/s-1.txt:1 — no test for the empty case — add one", "code", "pass")
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if a := archivedIDs(t, dir); !strings.Contains(a, "review_cycles: 1") {
		t.Errorf("archive:\n%s", a)
	}
	prompt, _ := os.ReadFile(filepath.Join(dir, ".metis", "runs", "s-1", "auto", "3-coder.prompt.md"))
	if !strings.Contains(string(prompt), "template rework") || !strings.Contains(string(prompt), "no test for the empty case") {
		t.Errorf("the third session should get the rework prompt:\n%s", prompt)
	}
}

func TestAutoStopsAtTheReviewCap(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}},
		"code", "block:alpha parser drops headers", "code", "block:beta timeout never fires", "code", "block:gamma docs disagree with flags", "code")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleMaxReviewCycles)
	if sessions(t) != 6 {
		t.Errorf("sessions = %d, want 6 (no rework after the third block)", sessions(t))
	}
	if l := ledgerText(t, dir); !strings.Contains(l, "reason: 'auto: max_review_cycles'") || !strings.Contains(l, "human: true") {
		t.Errorf("slice not parked:\n%s", l)
	}
	esc, err := os.ReadFile(filepath.Join(dir, ".metis", "runs", "s-1", "auto", "escalation.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"max_review_cycles", "metis wait s-1 --clear", "metis edit s-1 --max-review-cycles 4", "--agent human --slice s-1", "metis findings resolve f-003"} {
		if !strings.Contains(string(esc), want) {
			t.Errorf("escalation lacks %q:\n%s", want, esc)
		}
	}
}

func TestAutoStopsOnARepeatedFinding(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}},
		"code", "block:src/s-1.txt:3 — the retry bound is missing — add it",
		"code", "block:re-raise f-001: src/s-1.txt:3 still has no retry bound")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleRepeatFinding)
	if !strings.Contains(out, "f-002 (review 2) re-raises f-001 (review 1)") {
		t.Errorf("detail:\n%s", out)
	}
}

func TestAutoStopsOnP1(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code", "p1:src/s-1.txt:1 — token logged — drop it")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleP1)
}

func TestAutoStopsAtAGate(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "phase-1-gate", typ: "gate"}})
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleGate)
	if sessions(t) != 0 {
		t.Error("nothing should be launched for a gate")
	}
	if strings.Contains(ledgerText(t, dir), "waiting:") {
		t.Error("a gate stop must not park the gate: the person runs it")
	}
}

func TestAutoStopsBeforeAHumanReviewer(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1", reviewer: "human"}}, "code")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleHumanAgent)
	if sessions(t) != 1 {
		t.Errorf("sessions = %d: only the coder runs", sessions(t))
	}
}

func TestAutoStopsWhenAnAgentAsksForAPerson(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "human:which SMS vendor?")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleNeedsHuman)
	if !strings.Contains(out, "which SMS vendor?") {
		t.Errorf("the question should be in the stop:\n%s", out)
	}
}

// A failed session is retried once; the second failure stops and parks.
// After the person clears the wait, a new run resumes from the ledger.
func TestAutoResumesAfterAStop(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code", "fail", "fail", "pass")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleSessionFailed)

	rootCmd.SetArgs([]string{"wait", "s-1", "--clear"})
	resetFlags(t, waitCmd.Flags())
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("wait --clear: %v", err)
	}
	out, code = runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if !strings.Contains(archivedIDs(t, dir), "id: s-1") {
		t.Error("the resumed run should finish s-1")
	}
}

func TestAutoNoProgressStops(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "noop", "noop")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleNoProgress)
}

func TestAutoStopsOnADirtyTree(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code")
	if err := os.WriteFile(filepath.Join(dir, "stray.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleDirtyTree)
	if !strings.Contains(out, "stray.txt") {
		t.Errorf("the stray file should be named:\n%s", out)
	}
}

func TestAutoStepStopsAfterOneSlice(t *testing.T) {
	dir := makeAutoProject(t, "  mode: step\n  branch: off", []autoSlice{{id: "s-1"}, {id: "s-2"}}, "code", "pass", "code", "pass")
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleStepDone)
	if a := archivedIDs(t, dir); !strings.Contains(a, "id: s-1") || strings.Contains(a, "id: s-2") {
		t.Errorf("only s-1 should be done:\n%s", a)
	}
}

// An auto phase followed by a manual one stops at the boundary; a
// scoped --phase ... --mode auto enters it, an unscoped --mode auto does not.
func TestAutoModeBoundaries(t *testing.T) {
	slices := []autoSlice{
		{id: "phase-1-ws-1.1", plan: ".metis/plans/phase-1.md"},
		{id: "phase-2-ws-2.1", plan: ".metis/plans/phase-2.md"},
	}
	dir := makeAutoProject(t, "  mode: auto\n  branch: off\n  until: empty\n  phases:\n    phase-2: manual", slices, "code", "pass", "code", "pass")
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleManual)
	if !strings.Contains(archivedIDs(t, dir), "phase-1-ws-1.1") {
		t.Error("phase 1 should be done")
	}

	out, code = runAuto(t, "--mode", "auto")
	expectStop(t, out, code, 0, ruleManual)

	out, code = runAuto(t, "--phase", "phase-2", "--mode", "auto")
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if !strings.Contains(archivedIDs(t, dir), "phase-2-ws-2.1") {
		t.Error("--phase phase-2 --mode auto should run phase 2")
	}
}

// An auto slice runs inside a manual phase.
func TestAutoSliceBeatsManualPhase(t *testing.T) {
	slices := []autoSlice{{id: "phase-2-ws-2.1", plan: ".metis/plans/phase-2.md", mode: "auto"}}
	dir := makeAutoProject(t, "  mode: auto\n  branch: off\n  phases:\n    phase-2: manual", slices, "code", "pass")
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if !strings.Contains(archivedIDs(t, dir), "phase-2-ws-2.1") {
		t.Error("the auto slice should run")
	}
}

// Branch mode: a slice's work lands on dev only once it is reviewed.
func TestAutoBranchMergesOnlyOnReviewed(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto", []autoSlice{{id: "s-1"}, {id: "s-2"}},
		"code", "pass", "code", "p1:src/s-2.txt:1 — secret in the log — drop it")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleP1)

	if b := strings.TrimSpace(gitOut(t, dir, "rev-parse", "--abbrev-ref", "HEAD")); b != "auto/s-2" {
		t.Errorf("a stopped slice's branch is left checked out, got %s", b)
	}
	devFiles := gitOut(t, dir, "ls-tree", "-r", "--name-only", "dev")
	if !strings.Contains(devFiles, "src/s-1.txt") {
		t.Errorf("s-1 should be merged into dev:\n%s", devFiles)
	}
	if strings.Contains(devFiles, "src/s-2.txt") {
		t.Errorf("s-2 is not reviewed and must not reach dev:\n%s", devFiles)
	}
	if strings.Contains(gitOut(t, dir, "branch", "--list", "auto/s-1"), "auto/s-1") {
		t.Error("the merged branch should be deleted")
	}
}

func TestAutoDryRunLaunchesNothing(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code")
	out, code := runAuto(t, "--dry-run")
	if code != 0 || !strings.Contains(out, "agent:    coder/a (model m-a)") || !strings.Contains(out, "template: code") {
		t.Errorf("dry run:\n%s", out)
	}
	if sessions(t) != 0 {
		t.Error("a dry run launched a session")
	}
}

func TestAutoStatus(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code", "pass")
	runAuto(t)
	var st autoStatus
	resetFlags(t, autoCmd.Flags())
	setOutputFlag(t, "json")
	_ = autoCmd.Flags().Set("status", "true")
	captureJSON(t, autoCmd, nil, &st)
	if len(st.Done) != 1 || st.Sessions != 2 || st.Stop == nil || st.Stop.Rule != ruleBacklogEmpty {
		t.Errorf("status = %+v", st)
	}
}

// A slice parked on its auto branch stays the person's: a run from the
// work branch finds the wait there and launches nothing, and the earlier
// escalation is kept.
func TestAutoHonoursAWaitOnTheSliceBranch(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto", []autoSlice{{id: "s-1"}}, "code", "p1:src/s-1.txt:1 — secret logged — drop it", "code")
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleP1)
	gitOut(t, dir, "checkout", "-q", "dev")

	out, code = runAuto(t)
	expectStop(t, out, code, 3, ruleAllWaiting)
	if sessions(t) != 2 {
		t.Errorf("sessions = %d: nothing may run on a parked slice", sessions(t))
	}
	esc, _ := os.ReadFile(filepath.Join(dir, ".metis", "runs", "s-1", "auto", "escalation.md"))
	if !strings.Contains(string(esc), "`p1`") {
		t.Errorf("the p1 escalation was replaced:\n%s", esc)
	}
}

// A verify command's own exit code is not an environment verdict: make
// exits 2 for any failed target. Only a failed env-check is.
func TestEnvFailureSince(t *testing.T) {
	start := time.Now().Add(-time.Minute)
	cases := []struct {
		name  string
		files map[string]string
		old   bool
		want  string
	}{
		{name: "verify command exited 2", files: map[string]string{"verify-post.exit": "2\n", "verify-post.1.exit": "2\n", "verify-pre.exit": "2\n"}},
		{name: "env check failed with 2", files: map[string]string{"env-check.exit": "2\n"}, want: "env-check"},
		{name: "env check failed with 1", files: map[string]string{"env-check.exit": "1\n"}, want: "env-check"},
		{name: "earlier failed env check kept beside a green one", files: map[string]string{"env-check.exit": "0\n", "env-check.1.exit": "127\n"}, want: "env-check.1"},
		{name: "env check passed", files: map[string]string{"env-check.exit": "0\n", "verify-post.exit": "2\n"}},
		{name: "env check failed before the session", files: map[string]string{"env-check.exit": "2\n"}, old: true},
		{name: "unreadable exit code", files: map[string]string{"env-check.exit": "\n"}},
		{name: "no runs directory"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			cfg := config.DefaultConfig()
			ctx := &context{cfg: &cfg, repoRoot: root}
			dir := filepath.Join(root, cfg.Paths.Runs, "s1")
			if tc.files != nil {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			for name, body := range tc.files {
				p := filepath.Join(dir, name)
				if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
					t.Fatal(err)
				}
				if tc.old {
					past := start.Add(-time.Hour)
					if err := os.Chtimes(p, past, past); err != nil {
						t.Fatal(err)
					}
				}
			}
			if got := envFailureSince(ctx, "s1", start); got != tc.want {
				t.Errorf("envFailureSince = %q, want %q", got, tc.want)
			}
		})
	}
}

// On a slice's auto branch the session commands dispatch that slice, even
// when the ledger holds one that plain priority order would pick first: a
// fix added mid-run must not make `metis next` contradict the session
// metis auto launched.
func TestDispatchFollowsTheAutoBranch(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto", []autoSlice{{id: "s-1"}, {id: "s-2"}})
	dispatched := func() string {
		t.Helper()
		ctx, err := loadContext()
		if err != nil {
			t.Fatal(err)
		}
		l, err := ctx.loadLedger()
		if err != nil {
			t.Fatal(err)
		}
		r := ctx.dispatch(l)
		if r == nil {
			return ""
		}
		return r.Slice.ID
	}
	if got := dispatched(); got != "s-1" {
		t.Fatalf("on the work branch: dispatched %q, want s-1", got)
	}
	gitOut(t, dir, "checkout", "-q", "-b", "auto/s-2")
	if got := dispatched(); got != "s-2" {
		t.Errorf("on auto/s-2: dispatched %q, want s-2", got)
	}
	// A branch whose slice is not actionable falls back to priority order.
	gitOut(t, dir, "checkout", "-q", "-b", "auto/gone")
	if got := dispatched(); got != "s-1" {
		t.Errorf("on auto/gone: dispatched %q, want s-1", got)
	}
}

// fakeSleep replaces the rate-limit sleep: it returns at once with err and
// records the times it was asked to wait until.
func fakeSleep(t *testing.T, err error) *[]time.Time {
	t.Helper()
	var untils []time.Time
	real := autoSleep
	autoSleep = func(_ stdcontext.Context, until time.Time) error {
		untils = append(untils, until)
		return err
	}
	t.Cleanup(func() { autoSleep = real })
	return &untils
}

func expectWait(t *testing.T, until time.Time, want time.Duration) {
	t.Helper()
	if got := time.Until(until); got < want-time.Minute || got > want+time.Minute {
		t.Errorf("waits %s, want about %s", got.Round(time.Second), want)
	}
}

// A session stopped by the agent's usage limit is waited out and run
// again: with no retries allowed, any charge to session_failed would stop
// the run. The log names no reset time, so the wait backs off and doubles.
func TestAutoWaitsOutARateLimit(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off\n  stop: { session_failed: 0 }", []autoSlice{{id: "s-1"}}, "code", "limit", "limit", "pass")
	untils := fakeSleep(t, nil)
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if !strings.Contains(archivedIDs(t, dir), "id: s-1") || sessions(t) != 4 {
		t.Errorf("s-1 should be done in 4 sessions, got %d:\n%s", sessions(t), out)
	}
	if len(*untils) != 2 {
		t.Fatalf("waits = %d, want 2:\n%s", len(*untils), out)
	}
	expectWait(t, (*untils)[0], 15*time.Minute)
	expectWait(t, (*untils)[1], 30*time.Minute)

	ctx, err := loadContext()
	if err != nil {
		t.Fatal(err)
	}
	events := ctx.readAutoEvents()
	limited, waits := 0, 0
	for _, e := range events {
		switch {
		case e.Event == "session" && e.RateLimited:
			limited++
		case e.Event == "wait" && e.Slice == "s-1" && e.Rule == ruleRateLimited && e.WaitUntil != "" && e.DurationSeconds > 0:
			waits++
		}
	}
	if limited != 2 || waits != 2 {
		t.Errorf("run log: %d limited session(s), %d wait(s)", limited, waits)
	}
	// Neither the limited sessions nor the waits are charged to the budget.
	if n, wall := sliceBudgetUse(events, "s-1"); n != 2 || wall > time.Minute {
		t.Errorf("budget use = %d session(s), %s", n, wall)
	}
	// The ledger said why nothing was happening, and stopped saying it.
	if log := gitOut(t, dir, "log", "--format=%s"); strings.Count(log, "wait: auto: rate_limited") != 2 || strings.Count(log, "wait cleared") != 2 {
		t.Errorf("the waits are not in the history:\n%s", log)
	}
	if status := gitOut(t, dir, "status", "--short"); strings.TrimSpace(status) != "" {
		t.Errorf("tree dirty after the run:\n%s", status)
	}
}

// A limit that outlasts auto.rate_limit.max_wait stops the run with the
// slice waiting until a time, not for a person: a later run carries on.
func TestAutoStopsWhenALimitOutlastsMaxWait(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off\n  rate_limit: { max_wait: 40m }", []autoSlice{{id: "s-1"}}, "code", "limit", "limit", "pass")
	untils := fakeSleep(t, nil)
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleRateLimited)
	if len(*untils) != 1 || sessions(t) != 3 {
		t.Errorf("want one 15m wait and a stop before a 30m one: %d wait(s), %d session(s)\n%s", len(*untils), sessions(t), out)
	}
	l := ledgerText(t, dir)
	if !strings.Contains(l, "reason: 'auto: rate_limited'") || !strings.Contains(l, "until:") || strings.Contains(l, "human: true") {
		t.Errorf("the slice should wait until a time, not for a person:\n%s", l)
	}
	esc, _ := os.ReadFile(filepath.Join(dir, ".metis", "runs", "s-1", "auto", "escalation.md"))
	if !strings.Contains(string(esc), "`rate_limited`") || !strings.Contains(string(esc), "Nothing to settle") {
		t.Errorf("escalation:\n%s", esc)
	}

	// Before the time: nothing runs, and nobody is needed.
	out, code = runAuto(t)
	expectStop(t, out, code, 0, ruleAllWaiting)
	if sessions(t) != 3 {
		t.Errorf("sessions = %d: nothing may run during the wait", sessions(t))
	}

	// After it: the wait has ended by itself.
	m := regexp.MustCompile(`until: "?[0-9TZ:-]+"?`).FindString(l)
	if m == "" {
		t.Fatalf("no until in:\n%s", l)
	}
	past := strings.Replace(l, m, `until: "`+time.Now().Add(-time.Minute).UTC().Format(time.RFC3339)+`"`, 1)
	if err := os.WriteFile(filepath.Join(dir, ".metis", "slices.yaml"), []byte(past), 0o644); err != nil {
		t.Fatal(err)
	}
	gitOut(t, dir, "commit", "-qam", "chore: time passes")
	out, code = runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if !strings.Contains(archivedIDs(t, dir), "id: s-1") {
		t.Errorf("the later run should finish s-1:\n%s", out)
	}
}

// A reset time in the log sets the wait: until then plus a minute.
func TestAutoWaitsUntilTheResetTimeInTheLog(t *testing.T) {
	makeAutoProject(t, "  mode: auto", []autoSlice{{id: "s-1"}},
		"code", "limit:Error: usage limit reached, resets in 2 hours 30 minutes. See your plan.", "pass")
	untils := fakeSleep(t, nil)
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if len(*untils) != 1 {
		t.Fatalf("waits = %d, want 1:\n%s", len(*untils), out)
	}
	expectWait(t, (*untils)[0], 151*time.Minute)
}

// An interrupt during the wait exits 130 and leaves the wait in the ledger.
func TestAutoInterruptedWhileWaitingOutALimit(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code", "limit", "pass")
	fakeSleep(t, stdcontext.Canceled)
	out, code := runAuto(t)
	expectStop(t, out, code, exitAutoInterrupted, ruleInterrupted)
	if sessions(t) != 2 {
		t.Errorf("sessions = %d: nothing runs after the interrupt", sessions(t))
	}
	if l := ledgerText(t, dir); !strings.Contains(l, "reason: 'auto: rate_limited'") || !strings.Contains(l, "until:") || strings.Contains(l, "human: true") {
		t.Errorf("the wait should be left in place:\n%s", l)
	}
}

// A failure that matches no pattern is a failed session, as before.
func TestAutoDoesNotWaitOnAnotherFailure(t *testing.T) {
	makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code", "limit:Error: the request was refused", "fail")
	untils := fakeSleep(t, nil)
	out, code := runAuto(t)
	expectStop(t, out, code, 3, ruleSessionFailed)
	if len(*untils) != 0 || sessions(t) != 3 {
		t.Errorf("%d wait(s), %d session(s):\n%s", len(*untils), sessions(t), out)
	}
}

// A limited session that made progress is progress: nothing waits.
func TestAutoALimitedSessionWithProgressIsProgress(t *testing.T) {
	dir := makeAutoProject(t, "  mode: auto\n  branch: off", []autoSlice{{id: "s-1"}}, "code+limit", "pass")
	untils := fakeSleep(t, nil)
	out, code := runAuto(t)
	expectStop(t, out, code, 0, ruleBacklogEmpty)
	if len(*untils) != 0 || !strings.Contains(archivedIDs(t, dir), "id: s-1") {
		t.Errorf("%d wait(s):\n%s", len(*untils), out)
	}
}
