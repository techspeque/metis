// Package instructions implements the dynamic agent contract generation engine.
// It assembles risk-scaled instructions from .metis/project.yaml configuration.
package instructions

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/techspeque/metis/internal/config"
	"github.com/techspeque/metis/internal/slice"
)

// Generate assembles the full agent contract from configuration.
func Generate(cfg *config.Config, repoRoot string) string {
	var b strings.Builder
	for _, section := range allSections(cfg, repoRoot) {
		b.WriteString(section)
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}

// GenerateForSlice assembles a risk-scaled contract for a specific slice.
func GenerateForSlice(cfg *config.Config, s *slice.Slice, repoRoot string) string {
	var b strings.Builder
	for _, section := range filteredSections(cfg, s.Risk, repoRoot) {
		b.WriteString(section)
		b.WriteString("\n\n")
	}
	return strings.TrimSpace(b.String())
}

// GenerateKickoff generates the session protocol.
func GenerateKickoff(cfg *config.Config, role string) string {
	var b strings.Builder

	b.WriteString("# Metis Session Protocol\n\n")
	b.WriteString("Follow these steps at the start of every session.\n\n")
	b.WriteString("**Structured output:** every read command accepts `-o json`. Whenever a step\n")
	b.WriteString("needs an exact value (slice ID, agent slug, role, status), read it from the\n")
	b.WriteString("JSON field — never parse the human-readable text, which may change.\n\n")

	b.WriteString("## Step 1: Establish State\n\n")
	b.WriteString("```bash\n")
	fmt.Fprintf(&b, "git rev-parse --abbrev-ref HEAD   # must be '%s' (or auto/<slice-id> when metis auto runs the session)\n", cfg.Project.IntegrationBranch)
	b.WriteString("git status                        # check for uncommitted changes\n")
	b.WriteString("metis status                      # quick orientation\n")
	b.WriteString("```\n\n")
	b.WriteString("**Wrong branch:** STOP. Report to human.\n\n")
	b.WriteString("**Clean tree:** Continue to Step 2.\n\n")
	b.WriteString("**Dirty tree (uncommitted changes):** Attempt to resume:\n\n")
	b.WriteString("1. Run `metis next` to identify the active slice.\n")
	b.WriteString("2. If a brief exists (`metis brief <id>`), check whether the dirty files\n")
	b.WriteString("   fall within the brief's declared `owned_paths`:\n")
	b.WriteString("   - **Files are in scope:** This is a resumed/interrupted session.\n")
	b.WriteString("     Read the brief, review `git log --oneline` for progress so far,\n")
	b.WriteString("     and continue implementation from where it was left off.\n")
	b.WriteString("   - **Files are outside scope:** STOP. Report to human:\n")
	b.WriteString("     \"Dirty tree with out-of-scope files. Cannot safely resume.\"\n")
	b.WriteString("3. If no brief exists yet, check whether dirty files are only in `.metis/`:\n")
	b.WriteString("   - **Yes:** Safe to continue (partial brief or template in progress).\n")
	b.WriteString("   - **No:** STOP. Report to human.\n\n")

	b.WriteString("## Step 2: Find Active Slice\n\n")
	b.WriteString("```bash\nmetis next -o json\n```\n\n")
	b.WriteString("Trust this over any manual reading. `\"active\": false` means the backlog is\n")
	b.WriteString("empty — report that and stop. Otherwise use the `id`, `role`, and\n")
	b.WriteString("`agent_slug` fields for the steps below.\n\n")

	b.WriteString("## Step 3: Self-Identify\n\n")
	b.WriteString("State identity in one line. Match your model against the `agent_slug` field\n")
	b.WriteString("from Step 2.\n")
	b.WriteString("- Match -> continue\n- No match -> stop, report which agent is needed\n\n")

	b.WriteString("## Step 4: Read Instructions\n\n")
	b.WriteString("```bash\nmetis instructions --for <slice-id>\n```\n\n")
	b.WriteString("Read the output. This is the risk-scaled contract plus the project overview.\n\n")

	b.WriteString("## Step 5: Pre-flight Verification\n\n")
	b.WriteString("```bash\nmetis verify --pre\n```\n\n")
	b.WriteString("- Exit 2 (env failure) -> stop, report verbatim, do not modify code\n")
	b.WriteString("- Exit 1 (code failure before your changes) -> stop, report pre-existing breakage\n")
	b.WriteString("- Exit 0 -> continue\n\n")
	b.WriteString("These are the exit codes of `metis verify` itself, and it prints a VERDICT line for 1 and 2. ")
	b.WriteString("The exit code of the command it ran appears in the output and is not one of them: `make` exits 2 for any failed target, and that is exit 1 here.\n\n")

	if role == "" || role == "briefer" {
		b.WriteString("## Briefer Flow\n\nRead `metis handoff <id>` and the current tree. Write or revise only the scope contract; `metis commit --brief --slice <id>` then stop. Escalate architectural choices with `metis wait <id> --human --reason \"...\"`.\n\n")
	}
	if role == "" || role == "coder" {
		b.WriteString("## Step 6a: Coder Flow\n\n")
		b.WriteString("1. **Read interfaces** — `metis interfaces` output (if configured)\n")
		b.WriteString("2. **Read the committed brief**. Only if absent and you are the dispatched coder, use `metis brief <id> --write`, edit it, `metis commit --brief`. With a separate briefer, request a specification correction via `metis block <id> --brief --finding \"...\"` and stop instead of widening scope.\n")
		b.WriteString("3. **Implement** — within declared scope only; comments and documents per the Conventions section of `metis instructions`\n")
		b.WriteString("4. **Verify** — `metis verify --post`\n")
		b.WriteString("5. **Flip** — `metis commit --flip coded --slice <id>` (the id from Step 2)\n")
		b.WriteString("6. **Report** — slice ID, files changed, verify result, what's next\n\n")
	}

	reviewedCmd := "`metis commit --flip reviewed --agent <your-slug> --slice <id>`"
	if cfg.Routing.Review == "self" {
		reviewedCmd = "`metis commit --flip reviewed --slice <id>`"
	}
	if role == "" || role == "reviewer" {
		b.WriteString("## Step 6b: Reviewer Flow\n\n")
		b.WriteString("1. **Locate commits** — `metis log <id>`\n")
		b.WriteString("2. **Read brief** — `metis brief <id>`\n")
		b.WriteString("   Check against the cited plan and ADRs. With a separate briefer, route a specification defect via `metis block <id> --brief --finding \"...\"`; park architectural decisions for a human.\n")
		b.WriteString("3. **Audit scope** — `metis log <id> --validate` (format + files vs brief scope; FAIL -> block)\n")
		b.WriteString("4. **Walk checklist** — one-line verdict per item, citing `file:line`\n")
		b.WriteString("5. **Verify before passing** — `metis verify --post`; a tree that already passed is not re-run (`--force` re-runs it). A block needs no verify.\n")
		b.WriteString("6. **Verdict:**\n")
		b.WriteString("   - Pass (verify green) -> " + reviewedCmd + " then `metis archive`\n")
		b.WriteString("   - Block -> `metis block <id> --severity ... --category ... --finding \"...\"` (finding text: `file:line`, the defect, the required change — precise and short); run it once per blocking finding — later ones join the same cycle\n")
		b.WriteString("   - A finding blocks only when it is: " + strings.Join(cfg.Review.Reasons(), "; ") + "\n")
		b.WriteString("   - Non-blocking observations -> `metis findings record <id> --finding \"...\"` (advisory; no state change)\n")
		if n := cfg.Review.NarrowAfterCycles(); n > 0 {
			fmt.Fprintf(&b, "   - From review_cycles %d on, the review is narrowed: confirm (`metis findings resolve`, with the evidence below) or re-raise (`metis block ... --follow-on <f-id> --finding \"...\"`) the open findings; a new blocking finding only at P1, anything else is advisory\n", n)
		}
		b.WriteString("   - On pass, close findings you verified fixed with the evidence: `metis findings resolve <f-id> --commit <rev> --test <name>` or `--ref <file:line>` (a duplicate: `--duplicate-of <f-id>`). A note alone does not close a finding; a finding accepted as it stands is waived by a person (`metis findings waive`), not resolved\n")
		b.WriteString("7. **Report** — slice ID, verdict, findings (if any), what's next; facts only, short\n\n")
	}

	return strings.TrimSpace(b.String())
}

// allSections returns all instruction sections in assembly order.
func allSections(cfg *config.Config, repoRoot string) []string {
	sections := []string{sectionHeader(cfg)}

	// Overview is included at all levels — agents always need the full picture
	if ov := sectionOverview(cfg, repoRoot); ov != "" {
		sections = append(sections, ov)
	}

	sections = append(sections,
		sectionSessionProtocol(),
		sectionBranchCommit(cfg),
		sectionDoD(),
		sectionRoles(),
		sectionHotPaths(cfg),
		sectionScope(),
		sectionRouting(cfg),
		sectionTesting(cfg),
		sectionNonGoals(cfg),
		sectionConventions(cfg),
		sectionAccuracyRules(cfg),
		sectionReviewChecklist(cfg),
		sectionFeedbackLoop(),
		sectionToolingMap(),
	)
	return sections
}

// filteredSections returns sections filtered by risk level.
func filteredSections(cfg *config.Config, risk slice.Risk, repoRoot string) []string {
	sections := []string{sectionHeader(cfg)}

	// Overview is included at all risk levels
	if ov := sectionOverview(cfg, repoRoot); ov != "" {
		sections = append(sections, ov)
	}

	sections = append(sections,
		sectionSessionProtocol(),
		sectionBranchCommit(cfg),
		sectionDoD(),
		sectionRoles(),
	)

	if risk == slice.RiskMedium || risk == slice.RiskHigh {
		sections = append(sections, sectionHotPaths(cfg))
	}

	sections = append(sections, sectionScope())

	if risk == slice.RiskHigh {
		sections = append(sections, sectionRouting(cfg))
	}

	sections = append(sections, sectionTesting(cfg), sectionNonGoals(cfg), sectionConventions(cfg))

	if risk == slice.RiskMedium || risk == slice.RiskHigh {
		sections = append(sections, sectionAccuracyRules(cfg), sectionReviewChecklist(cfg))
	}

	if risk == slice.RiskHigh {
		sections = append(sections, sectionFeedbackLoop())
	}

	sections = append(sections, sectionToolingMap())
	return sections
}

func sectionHeader(cfg *config.Config) string {
	return fmt.Sprintf("# %s — Agent Contract\n\nThis contract governs all autonomous work in this repository.", cfg.Project.Name)
}

func sectionSessionProtocol() string {
	return "## Session Start Protocol\n\nEvery autonomous session begins by running `metis kickoff` from step 1.\nNo pasted prompt is needed. The CLI provides all context."
}

func sectionBranchCommit(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("## Branch & Commit Rules\n\n")
	fmt.Fprintf(&b, "- All work lands on the `%s` branch. Never commit to `%s`.\n", cfg.Project.IntegrationBranch, cfg.Project.ReleaseBranch)
	b.WriteString("- Use `metis commit` for all commits — it enforces format and strips attribution.\n")
	fmt.Fprintf(&b, "- Commit format: `%s`\n", cfg.Commits.Format)
	fmt.Fprintf(&b, "- Allowed prefixes: %s\n", strings.Join(cfg.Commits.Prefixes, ", "))
	b.WriteString("- Every commit subject contains the slice ID.\n")
	b.WriteString("- No AI attribution in commits (Co-Authored-By, Generated with, model names).")
	return b.String()
}

func sectionDoD() string {
	return `## Definition of Done

A slice is done only when ALL hold:
1. Implementation matches the brief in .metis/briefs/<slice-id>.md
2. Tests proportional to the testing rules exist and pass
3. ` + "`metis verify`" + ` is green, confirmed independently by the Reviewer
4. The Reviewer walked the checklist with no blocking findings
5. Ledger and brief are committed; commit subjects carry the slice ID`
}

func sectionRoles() string {
	return `## Roles

- **Coder** — implements one slice within its declared file scope; owns its tests
- **Reviewer** — reviews one slice against the checklist; re-runs verification independently; owns the sign-off
- **Human** — owns planning, scope conflicts, escalations, and release merges

Reviews are cross-vendor by default.`
}

func sectionHotPaths(cfg *config.Config) string {
	if len(cfg.HotPaths) == 0 {
		return "## Hot-Path Zones\n\n(None configured)"
	}
	var b strings.Builder
	b.WriteString("## Hot-Path Zones\n\nMistakes here are expensive. Treat any work touching these paths as high\nrisk: read surrounding code fully before editing, and declare the touch in\nyour brief — `metis log --validate` will surface it to the reviewer:\n")
	for _, p := range cfg.HotPaths {
		fmt.Fprintf(&b, "- %s\n", p)
	}
	return b.String()
}

func sectionScope() string {
	return `## Scope Discipline

- Before any code, commit a brief declaring file scope
- Implement only within declared files
- Genuinely-required out-of-scope fixes go in the brief's "Out-of-scope touches" section
- If the slice needs a non-goal item, or scope differs materially from the plan, stop and report`
}

func sectionRouting(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("## Model Routing\n\n")
	if len(cfg.Routing.High) > 0 {
		fmt.Fprintf(&b, "- High risk: %s\n", strings.Join(cfg.Routing.High, ", "))
	}
	if len(cfg.Routing.Medium) > 0 {
		fmt.Fprintf(&b, "- Medium risk: %s\n", strings.Join(cfg.Routing.Medium, ", "))
	}
	if len(cfg.Routing.Low) > 0 {
		fmt.Fprintf(&b, "- Low risk: %s\n", strings.Join(cfg.Routing.Low, ", "))
	}
	fmt.Fprintf(&b, "- Review: %s", cfg.Routing.Review)
	return b.String()
}

func sectionTesting(cfg *config.Config) string {
	if len(cfg.Testing) == 0 {
		return "## Testing Rules\n\n(None configured)"
	}
	var b strings.Builder
	b.WriteString("## Testing Rules\n\n")
	for _, r := range cfg.Testing {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	return b.String()
}

func sectionNonGoals(cfg *config.Config) string {
	if len(cfg.NonGoals) == 0 {
		return "## Non-Goals\n\n(None configured)"
	}
	var b strings.Builder
	b.WriteString("## Non-Goals (Do Not Implement)\n\n")
	for _, ng := range cfg.NonGoals {
		fmt.Fprintf(&b, "- %s\n", ng)
	}
	return b.String()
}

// sectionConventions renders the project's writing conventions for code
// comments and documents. Included at every risk level: verbosity is
// paid on every slice, not only risky ones.
func sectionConventions(cfg *config.Config) string {
	if len(cfg.Conventions) == 0 {
		return "## Conventions\n\n(None configured)"
	}
	var b strings.Builder
	b.WriteString("## Conventions\n\nHow code comments, briefs, reports, findings and docs are written:\n")
	for _, c := range cfg.Conventions {
		fmt.Fprintf(&b, "- %s\n", c)
	}
	return b.String()
}

func sectionAccuracyRules(cfg *config.Config) string {
	if len(cfg.AccuracyRules) == 0 {
		return "## Accuracy Rules\n\n(None configured)"
	}
	var b strings.Builder
	b.WriteString("## Accuracy Rules\n\nProject invariants that must never be violated:\n")
	for i, r := range cfg.AccuracyRules {
		fmt.Fprintf(&b, "%d. %s\n", i+1, r)
	}
	return b.String()
}

func sectionReviewChecklist(cfg *config.Config) string {
	var b strings.Builder
	b.WriteString("## Review Checklist\n\n")
	if len(cfg.ReviewChecklist) == 0 {
		b.WriteString("(None configured)\n")
	} else {
		b.WriteString("Walk in order; one-line verdict per item citing file:line evidence (a brief's `## Review` section replaces this list for its slice):\n")
		for i, item := range cfg.ReviewChecklist {
			fmt.Fprintf(&b, "%d. %s\n", i+1, item)
		}
	}
	b.WriteString("\nRecord every issue in one review — one `metis block` per blocking finding. A finding blocks only when it is one of:\n")
	for _, r := range cfg.Review.Reasons() {
		fmt.Fprintf(&b, "- %s\n", r)
	}
	b.WriteString("Anything else is an advisory (`metis findings record`).\n")
	if n := cfg.Review.NarrowAfterCycles(); n > 0 {
		fmt.Fprintf(&b, "\nFrom review_cycles %d on, a review is narrowed: confirm or re-raise the open findings; a new blocking finding only at P1; other new observations are advisories.\n", n)
	}
	return strings.TrimRight(b.String(), "\n")
}

func sectionFeedbackLoop() string {
	return `## Feedback Loop

- Every blocking review finding is logged via ` + "`metis block`" + `
- Findings tracked in .metis/findings.yaml
- Recurring failures graduate into new accuracy rules (` + "`metis rule promote`" + `)
- review_cycles per slice provides routing evidence
- Phase gates validate composed system behavior`
}

func sectionToolingMap() string {
	return `## Tooling Map

| Command | Purpose |
|---|---|
| ` + "`metis next`" + ` | Find active slice, role, required model |
| ` + "`metis kickoff`" + ` | Session protocol steps |
| ` + "`metis instructions --for <id>`" + ` | Risk-scaled contract for a slice |
| ` + "`metis brief <id> --write`" + ` | Generate brief template |
| ` + "`metis verify --pre`" + ` | Pre-flight verification |
| ` + "`metis verify --post`" + ` | Post-implementation verification |
| ` + "`metis verify --env`" + ` | Environment soundness check only |
| ` + "`metis interfaces`" + ` | Regenerate API summary |
| ` + "`metis commit -m \"...\"`" + ` | Commit with enforced format |
| ` + "`metis commit --brief`" + ` | Commit the brief |
| ` + "`metis commit --flip coded`" + ` | Flip coded and commit |
| ` + "`metis commit --flip reviewed --agent <slug>`" + ` | Flip reviewed and commit (identity required) |
| ` + "`metis block <id>`" + ` | Block a slice during review; again for each further blocking finding |
| ` + "`metis wait <id> --reason ... [--for 90m]`" + ` | Park a slice on something outside the repository (a lab run, an approval); ` + "`--clear`" + ` returns it |
| ` + "`metis archive`" + ` | Move done slices to archive |
| ` + "`metis check`" + ` | Validate config + ledger |
| ` + "`metis status`" + ` | One-line progress summary |
| ` + "`metis log <id> --validate`" + ` | Audit slice commits: format + scope vs brief (scope N/A for gates — inspect manually) |
| ` + "`metis findings record <id>`" + ` | Record advisory (non-blocking) observation |
| ` + "`metis findings resolve <f-id> --commit <rev> --test <name>`" + ` | Close a finding with the fix's evidence (or ` + "`--ref <file:line>`" + `; ` + "`--duplicate-of <f-id>`" + ` for a duplicate) |
| ` + "`metis findings waive <f-id> --reason ... --by <who>`" + ` | Accept a finding as it stands, on record (a person's decision; counted apart from fixes) |
| ` + "`metis config get <key>`" + ` | Read one config value |

Every read command accepts ` + "`-o json`" + `. When you need an exact value
(slice ID, agent slug, status), read the JSON field — never parse the
human-readable text.`
}

func sectionOverview(cfg *config.Config, repoRoot string) string {
	if cfg.Project.Overview == "" {
		return ""
	}

	overviewPath := filepath.Join(repoRoot, cfg.Project.Overview)
	data, err := os.ReadFile(overviewPath)
	if err != nil {
		return ""
	}

	content := strings.TrimSpace(string(data))
	if content == "" {
		return ""
	}

	return fmt.Sprintf("## Project Overview\n\nSource: `%s`\n\n%s", cfg.Project.Overview, content)
}
