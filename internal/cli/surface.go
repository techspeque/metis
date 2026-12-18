package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/techspeque/metis/internal/surface"
)

func init() {
	surfaceCmd.AddCommand(surfaceGenerateCmd)
	surfaceCmd.AddCommand(surfaceValidateCmd)
	rootCmd.AddCommand(surfaceCmd)
}

var surfaceCmd = &cobra.Command{
	Use:   "surface",
	Short: "Manage agent surface adapter files",
	Long: `Adapters tell agent tools how to work in this checkout. Validate after a
Metis upgrade or configuration change. Generation rewrites CLAUDE.md,
AGENTS.md, opencode.json and .claude/settings.json. Review local edits first.`,
}

var surfaceGenerateCmd = &cobra.Command{
	Use:   "generate",
	Short: "Write/overwrite surface adapter files from current config",
	Long: `Regenerate the project's agent instructions and tool settings. This
overwrites generated files. Review git diff and commit the updated files
with the configuration that produced them.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := loadContext()
		if err != nil {
			return err
		}

		if err := surface.Generate(ctx.cfg, ctx.repoRoot); err != nil {
			return fmt.Errorf("generating surface adapters: %w", err)
		}

		fmt.Println("Generated surface adapters:")
		fmt.Println("  CLAUDE.md")
		fmt.Println("  AGENTS.md")
		fmt.Println("  opencode.json")
		fmt.Println("  .claude/settings.json")
		return nil
	},
}

var surfaceValidateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Check that adapter files exist and are not stale",
	RunE: func(cmd *cobra.Command, args []string) error {
		ctx, err := loadContext()
		if err != nil {
			return err
		}

		warnings := surface.Validate(ctx.cfg, ctx.repoRoot)
		if len(warnings) == 0 {
			fmt.Println("Surface adapters: OK")
			return nil
		}

		for _, w := range warnings {
			fmt.Printf("  WARNING: %s\n", w)
		}
		return fmt.Errorf("%d surface adapter warning(s)", len(warnings))
	},
}
