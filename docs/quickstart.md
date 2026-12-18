# Your first reviewed slice

[Docs](README.md) / **Quick start** · Next: [Connect your agents](routing.md)

Run a complete slice locally. You will make a small Python change and see
why Metis moves from **Briefer → Coder → Reviewer**. No model account,
network access or remote Git repository is needed after installation.

Use Bash, Zsh or Git Bash, [Metis](../README.md#install), Git with a commit
identity, and Python 3 available as `python3`. Run each block in order in
one terminal. Start in a directory where `metis-demo` does not exist.

## 1. Create a disposable project

```bash
mkdir metis-demo
cd metis-demo
git init -b dev
metis init --auto-mode manual
printf '\n__pycache__/\n' >> .gitignore
metis config set commands.verify "python3 -m unittest -v"
metis config set routing.review self
metis config set routing.roles.briefer human
metis config set routing.roles.coder human
metis config set routing.roles.reviewer human
metis surface generate
metis check
git add .
git commit -m "chore: initialise the demo"
```

`init` creates the `human` agent and registers the project locally.
`routing.review self` lets you play all three parts for this exercise.
In a team project use a [different reviewer](routing.md#one-agent-and-a-human-reviewer).
`check` validates setup; it does not run your tests.

## 2. Turn a plan into work

The plan describes the outcome. The workstream heading gives the slice
its ID: `phase-1-ws-1.1`. The roles come from your project settings.

```bash
cat > .metis/plans/phase-1.md <<'PLAN'
# Phase 1 — Percentages

## Workstream 1.1: Clamp an integer percentage
- **Risk:** low
- **Stage:** core

Acceptance criteria:
- Return 0 below zero, 100 above 100 and the original value otherwise.
PLAN
metis seed .metis/plans/phase-1.md --dry-run
metis seed .metis/plans/phase-1.md
git add .metis
git commit -m "docs: plan and seed phase 1"
metis next
```

**Checkpoint:** the preview lists one slice. `next` reports **Briefer**
and `human`. Use `metis next -o json` when another tool needs these fields.

## 3. Briefer: commit the boundaries

In a real project, start with `metis brief <id> --write` and fill in the
generated template. Here is a compact, complete example for the demo.

```bash
id=phase-1-ws-1.1
cat > ".metis/briefs/$id.md" <<'BRIEF'
# Clamp a percentage

Implement clamp_percent(n: int) -> int. Do not validate non-integer input.

## Declared file scope

- **owned_paths:** clamp.py, test_clamp.py
- **read_only_paths:** none

## Acceptance criteria

Test -1, 0, 42, 100 and 101. Expected outputs: 0, 0, 42, 100 and 100.
Run python3 -m unittest -v. No external dependencies.
BRIEF
metis next
metis commit --brief --slice "$id"
metis next
```

**Checkpoint:** before the commit you are still the Briefer. Afterwards
the role is **Coder**. The reviewer will audit changes against the brief
in Git, so a draft in the working tree is insufficient.

## 4. Coder: implement and verify

```bash
cat > clamp.py <<'PY'
def clamp_percent(n: int) -> int:
    return max(0, min(100, n))
PY
cat > test_clamp.py <<'PY'
import unittest
from clamp import clamp_percent

class ClampTest(unittest.TestCase):
    def test_bounds(self):
        for n, expected in [(-1, 0), (0, 0), (42, 42), (100, 100), (101, 100)]:
            with self.subTest(n=n):
                self.assertEqual(clamp_percent(n), expected)
PY
git add clamp.py test_clamp.py
metis commit --slice "$id" -m "Clamp integer percentages"
metis verify --post --slice "$id"
metis commit --flip coded --slice "$id"
metis next
```

**Checkpoint:** `verify: ALL GREEN` for one test with five cases. The role becomes
**Reviewer**. If verification fails, fix the failure before flipping.
`--slice` prevents a higher-priority arrival from redirecting the commit.

## 5. Reviewer: inspect the change and close the slice

```bash
metis brief "$id"
metis log "$id" --validate
metis verify --post --force --slice "$id"
```

Read `clamp.py` and `test_clamp.py`. Check the five results against the
plan, the declared paths and the audit. `--force` reruns the tests even
if this exact tree already passed. If you agree the change is complete:

```bash
metis commit --flip reviewed --slice "$id" --agent human
metis archive
metis progress stats
metis next -o json
git status --short
```

**Success:** one completed slice, `"active": false`, and a clean tree.
The history is in `.metis/slices-done.yaml` and `git log --oneline`.
The verification output stays local under `.metis/runs/`.

## Where to go next

- [Use an actual coding agent and a human reviewer](routing.md).
- [Plan a phase in an existing project](workflow.md) or [recover a stopped run](troubleshooting.md).
- To unregister the demo, check `metis workspace list` and remove its
  entry with `metis workspace remove metis-demo` if the path matches.
  This leaves the directory and its Git history intact.
