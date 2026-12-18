package cli

import (
	"cmp"
	"fmt"
	"path/filepath"
	"regexp"

	"github.com/spf13/cobra"
)

func init() {
	planCmd.Flags().Bool("launch", false, "Start the configured phase planner")
	planCmd.Flags().Bool("dry-run", false, "Show the launch without running it")
	rootCmd.AddCommand(planCmd)
}

var phaseName = regexp.MustCompile(`^phase-[0-9]+$`)

var planCmd = &cobra.Command{
	Use:   "plan phase-N",
	Short: "Prepare or launch a phase planning session for human review",
	Long: `Without flags, print a prompt for the agent in routing.roles.planner.
Use a registered slug (architect below is an example). --dry-run shows
the launcher without starting it. --launch runs the planner once.

Review the draft in the configured plans directory and resolve open
decisions. Commit the plan, then preview 'metis seed <plan-file> --dry-run'.
Planning does not add slices to the ledger.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		phase := args[0]
		if !phaseName.MatchString(phase) {
			return fmt.Errorf("expected phase-N, e.g. phase-1")
		}
		ctx, err := loadContext()
		if err != nil {
			return err
		}
		cfg := ctx.cfg
		slug := cfg.Routing.Roles.Planner
		if _, ok := cfg.Agents[slug]; slug == "" || !ok {
			return fmt.Errorf("set routing.roles.planner to a configured agent")
		}
		path := filepath.ToSlash(filepath.Join(cfg.Paths.Plans, phase+".md"))
		h := &handoffResult{Slice: phase, Role: "Planner", AgentSlug: slug, Template: "plan"}
		h.Prompt = fmt.Sprintf(`You are the phase planner (%s) for %s, before slice dispatch.
Read %s, current code, previous outcomes, findings, lessons and relevant ADRs.
Draft only %s using .metis/templates/plan.md. State the objective, architecture,
dependencies, risks, decision questions, ADR proposals, workstreams with acceptance
criteria and a phase gate. Use the project's routing defaults; omit agent lines
where configured unless an exception is needed. Do not write briefs or code.
Validate with metis seed %s --dry-run. Stop for human approval. Do not seed,
commit, launch sessions or change the ledger.`, slug, phase, cmp.Or(cfg.Project.Overview, "OVERVIEW.md"), path, path)
		start, _ := cmd.Flags().GetBool("launch")
		dry, _ := cmd.Flags().GetBool("dry-run")
		if !start && !dry {
			if jsonOutput() {
				return printJSON(cmd, h)
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), h.Prompt)
			return err
		}
		p, err := prepareSession(ctx, h)
		if err != nil {
			return err
		}
		return executeSession(cmd, ctx, p, dry)
	},
}
