# Connect agents and choose models

[Docs](README.md) / **Routing** · [Full schema](configuration.md#routing) · [Run sessions](commands.md#metis-auto)

**Routing chooses who works. Mode chooses how far Metis runs.** Changing
`auto.mode` does not replace a reviewer. Changing `routing.roles.coder`
does not launch a session.

## One agent and a human reviewer

Start here if you already use Claude Code and want to review the first
changes yourself. In an initialised project, `human` already exists.
`builder` is a local name you choose. `sonnet` must be available to your CLI.

```bash
metis config set agents.builder.surface claude-code
metis config set agents.builder.model sonnet
metis config set agents.builder.label "Sonnet via Claude Code"
metis config set routing.review cross-vendor
metis config set routing.roles.coder builder
metis config set routing.roles.reviewer human
metis surface generate
metis check
```

In a new project with no briefer, `builder` writes the brief and implements
it. A human role makes `auto` stop before that session. Read the prompt
with `metis handoff`, inspect the commits and [perform the review](protocol.md#step-6b-reviewer-flow).
If you started from the demo, `human` is still your briefer as well.

## Separate planning, briefing, coding and review

Here is a complete routing example for a Go repository. Merge the relevant
keys into `.metis/project.yaml`, keeping other project settings. Use model
names supported by your installed tools. `metis check` validates references;
it cannot tell whether your account has access to a model.

```yaml
version: 1
project:
  name: shop
  overview: OVERVIEW.md
  integration_branch: dev
  release_branch: main
commands:
  verify: go test ./...
agents:
  architect: {surface: claude-code, model: opus, label: Phase planner}
  writer: {surface: claude-code, model: sonnet, label: Brief author}
  builder: {surface: claude-code, model: haiku, label: Implementation}
  auditor: {surface: codex, model: gpt-5-codex, label: Independent review}
  human: {surface: human, model: human, label: Human}
routing:
  roles:
    planner: architect
    briefer: writer
    coder: builder
    reviewer: auditor
  by_risk:
    high:
      coder: writer
      briefer: architect
  review: cross-vendor
auto:
  mode: step
  by_risk:
    high: manual
```

| Work | Who briefs | Who codes | Who reviews | Default loop behaviour |
|---|---|---|---|---|
| Low or medium risk | `writer` | `builder` | `auditor` | Complete one slice |
| High risk | `architect` | `writer` | `auditor` | Stop for manual dispatch |
| Low risk with `Reviewer: human` in the plan | `writer` | `builder` | `human` | Stop before review |

`architect` plans the whole phase, before any slice has a risk. Use
`metis plan phase-1` to print its prompt. `--dry-run` previews the
launcher; `--launch` starts it. Review the draft, resolve decisions and
commit the approved plan yourself. [Seed and run it](workflow.md#step-4-seed-the-ledger).

### Which setting wins?

For **who**: an explicit slice assignment, then `routing.by_risk.<risk>`,
then `routing.roles`, then applicable legacy risk lists for coding and
review. Only a configured briefer creates a separate briefing session.

For **how far**: slice mode, phase mode, `auto.by_risk`, project mode,
then `step`. `--step` overrides the project level for one invocation.
Use `--max-slices 1` for a hard limit on completed slices.

**Example:** changing `routing.by_risk.high.coder` affects newly assigned
work. `seed` and `add` record assignments in the ledger. Changing risk
later does not replace a pinned coder. To change one pending slice:

```bash
metis show phase-1-ws-1.1
metis edit phase-1-ws-1.1 --coder writer --reviewer human
metis mode phase-1-ws-1.1 manual
metis check
metis handoff phase-1-ws-1.1
```

`routing.review` is a policy. `routing.roles.reviewer` is a slug.
With `cross-vendor`, Metis rejects identical coder and reviewer slugs
and warns about shared surfaces. Two slugs do not prove independent
providers. Choose distinct tools and models if that matters for your review.
`self` explicitly allows the same slug.

## Check the handoff before spending tokens

After committing settings and seeding work, compare these views:

```bash
metis next -o json
metis mode
metis handoff
metis launch --dry-run
metis auto --dry-run
```

1. Match `role` and `agent_slug` to the intended assignment.
2. Read the prompt. A brief already committed at `HEAD` usually means
   the coder is next, even when a briefer is configured.
3. Check the executable and model in the launch preview. For `human`,
   use the printed handoff instead.
4. Check whether the loop would stop. `manual`, `planning` and `gate`
   can prevent automatic execution even when `launch` has a valid command.

`launch` runs one session with the configured executable, so it must be
on PATH, authenticated and able to run Git and Metis without interaction.
For other tools, set an argument list under `agents.<slug>.launch`.
See [launchers, rate limits and remote checkouts](configuration.md#agents).

## When review sends work back

| Problem | Command | Next action |
|---|---|---|
| Implementation violates the brief | `metis block feat-0001 --finding "Missing test for 101"` | Coder fixes the finding, then re-review |
| Brief lacks a required case | `metis block feat-0001 --brief --finding "Specify 101"` | Briefer commits a changed brief, then coder |
| Product decision needed | `metis wait feat-0001 --human --reason "Clamp or reject?"` | Human records the decision and clears the wait |
| Useful non-blocking suggestion | `metis findings record feat-0001 --finding "Name the upper bound"` | Record advice without resetting the slice |

Review `metis findings --stats` for first-pass rates and brief defects.
For automatic sessions `.metis/runs/auto.jsonl` records role, model,
duration and outcome. Compare complete slices, including retries and
rework. Metis does not infer a provider bill from these events.
