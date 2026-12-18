# Workflow Guide

[Docs](README.md) / **Workflow** · [First slice](quickstart.md) · [Models](routing.md) · [Existing apps](#extending-adding-to-an-existing-app) · [Recovery](troubleshooting.md)

> **Audience:** human developers. This is your guide from first idea to
> shipping code. What agents do inside each session is
> [protocol.md](protocol.md); the full flag reference is [cli.md](cli.md).

## From intent to review

Metis separates work into two clearly distinct phases:

1. **Planning** happens once per phase. Agree on outcomes, dependencies,
   architecture and the evidence required at the gate.
2. **Execution** happens one slice at a time. Write the detailed brief
   when its prerequisites are real, implement it and review the result.

The two regimes meet at the **ledger**: planning fills it, execution drains it.

---

## Source of Truth

Use each record to answer a different question:

| Level | Artifact | Who owns it |
|---|---|---|
| Intent | `OVERVIEW.md` | Human (updated when requirements change) |
| Decisions | `.metis/adr/NNNN-*.md` | Human (created during planning, per phase) |
| How | `.metis/plans/phase-N.md` | Agent-generated from overview, human-approved |
| Dispatch | `.metis/slices.yaml` | Derived from plan via `metis seed` |
| Scope | `.metis/briefs/<id>.md` | Briefer, or coder when combined |
| Observed behaviour | Code, tests and verification logs | Coder demonstrates; reviewer checks |

When the code and plan disagree, establish what the code does and what
the plan requires. A bug goes to the coder, a contract defect goes to the
briefer, and a change of intent goes to a human. [Examples](routing.md#when-review-sends-work-back).

---

## Greenfield: Building a New App

```
OVERVIEW.md (you write the full application spec)
    ↓ agent-assisted planning, one phase at a time
.metis/plans/phase-N.md + .metis/adr/NNNN-*.md
    ↓ metis seed
.metis/slices.yaml → agents execute → code
```

### Step 1: Write the OVERVIEW

The OVERVIEW describes the full application: what it does, its architecture,
constraints, non-goals, and a rough sketch of all phases. This is the
document you hand to an agent when you say "plan Phase 1."

Use the [overview template](templates.md#template-overviewmd) for structure
guidance. `metis init` writes a local copy to `.metis/templates/overview.md`.

### Step 2: Initialize and configure

```bash
git init -b dev
metis init --auto-mode step

# Configure via the CLI — no YAML editing needed:
metis config set project.overview OVERVIEW.md
metis config set commands.verify "go test ./..."
metis config set agents.claude-code/opus.surface claude-code
metis config set agents.claude-code/opus.model opus
metis config set agents.claude-code/opus.label "Claude Code (Opus)"
metis config set routing.roles.planner claude-code/opus
metis config set routing.roles.coder claude-code/opus
metis config set routing.roles.reviewer human
metis config set routing.review cross-vendor

metis surface generate
metis check
```

Use your own verification command and make sure it runs successfully on
the baseline. Review and commit the setup and overview. To split brief
writing from coding, [add a briefer](routing.md).

### Step 3: Plan one phase at a time

`metis plan phase-0` prints a planner prompt. `metis plan phase-0 --launch`
runs it. Review `.metis/plans/phase-0.md` before seeding. Alternatively,
write the following by hand:
- A structured plan file (`.metis/plans/phase-0.md`) — use `.metis/templates/plan.md` as the format
- ADRs for binding decisions (`.metis/adr/0001-*.md`) — use `.metis/templates/adr.md` as the format

The plan file follows the workstream format that `metis seed` parses — the
same shape as the shipped template (`.metis/templates/plan.md`):

```markdown
---
type: plan
phase: 0
title: Foundation
status: approved
---

# Phase 0 — Foundation

## Workstream 0.1: Project scaffold

- **Risk:** high
- **Stage:** foundation

Tasks:
- Initialize project structure
- Set up build/test/lint pipeline

Acceptance criteria:
- [ ] Project compiles
- [ ] metis verify passes
```

The phase number comes from the frontmatter (or a `# Phase N` heading);
workstream headings work at `##` or `###` depth.

### Step 4: Seed the ledger

```bash
metis seed .metis/plans/phase-0.md --dry-run
metis seed .metis/plans/phase-0.md
metis check
git status --short
```

Review the resolved assignments, then commit the plan and seeded state.
`metis next` should name `phase-0-ws-0.1`. To add a phase gate, include
`## Phase Gate` with measurable criteria in the plan before seeding.

### Step 5: Cold-start (Phase 0)

The first slices in a greenfield project create the things later slices read:

| Slice | Purpose | Why first |
|---|---|---|
| `phase-0-ws-0.1` | Project scaffold + verify gate | Makes `metis verify` meaningful |
| `phase-0-ws-0.2` | Core interfaces + ADRs | Makes `metis interfaces` meaningful |
| `phase-0-ws-0.3` | Domain model | Gives later slices real types to consume |

Each completed brief becomes archaeology for the next slice — the corpus
grows itself.

### Step 6: Execute, then plan the next phase

```bash
metis auto --dry-run
metis auto --step --max-slices 1
metis next
```

With the example configuration the run stops for human review.
[Inspect and sign off](protocol.md#step-6b-reviewer-flow). Once the phase
is complete, use `metis plan phase-1`. Review the draft, then preview
`metis seed .metis/plans/phase-1.md --dry-run`. Use `--append` when
adding new slices alongside existing entries.

The hybrid approach: sketch all phases in the OVERVIEW upfront, but plan
each phase in detail only when you're about to execute it.

---

## Extending: Adding to an Existing App

Start on the integration branch with a clean tree. If Metis is new to
the project, [configure it first](../README.md#quick-start). Check existing
`AGENTS.md` and `CLAUDE.md` before regenerating adapters. Run
`metis verify --pre` to establish the baseline.

### Step 1: Update the OVERVIEW

Add the new requirements to OVERVIEW.md. This keeps it as the single source
of intent for the full application.

### Step 2: Plan the change

Ask an agent to plan the new work from the updated OVERVIEW:

```bash
# Agent produces .metis/plans/payments-plan.md
metis seed .metis/plans/payments-plan.md --append
```

Or add individual slices for reactive work. These examples use your
configured coder and reviewer. Unplanned work is manual by default.

```bash
# Bug fix (jumps the queue at p0)
metis add fix --title "Race condition in checkout" \
  --priority p0 --risk high

# Tech debt (runs when nothing urgent)
metis add debt --title "Replace hand-rolled errors" \
  --priority p3 --risk low
```

### Step 3: Execute

Same as greenfield — agents run `metis kickoff` and the dispatch algorithm
handles priority, ordering, and blocked dependencies.

---

## When the OVERVIEW Changes

Requirements change. The OVERVIEW is a living document. The rule is:
**update the OVERVIEW first, then reconcile forward.**

```bash
# 1. Edit OVERVIEW.md with new/changed requirements
vim OVERVIEW.md

# 2. Metis detects the drift
metis check
# WARNING: OVERVIEW has changed since last planning cycle. Consider: metis recon

# 3. Create a reconciliation slice
metis recon

# 4. The recon agent reads the changes and:
#    - Identifies affected pending slices
#    - Proposes edits, skips, or new slices
#    - Updates plan docs and ADRs
#    - Never touches completed/archived work
```

Completed work is **never rewritten** — always fix forward.

---

## Ongoing Maintenance

Metis handles the full SDLC, not just feature building:

| Scenario | How |
|---|---|
| Bug report | `metis add fix --priority p0 --risk high ...` |
| Tech debt | `metis add debt --priority p3 ...` |
| Refactoring | `metis add refactor ...` |
| Dependency updates | `metis add chore --risk low ...` |
| Security fix | `metis add security --risk high ...` |
| Code removal | `metis add remove ...` |
| Phase validation | `metis add gate ...` |
| OVERVIEW changed | `metis recon` |

---

## The Execution Loop (What Agents Do)

Every agent session follows the same protocol:

1. Run `metis kickoff`
2. Establish state (branch, tree, orientation)
3. Find active slice (`metis next`)
4. Self-identify and match required model
5. Read instructions (`metis instructions --for <id>`)
6. Pre-flight (`metis verify --pre`)
7. Execute the assigned Briefer, Coder or Reviewer flow
8. Report

This is fully documented in [protocol.md](protocol.md).

---

## Driving Sessions: by Hand or with `metis auto`

Between "coded" and "reviewed" three steps are mechanical: reading
`metis next` and switching to the right agent, writing the reviewer's
prompt, and waiting for a flip or a block. Metis does each, in layers:

```bash
metis handoff            # 1. the prompt for the next session — paste it into the agent it names
metis launch             # 2. run that session headless, with that prompt
metis auto               # 3. loop sessions until a slice needs a person
```

`metis auto` never owns the agent: each session is the agent's own CLI,
started headless with one prompt (`agents.<slug>.launch`), and the ledger
is the only state — kill it at any point and a person can continue by
hand. It stops on rules, not judgment: a review-cycle cap, a re-raised
finding, a growing finding count, a P1, an agent asking for a person
(`metis wait <id> --human`), a broken environment, a scope violation, a
budget. Stops that require attention can write
`.metis/runs/<slice>/auto/escalation.md`. Some also park the slice.
See the [stop table](commands.md#metis-auto) before clearing a wait.
Planning and gates stay human-led by default.

How far one run goes is a mode, chosen at `metis init` (default `step`:
one slice per run) and overridable per phase and per slice, in either
direction:

```bash
metis mode --phase phase-9 auto          # phase 9 unattended from now on
metis mode phase-9-ws-9.4 manual         # except this slice: I drive it
metis auto                               # runs phase 9, stops before 9.4 and at the gate
metis auto --slice phase-9-ws-9.4 --mode auto   # this run only: that slice, unattended
```

With `auto.branch: slice` (the default) each slice's work lands on
`auto/<slice-id>` and reaches the work branch only once reviewed. See
[commands.md](commands.md#metis-auto) for the stop rules and
[configuration.md](configuration.md#auto) for the settings.

---

## When Plans Change Mid-Execution

- **Completed slices:** immutable (archived, never modified)
- **Pending slices:** can be edited: `metis edit <id> --title "..." --risk high`
- **New work:** additive: `metis add` or `metis seed --append`
- **Abandoned work:** retired: `metis remove <id> --reason "descoped"` (skip is for work deliberately marked done without implementation)
- **Always validate:** `metis check` after any batch of changes

The ledger is the single dispatch truth. The plan file is frozen intent.
When reality diverges, update the ledger and file a `recon` slice if the
drift is significant enough to warrant re-aligning documentation.
