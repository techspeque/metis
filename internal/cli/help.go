package cli

import (
	"strings"

	"github.com/spf13/cobra"
)

// Configure presentation after all command files have registered their children.
func configureHelp(root *cobra.Command) {
	if len(root.Groups()) != 0 {
		return
	}
	commands := make(map[string]*cobra.Command)
	for _, c := range root.Commands() {
		commands[c.Name()] = c
	}
	for _, g := range []struct{ id, title, names string }{
		{"setup", "Set up a project:", "init config surface check workspace"},
		{"plan", "Plan and prioritise:", "plan seed add edit recon remove skip reopen"},
		{"inspect", "See what needs attention:", "status next list show progress log"},
		{"run", "Run sessions:", "handoff launch auto mode wait"},
		{"work", "Work on a slice:", "kickoff instructions interfaces brief commit verify"},
		{"review", "Review and learn:", "block findings rule archive"},
		{"tools", "Tools:", "version state"},
	} {
		root.AddGroup(&cobra.Group{ID: g.id, Title: g.title})
		for _, name := range strings.Fields(g.names) {
			if c := commands[name]; c != nil {
				c.GroupID = g.id
			}
		}
	}
	root.SetHelpCommandGroupID("tools")
	root.SetCompletionCommandGroupID("tools")
	addExamples(root)
}

func addExamples(parent *cobra.Command) {
	for _, c := range parent.Commands() {
		key := strings.TrimPrefix(c.CommandPath(), "metis ")
		if text := examples[key]; text != "" {
			c.Example = "  " + strings.ReplaceAll(text, "\n", "\n  ")
		}
		addExamples(c)
	}
}

// Each line is a separate invocation, so it can be copied without a shell prompt.
var examples = map[string]string{
	"init": `metis init --auto-mode manual
metis config set commands.verify "go test ./..."
metis help config set`,
	"config": `metis config view
metis config get routing.roles
metis help config set`,
	"config view": `metis config view -o json`,
	"config get": `metis config get project.integration_branch
metis config get agents.builder.model -o json`,
	"config set": `metis config set agents.builder.surface claude-code
metis config set agents.builder.model sonnet
metis config set agents.builder.label "Sonnet via Claude Code"
metis config set routing.roles.coder builder
metis config set routing.roles.reviewer human
metis surface generate
metis check`,
	"check": `metis check
metis check --config
metis check --ledger -o json`,
	"surface": `metis surface validate
metis surface generate`,
	"surface validate": `metis surface validate`,
	"surface generate": `metis surface generate
metis surface validate`,
	"workspace": `metis workspace list
metis -w shop status`,
	"workspace list":    `metis workspace list -o json`,
	"workspace add":     `metis workspace add shop ../shop`,
	"workspace remove":  `metis workspace remove shop`,
	"workspace use":     `metis workspace use shop`,
	"workspace current": `metis workspace current -o json`,
	"plan": `metis config set routing.roles.planner architect
metis plan phase-1
metis plan phase-1 --dry-run
metis plan phase-1 --launch`,
	"seed": `metis seed .metis/plans/phase-1.md --dry-run
metis seed .metis/plans/phase-1.md
metis next`,
	"add": `metis add fix --title "Reject empty orders" --priority p1
metis add feat --title "Export orders" --coder builder --reviewer human --risk low`,
	"edit": `metis edit feat-0001 --risk high --reviewer human
metis edit feat-0002 --blocked-by feat-0001`,
	"recon":  `metis recon --coder builder --reviewer human`,
	"remove": `metis remove feat-0001 --reason "Export dropped from the plan"`,
	"skip":   `metis skip feat-0001 --reason "Already delivered upstream"`,
	"reopen": `metis reopen feat-0001 --reason "Acceptance test failed after review"`,
	"status": `metis status
metis -w shop status -o json`,
	"next": `metis next
metis next -o json
metis handoff`,
	"list": `metis list --priority p1
metis list --status reviewing -o json`,
	"show": `metis show phase-1-ws-1.1 -o json`,
	"progress": `metis progress stats
metis progress phase`,
	"progress stats": `metis progress stats -o json`,
	"progress stage": `metis progress stage`,
	"progress phase": `metis progress phase -o json`,
	"log": `metis log phase-1-ws-1.1
metis log phase-1-ws-1.1 --validate`,
	"handoff": `metis handoff
metis handoff phase-1-ws-1.1 -o json`,
	"launch": `metis launch --dry-run
metis launch
metis next`,
	"auto": `metis auto --dry-run
metis auto --step --max-slices 1
metis auto --phase phase-1 --mode auto --until gate
metis auto --status`,
	"mode": `metis mode
metis mode --phase phase-1 step
metis mode phase-1-ws-1.1 manual
metis mode phase-1-ws-1.1 --clear`,
	"wait": `metis wait feat-0001 --human --reason "Which rounding rule applies?"
metis wait feat-0001 --clear
metis wait feat-0002 --for 30m --reason "Waiting for staging"`,
	"kickoff": `metis kickoff --role briefer
metis kickoff --role coder
metis kickoff --role reviewer`,
	"instructions": `metis instructions --for phase-1-ws-1.1`,
	"interfaces":   `metis interfaces`,
	"brief": `metis brief phase-1-ws-1.1
metis brief phase-1-ws-1.1 --write`,
	"commit": `metis commit --brief --slice feat-0001
metis commit --slice feat-0001 -m "Reject empty orders"
metis verify --post --slice feat-0001
metis commit --flip coded --slice feat-0001
metis commit --flip reviewed --slice feat-0001 --agent human`,
	"verify": `metis verify --pre
metis verify --post --slice feat-0001
metis verify --force`,
	"block": `metis block feat-0001 --category tests --finding "Missing empty order test"
metis block feat-0001 --brief --finding "Specify the empty order response"`,
	"findings": `metis findings --slice feat-0001
metis findings --stats -o json`,
	"findings record":     `metis findings record feat-0001 --finding "Name the rounding constant"`,
	"findings resolve":    `metis findings resolve f-001 --commit HEAD --test TestEmptyOrder`,
	"findings reclassify": `metis findings reclassify f-001 --category tests --by Alex --reason "Test gap only"`,
	"findings waive":      `metis findings waive f-001 --by Alex --reason "Legacy read-only endpoint"`,
	"rule": `metis rule list
metis help rule promote`,
	"rule list":    `metis rule list -o json`,
	"rule add":     `metis rule add "Order totals use integer cents"`,
	"rule promote": `metis rule promote f-001 --text "Orders require an item" --enforced-by TestEmptyOrder`,
	"rule remove": `metis rule list
metis rule remove 2`,
	"archive": `metis archive
metis progress stats`,
	"state":       `metis help state merge`,
	"state merge": `metis state merge base.yaml ours.yaml theirs.yaml --kind ledger`,
	"version":     `metis version -o json`,
}
