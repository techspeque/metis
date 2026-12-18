package cli

import (
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/techspeque/metis/internal/findings"
	"github.com/techspeque/metis/internal/git"
	"github.com/techspeque/metis/internal/slice"
)

func init() {
	blockCmd.Flags().Bool("brief", false, "Send a specification defect to the briefer (requires --finding)")
	blockCmd.Flags().String("severity", "P2", "Severity: P1|P2|P3")
	blockCmd.Flags().String("category", "", "Category: auth|protocol|scope|tests|arch-dup|arch-fit|data|maint|security|behavior|performance")
	blockCmd.Flags().String("finding", "", "Description of the finding")
	blockCmd.Flags().String("file", "", "The file the finding is about (default: the first file:line in its text)")
	blockCmd.Flags().String("follow-on", "", "The earlier finding this one follows (a recurrence, or a fix that did not finish); a fresh defect is recorded without it")
	rootCmd.AddCommand(blockCmd)
}

var blockCmd = &cobra.Command{
	Use:   "block <id>",
	Short: "Request implementation rework or a corrected brief",
	Long: `Block a slice: resets coded=false, increments review_cycles, and records the finding.
On a slice already blocked in this cycle, records another blocking finding
without starting a new cycle, so one review can carry several blocks.

Use --brief with --finding to send a specification defect to the briefer.
A coder can do this before review without starting a review cycle.
Use 'metis findings record' for advice, 'metis wait --human' for decisions.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := loadContext()
		if err != nil {
			return err
		}

		l, err := ctx.loadLedger()
		if err != nil {
			return err
		}

		findingText, _ := cmd.Flags().GetString("finding")
		rebrief, _ := cmd.Flags().GetBool("brief")
		s := l.FindByID(args[0])
		if rebrief {
			if s == nil || s.IsDone() || findingText == "" || agentFor(ctx, s, slice.RoleBriefer) == "" {
				return fmt.Errorf("--brief requires an unfinished slice, a briefer and --finding")
			}
			if s.BriefRequest != "" {
				s.BriefRequest += "\n"
			}
			s.BriefRequest += findingText
		}
		// A review carries every blocking finding of its cycle: once the
		// slice is blocked, another block adds a finding to that cycle.
		again := l.BlockedForReview(args[0])
		if rebrief && !s.Coded && !again {
			// A coder can flag a defect before the first review.
			fmt.Printf("Requested a revised brief for %s\n", s.ID)
		} else if again {
			if findingText == "" {
				return fmt.Errorf("slice %s is already blocked (cycle %d) — pass --finding to add another blocking finding to this cycle", args[0], l.FindByID(args[0]).ReviewCycles)
			}
			fmt.Printf("Already blocked: %s (review_cycles=%d); adding a finding to this cycle\n", args[0], l.FindByID(args[0]).ReviewCycles)
		} else {
			if err := l.Block(args[0]); err != nil {
				return err
			}
			fmt.Printf("Blocked slice: %s (review_cycles=%d)\n", args[0], l.FindByID(args[0]).ReviewCycles)
		}

		// Record finding if provided
		if findingText != "" {
			severity, _ := cmd.Flags().GetString("severity")
			category, _ := cmd.Flags().GetString("category")
			if rebrief {
				category = "brief"
			}

			findingsPath := filepath.Join(ctx.repoRoot, ctx.cfg.Paths.Findings)
			store, err := findings.Load(findingsPath)
			if err != nil {
				return err
			}

			id := store.Add(args[0], severity, category, findingText)
			file, _ := cmd.Flags().GetString("file")
			store.FindByID(id).Place(reviewOf(l.FindByID(args[0])), file)
			// A follow-on names its parent so a chain of partial fixes
			// reads as one problem, not three; the link is a fact the
			// reviewer states, never inferred from the text.
			parent, _ := cmd.Flags().GetString("follow-on")
			if parent != "" {
				noteAliases(store, parent)
				if err := store.Follow(id, parent); err != nil {
					return err
				}
			}
			if err := store.Save(findingsPath); err != nil {
				return err
			}

			if parent != "" {
				fmt.Printf("Finding %s recorded (follows %s): [%s/%s] %s\n", id, parent, severity, category, findingText)
			} else {
				fmt.Printf("Finding %s recorded: [%s/%s] %s\n", id, severity, category, findingText)
			}
		}

		// State transitions are atomic: commit the ledger and findings so
		// the block never leaves the tree dirty between sessions.
		if err := ctx.saveLedger(l); err != nil {
			return err
		}
		paths := []string{ctx.ledgerPath()}
		if findingText != "" {
			paths = append(paths, filepath.Join(ctx.repoRoot, ctx.cfg.Paths.Findings))
		}
		if err := git.Add(ctx.repoRoot, paths...); err != nil {
			return fmt.Errorf("staging block state: %w", err)
		}
		message := git.FormatCommitMessage(ctx.cfg, args[0], "chore",
			fmt.Sprintf("block review (cycle %d)", s.ReviewCycles))
		if rebrief {
			message = git.FormatCommitMessage(ctx.cfg, s.ID, "chore", "request brief revision")
		}
		if err := git.CommitPaths(ctx.repoRoot, message, paths...); err != nil {
			return fmt.Errorf("committing block state: %w", err)
		}
		fmt.Printf("Committed: %s\n", message)

		return nil
	},
}
