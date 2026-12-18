# CLI Reference

[Docs](README.md) / **CLI** · [Setup](#project--user-setup) · [Dispatch](#dispatch--orientation) · [Sessions](#auto) · [Work](#work-management) · [Review](#slice-lifecycle) · [Verification](#verification) · [Settings](#configuration--rules)

Run `metis help <command>` or `metis help <command> <subcommand>` for
examples matching your installed version. In this reference `<id>` is a
value to replace, not a literal argument. `—` under JSON means use text
or the exit status rather than expecting a structured response.

> **Audience:** both personas. Every command, subcommand, and flag, with who
> uses it. For task-oriented guidance see [commands.md](commands.md); for
> the agent protocol see [protocol.md](protocol.md).

**Audience legend** — *Human*: the developer driving the project. *Agent*:
referenced by the generated protocol (`kickoff`, instructions, templates).
*Both*: appears in both worlds.

## Global Flags

Available on every command.

| Flag | Values | Audience | Description |
|---|---|---|---|
| `-o, --output` | `text` (default), `json` | Both | Output format. Resolution: flag → `METIS_OUTPUT` env → text. Agents always pass `-o json` when reading values. |
| `-w, --workspace` | registered name | Human | Explicit flag → `METIS_WORKSPACE` → checkout → active workspace. Agents should use the checkout without overrides. |
| `-h, --help` | | Both | Help for any command. |
| `--version` | | Both | Version one-liner (see also `metis version`). |

## Dispatch & Orientation

| Command | Flags | JSON | Audience |
|---|---|---|---|
| `metis next` | `--quiet` (print only the slice ID) | ✓ | Agent, Both |
| `metis status` | — | ✓ | Both |
| `metis list` | `--type <worktype>` · `--priority <p0-p3>` · `--status <pending\|coding\|reviewing\|done\|rework>` | ✓ | Human |
| `metis show <id>` | — | ✓ | Human |
| `metis progress [stats\|stage\|phase]` | view; default `stage` · `summary` = `stats` | ✓ | Human |

`next -o json` fields: `active`, `id`, `title`, `type`, `priority`, `risk`,
`stage`, `role`, `agent_slug`, `agent_label`, `plan`, `plan_section`,
`review_cycles`, `reading_rule`, `template` (the handoff template),
`auto` (`ok` or the metis auto stop rule that would fire), `auto_mode`,
`auto_mode_source`, `waiting`. `active: false` means nothing is dispatchable.
Check `waiting` and unresolved dependencies. Optional fields can be absent.

## Auto

| Command | Flags | JSON | Audience |
|---|---|---|---|
| `metis plan phase-N` | `--launch` · `--dry-run` | ✓ | Human |
| `metis handoff [<id>]` | `--role <briefer\|coder\|reviewer>` · `--template <brief\|code\|rework\|review\|re-review\|gate-review>` | ✓ | Human |
| `metis launch [<id>]` | `--dry-run` · `--role` · `--template` | ✓ | Human |
| `metis auto` | `--until <gate\|phase\|empty\|slice:<id>>` · `--max-slices <n>` · `--dry-run` · `--mode <manual\|step\|auto>` · `--step` · `--slice <id>` · `--phase <phase>` · `--status` | ✓ | Human |
| `metis mode [<id>] [<mode>]` | `--phase <phase>` · `--clear` | ✓ | Human |

`metis auto` exits 0 when it stops where it was asked to (or has nothing to
do), 3 when it stopped and needs a person, 130 when interrupted. See
[commands.md](commands.md#metis-auto).

## Work Management

| Command | Flags | JSON | Audience |
|---|---|---|---|
| `metis add <type>` | `--title`\* · `--briefer` · `--coder` · `--reviewer` · `--risk <low\|medium\|high>` · `--priority <p0-p3>` · `--stage` · `--plan` · `--plan-section` · `--blocked-by <id,id>` · `--id` · `--notes` · `--after <id>` · `--before <id>` | — | Both (recon) |
| `metis edit <id>` | `--title` · `--risk` · `--priority` · `--stage` · `--briefer` · `--coder` · `--reviewer` · `--plan` · `--plan-section` · `--blocked-by` (replaces list) · `--notes` · `--max-review-cycles <n>` | — | Both (recon) |
| `metis seed <plan-file>` | `--append` · `--dry-run` · `--phase <n>` · `--type <worktype>` | preview (`--dry-run`) | Human |
| `metis recon` | `--coder` · `--reviewer` · `--priority` | — | Human |

\* required. Supply a coder and reviewer unless [routing](routing.md) provides them.
Slice types: `feat`, `fix`, `refactor`, `debt`, `remove`,
`chore`, `security`, `gate`, `recon`.

`edit` only changes the fields whose flags are passed. Done slices are
immutable — `reopen` first.

## Slice Lifecycle

Use `--slice` to bind a commit or verification to the dispatched ID.
After setup, configuration or seeding, check `git status` for state you
still need to commit.

| Command | Flags | JSON | Audience |
|---|---|---|---|
| `metis commit` | `-m/--message` · `--prefix` · `--brief` · `--flip <coded\|reviewed>` · `--agent <slug>` (identity, required for reviewed flips) · `--slice <id>` (dispatch binding) · `--amend` | — | Agent |
| `metis log <id>` | `--validate` (scope + format audit; exit 1 on violations) | ✓ | Agent (reviewer), Both |
| `metis state merge <base> <ours> <theirs>` | `--path <git's %P>` · `--kind <ledger\|archive\|findings>` (a git merge driver for the state files; exit 1 on a real conflict) | — | Human |
| `metis block <id>` | `--brief` (requires `--finding` and briefer) · `--severity <P1\|P2\|P3>` · `--category <cat>` · `--finding "<text>"` · `--file <path>` · `--follow-on <finding-id>` | — | Both |
| `metis skip <id>` | `--reason`\* | — | Both (recon) |
| `metis wait <id>` | `--reason`\* · `--until <RFC 3339>` · `--for <duration>` · `--clear` · `--human` (only a person clears it) | — | Agent, Both |
| `metis remove <id>` | `--reason`\* | — | Human |
| `metis reopen <id>` | `--reason`\* | — | Human |
| `metis archive` | — | — | Agent (reviewer) |

`commit --brief` refuses a brief whose `owned_paths` the scope audit could
not measure (missing, a placeholder, prose in an entry, or a path also in
`read_only_paths`); `none` declares read-only work. `commit --flip coded`
requires the slice's brief and a green `verify --post`
run; `--flip reviewed` requires `--agent <slug>` (validated against the
coder — set `routing.review: self` for single-agent projects). `--slice <id>`
binds the command to the dispatched slice and errors if dispatch moved on.
`log --validate` audits commit format and touched files against the brief's
`owned_paths`; a passing audit is required before `--flip reviewed` (gate
slices are exempt from the scope portion; normal slices with no declared
scope fail the audit). `add`/`edit`/`skip`/`reopen`/`rule` auto-commit their
state changes (warning instead of failing outside a git flow).
Finding categories: `auth`, `protocol`, `scope`, `tests`, `arch-dup`,
`arch-fit`, `data`, `maint`, `security`, `behavior`, `performance`.

## Verification

| Command | Flags | JSON | Audience |
|---|---|---|---|
| `metis verify` | `--pre` · `--post` · `--slice <id>` · `--env` (environment check only) · `--force` · `--scope <name>` | — | Agent, Both |
| `metis interfaces` | — | — | Agent |
| `metis check` | `--config` · `--ledger` | ✓ | Both |

Exit codes are the contract: `0` = pass, `1` = code failure, `2` =
environment failure (agents must NOT modify code on exit 2). `verify`
keeps earlier attempts as `<name>.<n>.log`; `check`'s stale-citation
warnings are silenced one at a time by a `verified-against: ADR-NNNN`
annotation naming the amending ADR.

## Agent-Facing Generation

| Command | Flags | JSON | Audience |
|---|---|---|---|
| `metis kickoff` | `--role <briefer\|coder\|reviewer>` | ✓ | Agent |
| `metis instructions` | `--for <id>` (risk-scaled) | ✓ | Agent |
| `metis brief <id>` | `--write` | ✓ (read mode) | Agent |
| `metis surface generate` | — | — | Human |
| `metis surface validate` | — | — | Human |

`surface validate` flags adapters as stale when the config **or the metis
version** changed since the last generate.

## Configuration & Rules

| Command | Flags / args | JSON | Audience |
|---|---|---|---|
| `metis config view` | — | ✓ | Human |
| `metis config get <key>` | dotted path, e.g. `project.name`, `agents.<slug>.model` | ✓ | Both |
| `metis config set <key> <value>` | comments preserved; lists comma-separated | — | Human |
| `metis rule add "<text>"` | — | — | Both |
| `metis findings record <slice-id>` | `--severity` · `--category` · `--finding`\* · `--file` · `--follow-on <finding-id>` | — | Agent (reviewer) — advisory, no state change |
| `metis findings resolve <finding-id>` | `--commit <rev>` with `--test <name>` and/or `--ref <file:line>` · or `--duplicate-of <id>` / `--superseded-by <id>` · `--note` | — | Agent (reviewer) / Both |
| `metis findings waive <finding-id>` | `--reason`\* · `--by`\* · `--residual` · `--owner` · `--revisit` | — | Human (or an agent on a recorded decision) |
| `metis findings reclassify <finding-id>` | `--severity` · `--category` · `--exclude` · `--reason`\* · `--by`\* | — | Human |
| `metis rule list` | — | ✓ | Human |
| `metis rule promote <finding-id>` | `--text`\* · `--enforced-by` | — | Both |
| `metis rule remove [rule-number...]` | no args on a terminal: pick from a list | — | Both |

## Project & User Setup

| Command | Subcommands / flags | JSON | Audience |
|---|---|---|---|
| `metis init` | `--from <config-path>` · `--auto-mode <step\|auto\|manual>` | — | Human |
| `metis findings` | `--severity` · `--category` · `--slice` · `--status` · `--stats` | ✓ | Human |
| `metis workspace` (`ws`) | `add <name> [path]` · `remove <name>` · `use <name>` · `current` · `list` | ✓ (`list`, `current`) | Human only |
| `metis version` | — | ✓ | Both |
| `metis completion <shell>` | bash · zsh · fish · powershell | — | Human |

`init` migrates a legacy root `metis.yaml` to `.metis/project.yaml` and
registers the project in the user-level workspace registry.

## Environment Variables

| Variable | Purpose |
|---|---|
| `METIS_OUTPUT` | Default output format (`text`/`json`); the `-o` flag wins |
| `METIS_WORKSPACE` | Select a registered workspace by name, overriding checkout discovery unless `-w` is set |
| `METIS_USER_CONFIG` | Override the user config location (default `~/.metis/config.yaml`); mainly for tests |
