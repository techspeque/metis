# Troubleshooting and recovery

[Docs](README.md) / **Recovery** · [All automatic stop rules](commands.md#metis-auto)

Start in the checkout where the run stopped. These commands inspect state
without launching a model:

```bash
git status --short --branch
metis check
metis next -o json
metis mode
metis auto --status
```

For a stopped auto session, inspect `.metis/runs/<id>/auto/`. A session
has a numbered prompt and log. When present, `escalation.md` records
the stop rule, evidence and suggested recovery commands. Substitute your
slice ID for `feat-0001` below.

## Nothing runs

| Symptom | Check | Action |
|---|---|---|
| `active: false` | `metis list`, `metis status`, `waiting` in `next -o json` | Resolve prerequisites or waits. If there are no slices, seed a plan. |
| Unexpected project | `metis workspace list`, `METIS_WORKSPACE`, `-w` | Explicit flag wins, then environment, then checkout, then active workspace. Unset an unintended override. |
| Wrong role or model | `metis show feat-0001`, `metis config get routing` | Check pinned assignments first. Use `metis edit` for an existing slice. |
| `manual` or `human_agent` | `metis mode`, `metis handoff` | Run that session yourself. A human is never launched. |
| `planning` | `metis show feat-0001` | Handle recon manually. For planned work link the actual plan and section with `metis edit`. |
| `gate` | Read the phase's gate criteria | Inspect the combined result and evidence. Use the gate handoff for the assigned role. |
| `no_launcher` | `metis launch --dry-run` | Check the slug, executable and [launch argument list](configuration.md#agents). |
| `no_progress` or `session_failed` | Last session log and prompt | Check authentication, model access, permissions and timeouts. A successful process exit does not prove a commit happened. |

## The brief or review is stuck

**Still Briefer after writing the file?** A draft is not a committed
contract. Inspect the requested revision, then compare the file with Git:

```bash
metis show feat-0001
git diff HEAD -- .metis/briefs/feat-0001.md
metis findings --slice feat-0001
```

Use bare repository-relative paths, separated by commas. Use `none` for
read-only work. An owned path must not also be read-only. Answer open
human decisions before coding. After correcting the file, run
`metis commit --brief --slice feat-0001`, then `metis next`.

**Cannot flip coded?** Confirm the active ID and branch. Commit the
brief and implementation, then run `metis verify --post --slice feat-0001`.
Use `--force` to recheck external conditions that may have changed.

**Cannot sign off?** Read `metis log feat-0001 --validate`. Fix the
reported scope or commit-format problem and check the reviewer slug.
If the contract itself is wrong, [request a revision](routing.md#when-review-sends-work-back).
For a repeat finding, inspect `metis findings --slice feat-0001` before
increasing a review limit.

## Resume safely

1. Stay on the stopped `auto/<id>` branch if one is checked out. Inspect
   `git diff` and `git diff --cached` for unfinished work. A `dirty_tree`
   stop means there are changes outside the permitted scope.
2. Address the cause. For a human decision, record the answer in the
   project and resolve any unchecked decision in the brief.
3. If the slice is parked and the dependency is resolved, run
   `metis wait feat-0001 --clear`. An ordinary timed wait expires by itself.
4. Preview `metis auto --dry-run`. Confirm the slice, branch and role.
   Resume with `metis auto --max-slices 1` or use `metis handoff`.

For `sync` or `merge`, inspect `git branch -vv` and
`git log --oneline --graph --all -20`. Reconcile diverging history before
retrying. Metis leaves the branch available for inspection.
See [branch handling](commands.md#metis-auto) and [state merges](commands.md#metis-state-merge-base-ours-theirs).

## Interpret exit codes by command

| Command | Result | Meaning |
|---|---|---|
| `verify` | 0 / 1 / 2 | Passed / code failed / environment failed. On 2, fix the environment before changing code. |
| `log --validate` | 1 | Audit failed. Read the offending commit and path. |
| `auto` | 0 | Intentional stop; check the rule before assuming the backlog is empty. |
| `auto` | 3 | Attention required. A rate-limit wait can expire automatically. |
| `auto` | 130 | Interrupted. Inspect the tree and resume on the same branch. |

These are Metis exit codes. A test command returning 2 is still a code
failure if the environment check passed. Run `metis verify --env` to
isolate the configured environment check.

## Installation and upgrades

Run `metis version` and `type -a metis` (PowerShell: `Get-Command metis -All`).
If multiple binaries appear, update the one first on PATH. Open a new
terminal after using the [installer](../README.md#install).

In each project, run `metis surface validate`. If adapters are stale
after a version or configuration change, review local edits first, then
run `metis surface generate`, inspect `git diff` and commit the updates.
For a legacy root `metis.yaml`, `metis init` migrates the configuration
to `.metis/project.yaml`. Review the move along with the generated files.
