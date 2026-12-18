# Metis

[![CI](https://github.com/techspeque/metis/actions/workflows/ci.yml/badge.svg)](https://github.com/techspeque/metis/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/techspeque/metis/badges/.badges/main/coverage.svg)](https://raw.githubusercontent.com/techspeque/metis/badges/.badges/main/coverage.svg)
[![Release](https://img.shields.io/github/v/release/techspeque/metis)](https://github.com/techspeque/metis/releases/latest)
[![Go Report Card](https://goreportcard.com/badge/github.com/techspeque/metis)](https://goreportcard.com/report/github.com/techspeque/metis)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

> The meta-harness that orchestrates AI coding agents.

Metis is a Go CLI that replaces ad-hoc agent management with deterministic,
bounded, independently-reviewed units of work — across any technology stack,
any agent surface (Claude Code, opencode, Codex, or others), with the human
retaining ownership of planning, escalations, and releases.

## The Problem

AI coding agents are individually capable but systemically undisciplined.

A single long agent session **drifts**: it loses scope, re-explores code it
already understood, fixes things it was not asked to fix, marks its own
homework, and quietly works around contradictions instead of surfacing them.

At scale — a real project with multiple phases, multiple agents, multiple
review cycles — the failure modes compound:

- **Scope creep:** agents "helpfully" edit files they weren't asked to touch
- **Hallucinated interfaces:** agents invent plausible-but-wrong signatures
- **Self-review:** the agent that wrote the code cannot objectively evaluate it
- **Lost context:** each session re-discovers what prior sessions already established
- **Mechanical errors:** walking YAML lists, comparing slugs, evaluating booleans — agents fumble these reliably
- **No accountability:** who coded what, who reviewed it, was scope respected, did the pieces compose?

The manual workaround is a harness: Python scripts, Makefiles, copy-paste
protocols, markdown ledgers. This works but is fragile — agents forget steps,
skip the protocol, and make mistakes in the mechanical parts.

## The Insight

**Everything an agent fumbles should be deterministic tooling, not agent judgment.**

Agents are good at coding, reading code, pattern recognition, and test writing.
Agents are bad at process: sequencing, scope discipline, self-review, and
mechanical precision.

Metis is the **meta-harness** — a single binary that replaces scattered manual
process with deterministic enforcement:

| Concern | Without Metis | With Metis |
|---|---|---|
| "What should I work on?" | Agent reads a YAML list (fumbles) | `metis next` (deterministic) |
| "What are the rules?" | Agent reads long AGENTS.md (skips sections) | `metis instructions --for <id>` (risk-scaled) |
| "Is the environment broken?" | Agent guesses, "fixes" non-broken code | `metis verify` (distinct exit codes) |
| "Am I the right agent?" | Agent self-assesses (unreliable) | Protocol enforces slug match |
| "Did I stay in scope?" | Agent hopes so | Brief declares scope, reviewer measures |
| "Is this done?" | Agent says "looks good to me" | Cross-vendor review against fixed checklist |
| "What keeps going wrong?" | Nobody tracks | Findings → rules → prevention |

### Why "Meta"

- **Project-agnostic:** works for Go, Rust, Python, TypeScript — any stack with a build command
- **Agent-agnostic:** works with Claude Code, opencode, Codex, or any future surface
- **Portable:** one binary, `metis init` in any repo, agents self-govern via the protocol
- **Self-correcting:** recurring review failures graduate into permanent rules
- **Observable:** progress, findings, review cycles — data replaces vibes

The human retains what humans are good at: planning, architecture, priorities,
judgment calls. Agents do what agents are good at: writing code fast, within
declared bounds, subject to independent review.

## Two Personas, One Binary

Metis serves two users with deliberately different experiences:

| | **Human developer** | **Agent** |
|---|---|---|
| Works across | many projects (workspace registry, `-w` flag) | the current repo only |
| Entry point | `metis init`, then planning | `metis kickoff`, every session |
| Reads | dashboards (`status`, `progress`, `findings`) | `-o json` fields, never formatted text |
| Changes config | `metis config set` | reads via `metis config get` |
| Owns | OVERVIEW, plans, priorities, releases | one slice at a time, within a committed brief |
| Guide | [docs/workflow.md](docs/workflow.md) | [docs/protocol.md](docs/protocol.md) |

The boundary is enforced, not aspirational: agents resolve the project from
their working directory (the workspace registry can never redirect them),
every value an agent needs is a JSON field, and every state transition an
agent makes is an atomic commit.

## How It Works

```
OVERVIEW.md (you write the spec)
    ↓ agent plans one phase at a time
.metis/plans/ + .metis/adr/
    ↓ metis seed
slices in the ledger
    ↓ metis kickoff (agent self-governs)
brief → implement → verify → flip coded
    ↓ different agent reviews
checklist → pass/block → findings → rules
    ↓ repeat
working software, one bounded slice at a time
```

The human launches agent sessions. Each agent runs `metis kickoff`, gets told
exactly which slice to work on, reads the risk-scaled instructions, and
executes within declared scope. A different agent reviews. Blocking findings
feed back into the rules. The system gets better over time.

For separate planning and specification sessions, configure
[role defaults](docs/configuration.md#optional-role-defaults). `metis plan phase-1`
prepares a phase draft prompt for human review. After seeding, manual and
automatic dispatch can send each slice to a briefer, then a coder, then
an independent reviewer. Projects without a briefer keep the two-role flow.

## Install

### Install script (Linux / macOS)

```bash
curl -fsSL https://raw.githubusercontent.com/techspeque/metis/main/scripts/install.sh | bash
```

The script detects your OS and architecture, downloads the latest release,
verifies its checksum, installs to `~/.local/bin`, and adds that directory to
your PATH in the right shell profile (bash, zsh, or fish) if it isn't there
already. Overrides:

| Variable | Effect |
|---|---|
| `METIS_VERSION` | Install a specific version (e.g. `v0.0.2`) instead of the latest |
| `METIS_INSTALL_DIR` | Install somewhere other than `~/.local/bin` |
| `METIS_NO_MODIFY_PATH=1` | Never touch shell profile files |

### Install script (Windows)

```powershell
irm https://raw.githubusercontent.com/techspeque/metis/main/scripts/install.ps1 | iex
```

Works in Windows PowerShell 5.1 and PowerShell 7, and needs nothing else:
no administrator rights, no package manager, no Go toolchain. The script
downloads the latest release for your architecture, verifies its checksum,
installs `metis.exe` under `%LOCALAPPDATA%\Programs\metis`, and adds that
directory to your user PATH (open a new terminal afterwards). Requests go
through the system proxy. The same overrides apply as environment
variables: `METIS_VERSION`, `METIS_INSTALL_DIR`, `METIS_NO_MODIFY_PATH=1`.

Metis runs a project's `commands.verify` under `sh -c` on Linux and macOS;
on Windows it uses the bash that Git for Windows installs when present, so
the same verify line works on every machine, and `cmd /C` otherwise. A
project written for PowerShell sets `commands.shell` — see
[configuration](docs/configuration.md#commands).

### With Go

```bash
go install github.com/techspeque/metis/cmd/metis@latest
```

### From source

```bash
git clone https://github.com/techspeque/metis.git
cd metis
go build -o metis ./cmd/metis
```

## Quick Start

```bash
# 1. Initialize (scaffolds .metis/, adapters, and templates)
git init my-project && cd my-project
metis init

# 2. Agents only work on the integration branch — create it
git checkout -b dev

# 3. Configure — no YAML editing; at least two agents for cross-vendor
#    review (or 'metis config set routing.review self' for single-agent)
metis config set project.overview OVERVIEW.md
metis config set commands.verify "go test ./..."   # a green run is reused for the same tree; --force re-runs
metis config set agents.claude-code/opus.surface claude-code
metis config set agents.claude-code/opus.model opus
metis config set agents.claude-code/opus.label "Claude Code (Opus)"
metis config set agents.opencode/opus.surface opencode
metis config set agents.opencode/opus.model opus
metis config set agents.opencode/opus.label "opencode (Opus)"
metis surface generate   # refresh adapters after config changes
metis check              # green = ready

# 4. Write OVERVIEW.md (structure: .metis/templates/overview.md), then ask
#    an agent to plan Phase 0 using .metis/templates/plan.md, and seed it
metis seed .metis/plans/phase-0.md --dry-run
metis seed .metis/plans/phase-0.md
```

Each agent session runs `metis kickoff` and the protocol handles everything
from there.

See [docs/workflow.md](docs/workflow.md) for the full workflow guide.

## Project Layout

After `metis init`:

```
your-project/
├── OVERVIEW.md             # Application spec (you maintain this)
├── .metis/
│   ├── project.yaml        # Configuration (managed via `metis config`)
│   ├── slices.yaml         # Active ledger
│   ├── slices-done.yaml    # Archive
│   ├── briefs/             # Per-slice scope contracts
│   ├── plans/              # Implementation plans (per phase)
│   ├── adr/                # Architecture Decision Records
│   ├── templates/          # Document templates (for agents)
│   ├── findings.yaml       # Review findings
│   └── runs/               # Verification logs (gitignored)
├── CLAUDE.md               # Surface adapter (generated)
├── AGENTS.md               # Governance + full agent contract (generated)
└── opencode.json           # Surface adapter (generated)
```

### The two configurations

| File | Scope | Committed | How you change it |
|---|---|---|---|
| `.metis/project.yaml` | This project | yes | `metis config set` (agents and humans alike) |
| `~/.metis/config.yaml` | You, across projects | no | `metis workspace …` commands |

The project config is versioned, commented YAML — reviewable in diffs like
any other file — but you never need to open it: `metis config view/get/set`
is the interface, for humans, agents, and tooling alike. The user config is
the per-user workspace registry, so humans working across many projects can
target any registered project from anywhere (`metis workspace use <name>`,
`metis -w <name> status`). Inside a repo, the repo always wins — agents are
unaffected. See [docs/commands.md](docs/commands.md#workspaces).

> Upgrading from ≤ v0.0.4? Projects with a root `metis.yaml` keep working
> with a deprecation warning; `metis init` migrates the file to
> `.metis/project.yaml` in place.

## Core Principles

1. **Plan once, execute many** — agents don't re-plan mid-flight
2. **One active slice at a time** — deterministic dispatch, not agent judgment
3. **Two lanes plus a human** — Coder implements, Reviewer checks, Human owns planning
4. **Scope is a written contract** — brief before code, reviewer measures against it
5. **Reality beats documents** — code > contract > plans
6. **Risk scales effort** — reading depth and model routing adapt to risk
7. **Determinism for things agents fumble** — no YAML walking, no slug matching by agents
8. **The system self-corrects** — findings become rules, data drives routing
9. **Technology agnosticism** — configured commands, not framework coupling
10. **Full SDLC** — features, bugs, refactoring, deletions, maintenance

## Documentation

| Document | Audience | Content |
|---|---|---|
| [docs/workflow.md](docs/workflow.md) | Human | Workflow guide — greenfield, extending, reconciliation |
| [docs/protocol.md](docs/protocol.md) | Agent | Session protocol — kickoff, coder/reviewer flows, hard rules |
| [docs/cli.md](docs/cli.md) | Both | Full CLI reference — every command, flag, and who uses it |
| [docs/commands.md](docs/commands.md) | Both | Task-oriented command guide with examples |
| [docs/configuration.md](docs/configuration.md) | Human | `.metis/project.yaml` schema — every field, defaults, examples |
| [docs/templates.md](docs/templates.md) | Agent | Template system — the structured document formats |

## License

MIT
