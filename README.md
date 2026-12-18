# Metis

[![CI](https://github.com/techspeque/metis/actions/workflows/ci.yml/badge.svg)](https://github.com/techspeque/metis/actions/workflows/ci.yml)
[![Coverage](https://raw.githubusercontent.com/techspeque/metis/badges/.badges/main/coverage.svg)](https://raw.githubusercontent.com/techspeque/metis/badges/.badges/main/coverage.svg)
[![Release](https://img.shields.io/github/v/release/techspeque/metis)](https://github.com/techspeque/metis/releases/latest)
[![Go Report Card](https://goreportcard.com/badge/github.com/techspeque/metis)](https://goreportcard.com/report/github.com/techspeque/metis)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

**Give coding agents one change at a time, with a written scope and a separate review.**

Metis is a CLI that coordinates coding sessions through Git. It tells the
next agent what to work on, checks which files changed, runs your test
command and records the review. Close the terminal, switch models or hand
the project to a teammate. The next session picks up from the repository.

[Install](#install) · [Try a complete slice without AI](docs/quickstart.md) · [Connect models](docs/routing.md) · [All docs](docs/README.md)

## What does it look like?

Imagine adding a percentage field. One decision is whether `101` should
be rejected or saved as `100`. Resolve that before anyone writes code.
The **brief** records the answer, which files may change and how to test it.
That reviewable unit of work is a **slice**.

```console
$ metis next
Active slice: phase-1-ws-1.1
  Title:          Clamp an integer percentage
  Type:           feat
  Priority:       p2
  Risk:           low
  Stage:          core
  Role:           Reviewer
  Required model: human (Human)
  …
$ metis log phase-1-ws-1.1 --validate
  …
Scope: all touched files within owned_paths
Scope contract (parsed owned_paths): clamp.py, test_clamp.py
Verdict: PASS
```

The audit checks scope and commit format. **The reviewer still decides
whether the behaviour is correct.** If the implementation rejects `101`,
send it back to the coder. If the brief never specified that case, send
it back to the briefer. If the product decision is open, ask a person.

## Install

You need Git and the tools your project uses to build and test. To launch
an agent, install and sign in to its CLI separately. The walkthrough uses
only Git, a shell, Python 3 and Metis.

**macOS or Linux**

```bash
curl -fsSL https://raw.githubusercontent.com/techspeque/metis/main/scripts/install.sh | bash
```

**Windows PowerShell**

```powershell
irm https://raw.githubusercontent.com/techspeque/metis/main/scripts/install.ps1 | iex
```

Open a new terminal and run `metis version`. Both installers check the
release checksum. Prefer a manual download? Get the archive for your
OS and architecture from [Releases](https://github.com/techspeque/metis/releases/latest).

<details>
<summary>Install locations, pinning a version, Go and source builds</summary>

The defaults are `~/.local/bin` on macOS/Linux and
`%LOCALAPPDATA%\Programs\metis` on Windows. Set `METIS_INSTALL_DIR` to
choose another directory or `METIS_NO_MODIFY_PATH=1` to manage PATH
yourself. Set `METIS_VERSION` to a release tag to pin a version:

```bash
curl -fsSL https://raw.githubusercontent.com/techspeque/metis/main/scripts/install.sh | METIS_VERSION=v0.0.27 bash
```

With Go:

```bash
go install github.com/techspeque/metis/cmd/metis@latest
```

From source:

```bash
git clone https://github.com/techspeque/metis.git
cd metis
go build -o metis ./cmd/metis
```

See [troubleshooting](docs/troubleshooting.md) if you have multiple
installations or the shell still finds an older version.
</details>

## Quick start

**Just exploring?** [Run the five-step walkthrough](docs/quickstart.md).
It takes you from an empty directory to an archived slice, including the
implementation, test and review commands. No API keys required.

**Joining a Metis project?** From the checkout, inspect it before changing anything:

```bash
metis check
metis progress phase
metis next
metis handoff
```

`handoff` prints the prompt for the next session. It needs an active slice.
`launch --dry-run` previews the command for a launchable agent.

**Adding Metis to your own project?** Start with a clean Git tree.
`init` writes project files including `AGENTS.md` and `CLAUDE.md`, so
review existing instructions first. This example assumes a Go project
with a new `dev` branch, Claude Code for implementation and you for review.

```bash
git switch -c dev
metis init --auto-mode manual
metis config set commands.verify "go test ./..."
metis config set agents.builder.surface claude-code
metis config set agents.builder.model sonnet
metis config set agents.builder.label "Sonnet via Claude Code"
metis config set routing.roles.coder builder
metis config set routing.roles.reviewer human
metis surface generate
metis check
git status --short
```

Replace `go test ./...` with your real test command. If `dev` exists,
switch to it instead of creating it. Review and commit the setup, then
try one small task:

```bash
metis add fix --title "Reject an empty order" --risk low
metis next
metis handoff
```

Give the prompt to the assigned coding agent. When it finishes, run
`metis next` again. [Review the change](docs/quickstart.md#5-reviewer-inspect-the-change-and-close-the-slice)
using the ID it reports. For automated work, [seed a plan](docs/workflow.md)
instead: the loop stops on unplanned work by default.

## Choose who does the work

| When | Role | What it hands over |
|---|---|---|
| Once per phase | Planner | Workstreams, decisions and a proposed phase gate for human approval |
| Before each slice | Briefer | A committed contract based on the code as it stands today |
| During implementation | Coder | Scoped commits and a passing verification run |
| Before completion | Reviewer | A verdict or specific findings for the next session |

Use the same model for several roles or assign a different one to each.
Without a dedicated briefer the coder writes the brief. You can also write
plans yourself. [See the routing recipes](docs/routing.md) for role defaults,
risk overrides and independent review.

## Choose how far to run

| I want to… | Command |
|---|---|
| Copy the next prompt into my own session | `metis handoff` |
| Start one agent and return | `metis launch` |
| Preview the loop or see why it would stop | `metis auto --dry-run` |
| Complete at most one slice, including rework | `metis auto --step --max-slices 1` |
| Continue until the next gate or an earlier stop | `metis auto --mode auto --until gate` |
| Understand the last stop | `metis auto --status` |

`metis mode` shows which settings apply. A specific slice, phase or risk
can override the project mode. A role assigned to a human always needs a
person. [How to resume a stopped run →](docs/troubleshooting.md)

## Documentation

| Start here | Go deeper |
|---|---|
| [First slice](docs/quickstart.md) | [Agent session protocol](docs/protocol.md) |
| [Project workflow](docs/workflow.md) | [Plan, brief and gate templates](docs/templates.md) |
| [Models and routing](docs/routing.md) | [Configuration reference](docs/configuration.md) |
| [Command guide](docs/commands.md) | [CLI flags and JSON](docs/cli.md) |
| [Troubleshooting](docs/troubleshooting.md) | [Contributing](CONTRIBUTING.md) |

Offline, use `metis help`, `metis help auto` or `metis help config set`.

## License

[MIT](LICENSE)
