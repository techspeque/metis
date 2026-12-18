package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/techspeque/metis/internal/adr"
	"github.com/techspeque/metis/internal/git"
	"github.com/techspeque/metis/internal/ledger"
	"github.com/techspeque/metis/internal/progress"
	"github.com/techspeque/metis/internal/slice"
	"github.com/techspeque/metis/internal/surface"
)

func init() {
	checkCmd.Flags().Bool("config", false, "Validate only the configuration file")
	checkCmd.Flags().Bool("ledger", false, "Validate only the ledger")
	rootCmd.AddCommand(checkCmd)
}

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Validate configuration and ledger integrity",
	Long: `Check project settings and ledger consistency. Exit 0 means no errors;
warnings can still need attention. This does not run your tests or sign
in to model providers. Use 'metis verify --pre' for the test baseline
and 'metis launch --dry-run' to inspect a pending agent's command.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		configOnly, _ := cmd.Flags().GetBool("config")
		ledgerOnly, _ := cmd.Flags().GetBool("ledger")

		ctx, err := loadContext()
		if err != nil {
			return err
		}

		result := checkOutput{}
		var allErrors []error

		// Config validation
		if !ledgerOnly {
			errs := ctx.cfg.Validate()
			section := &checkSection{OK: len(errs) == 0, Errors: []string{}}
			for _, e := range errs {
				section.Errors = append(section.Errors, e.Error())
			}
			result.Config = section
			if len(errs) > 0 {
				if !jsonOutput() {
					fmt.Fprintln(os.Stderr, "Config validation errors:")
					for _, e := range errs {
						fmt.Fprintf(os.Stderr, "  - %s\n", e)
					}
				}
				allErrors = append(allErrors, errs...)
			} else if !jsonOutput() {
				fmt.Println("Config: OK")
			}
		}

		// Ledger validation
		if !configOnly {
			l, err := ctx.loadLedger()
			if err != nil {
				return err
			}

			errs := l.Validate(ctx.agentSlugs(), ctx.allowSelfReview())
			if archive, aerr := ctx.loadArchive(); aerr == nil {
				errs = append(errs, ledger.ValidateArchive(archive)...)
				errs = append(errs, unknownPhaseKeys(ctx, l, archive)...)
			}
			section := &checkSection{OK: len(errs) == 0, Errors: []string{}, Slices: len(l.Slices)}
			for _, e := range errs {
				section.Errors = append(section.Errors, e.Error())
			}
			result.Ledger = section
			if len(errs) > 0 {
				if !jsonOutput() {
					fmt.Fprintln(os.Stderr, "Ledger validation errors:")
					for _, e := range errs {
						fmt.Fprintf(os.Stderr, "  - %s\n", e)
					}
				}
				allErrors = append(allErrors, errs...)
			} else if !jsonOutput() {
				fmt.Printf("Ledger: OK (%d active slice(s))\n", len(l.Slices))
			}
		}

		result.OK = len(allErrors) == 0
		if result.OK {
			result.Overview = ctx.checkOverviewDrift()

			// The first agent session hard-stops on the wrong branch; warn
			// the human before that happens.
			if !jsonOutput() {
				for _, w := range surface.Validate(ctx.cfg, ctx.repoRoot) {
					fmt.Printf("WARNING: %s\n", w)
				}
				// Reverse citation walk: an ADR names what it supersedes,
				// but nothing else finds the prose still quoting the old
				// decision — that drift passes every other check. Archived
				// slices' briefs are frozen history and stay unscanned;
				// only living documents warn.
				scanRels := []string{ctx.cfg.Paths.Plans, ctx.cfg.Paths.ADR}
				if ctx.cfg.Project.Overview != "" {
					scanRels = append(scanRels, ctx.cfg.Project.Overview)
				}
				if l, lerr := ctx.loadLedger(); lerr == nil {
					for _, id := range l.IDs() {
						scanRels = append(scanRels, filepath.Join(ctx.cfg.Paths.Briefs, id+".md"))
					}
				}
				citations := adr.Citations(ctx.repoRoot, ctx.cfg.Paths.ADR, scanRels)
				for _, w := range citations.Warnings {
					fmt.Printf("WARNING: %s\n", w)
				}
				// A silenced warning is still a fact about the tree; say
				// how many there are so the annotations stay reviewable.
				if n := len(citations.Silenced); n > 0 {
					fmt.Printf("NOTE: %d stale citation(s) re-verified by annotation (verified-against); they warn again when the amending ADR changes\n", n)
				}
				if branch, err := git.CurrentBranch(ctx.repoRoot); err == nil && branch != ctx.cfg.Project.IntegrationBranch && !strings.HasPrefix(branch, git.AutoBranchPrefix) {
					fmt.Printf("WARNING: current branch is %q but agents only work on %q — git checkout -b %s\n",
						branch, ctx.cfg.Project.IntegrationBranch, ctx.cfg.Project.IntegrationBranch)
				}
				if ctx.cfg.Commands.Verify == "" || strings.Contains(ctx.cfg.Commands.Verify, "no verify configured") {
					fmt.Println("WARNING: commands.verify is a placeholder — verification proves nothing until you set it")
				}
				if ctx.cfg.Routing.Review == "cross-vendor" {
					if l, lerr := ctx.loadLedger(); lerr == nil {
						warned := map[string]bool{}
						for i := range l.Slices {
							s := &l.Slices[i]
							cs, rs := ctx.cfg.Agents[s.Coder].Surface, ctx.cfg.Agents[s.Reviewer].Surface
							pair := s.Coder + "|" + s.Reviewer
							if cs != "" && cs == rs && !warned[pair] {
								warned[pair] = true
								fmt.Printf("WARNING: %s: coder and reviewer share surface %q — cross-vendor means different surfaces (cross-model only)\n", s.ID, cs)
							}
						}
					}
				}
			}
		}

		if jsonOutput() {
			if err := printJSON(cmd, result); err != nil {
				return err
			}
		}

		if len(allErrors) > 0 {
			if jsonOutput() {
				// The JSON body carries the details; the error sets the exit code.
				cmd.SilenceErrors = true
				return fmt.Errorf("validation failed")
			}
			return fmt.Errorf("validation failed with %d error(s)", len(allErrors))
		}

		if !jsonOutput() {
			// Overview drift detection (warning only, not a hard error)
			switch result.Overview {
			case "drifted":
				fmt.Println("WARNING: OVERVIEW has changed since last planning cycle. Consider: metis recon")
			case "no-baseline":
				fmt.Println("NOTE: No overview hash stored. Run 'metis seed' or 'metis recon' to baseline.")
			}
		}

		return nil
	},
}

// checkOutput is the JSON shape of 'metis check'.
type checkOutput struct {
	OK       bool          `json:"ok"`
	Config   *checkSection `json:"config,omitempty"`
	Ledger   *checkSection `json:"ledger,omitempty"`
	Overview string        `json:"overview,omitempty"` // ok, drifted, no-baseline, not-configured
}

// checkSection reports one validation area.
type checkSection struct {
	OK     bool     `json:"ok"`
	Errors []string `json:"errors"`
	Slices int      `json:"slices,omitempty"`
}

// unknownPhaseKeys rejects an auto.phases key that names no phase: none
// of the ledger's or archive's slices belongs to it and no plan file in
// paths.plans has its name.
func unknownPhaseKeys(ctx *context, l *ledger.Ledger, archive *ledger.Archive) []error {
	if len(ctx.cfg.Auto.Phases) == 0 {
		return nil
	}
	known := map[string]bool{}
	for _, list := range [][]slice.Slice{l.Slices, archive.Slices} {
		for i := range list {
			known[progress.PhaseOf(&list[i])] = true
		}
	}
	if entries, err := os.ReadDir(filepath.Join(ctx.repoRoot, ctx.cfg.Paths.Plans)); err == nil {
		for _, e := range entries {
			known[strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))] = true
		}
	}
	var errs []error
	for _, phase := range sortedKeys(ctx.cfg.Auto.Phases) {
		if !known[phase] {
			errs = append(errs, fmt.Errorf("auto.phases.%s matches no plan or slice phase (phases: the plan file's name, or the id's phase-N prefix — see metis progress phase)", phase))
		}
	}
	return errs
}
