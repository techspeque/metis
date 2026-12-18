# Metis documentation

[Product overview and installation](../README.md) · [CLI reference](cli.md) · [Troubleshooting](troubleshooting.md)

## Pick a starting point

| Your situation | First step | What to expect |
|---|---|---|
| Evaluating Metis | [Complete a local slice](quickstart.md) | One passing change in Git, no agent account |
| Adopting it in a repository | [Set up the workflow](workflow.md) | A plan, a test command and a work queue |
| Assigning different models | [Configure routing](routing.md) | One session per role, optional overrides by risk |
| Returning after a break | `metis status`, then `metis next` | Current slice, assigned agent and any waits |
| Running agents unattended | [Understand auto](commands.md#metis-auto) | Modes, stop rules, branches and run logs |
| Reviewing a change | [Reviewer flow](protocol.md#step-6b-reviewer-flow) | Audit, evidence, verdict and findings |
| Investigating a stop | [Follow the recovery guide](troubleshooting.md) | The next safe action for each symptom |
| Building an integration | [CLI reference](cli.md) | Flags, structured output and exit codes |

## How the pieces fit together

```mermaid
flowchart TD
    A[Overview and decisions] --> B[Draft a phase plan]
    B --> C[Human reviews and seeds the plan]
    C --> D[Pick the next eligible slice]
    D --> E[Commit a brief]
    E --> F[Implement and verify]
    F --> G[Review scope and behaviour]
    G -->|Code defect| F
    G -->|Brief defect| E
    G -->|Pass| H[Archive]
    H -->|More work| D
    H -->|Workstreams done| I[Phase gate if planned]
```

A **phase** groups work toward an outcome. A **workstream** in the plan
becomes one **slice** in the ledger. A **gate** is a slice that checks the
combined result after its prerequisites finish. A **session** is one
agent invocation. A slice can take several sessions, including rework.

An **agent slug** is a key you choose, for example `builder`. A **surface**
is the tool that runs it, such as `claude-code`. A **model** is the value
that tool accepts. A **role** says which job the agent does now.

## Where to look

| Question | File or command |
|---|---|
| What are we building? | `OVERVIEW.md` or `project.overview` |
| Why was this decision made? | `.metis/adr/` — architecture decision records |
| What is the approved sequence? | `.metis/plans/` — [template formats](templates.md) |
| What can this slice change? | `.metis/briefs/<id>.md` — [session protocol](protocol.md) |
| What is pending or finished? | `.metis/slices.yaml`, `.metis/slices-done.yaml` — `metis progress` |
| What did review find? | `.metis/findings.yaml` — `metis findings --stats` |
| What runs here? | `.metis/project.yaml` — [configuration](configuration.md) |
| What happened locally? | `.metis/runs/` — prompts, logs and `auto.jsonl` |
| Which checkout am I targeting? | `metis workspace list` — `~/.metis/config.yaml` |

These are default paths. Commit project state and generated adapters.
Keep local logs and the per-user registry out of Git. Use [the command
guide](commands.md) to change the ledger rather than editing it by hand.
