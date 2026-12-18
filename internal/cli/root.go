// Package cli implements the metis command-line interface using cobra.
package cli

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/techspeque/metis/internal/surface"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"

	// workspaceFlag holds the value of the persistent --workspace flag.
	workspaceFlag string
)

// SetVersionInfo sets the version, commit, and build date displayed by --version.
func SetVersionInfo(v, c, d string) {
	version = v
	commit = c
	date = d
	rootCmd.Version = version
	surface.SetVersion(v)
}

// SetVersion sets the version string (backwards compatibility).
func SetVersion(v string) {
	SetVersionInfo(v, commit, date)
}

// rootCmd is the base command for the metis CLI.
var rootCmd = &cobra.Command{
	Use:   "metis",
	Short: "Plan, dispatch and review coding work in Git",
	Long: `Metis turns a plan into small, reviewable changes called slices.
Each slice has a committed brief, an implementation and a review.

New project?  metis help init        Set up Metis in a Git repository
Joining one?  metis check            Validate configuration and work queue
What's next?  metis next             See the slice, role and assigned agent
Ready to run? metis auto --dry-run   Preview the next session or stop reason

Use "metis help <command>" for examples, including "metis help config set".
Walkthrough: https://github.com/techspeque/metis/blob/main/docs/quickstart.md`,
	Version: version,
	// Runtime errors should not bury the error line under the flag help —
	// especially for agents, where the one line is the signal.
	SilenceUsage: true,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return validateOutputFormat()
	},
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

func init() {
	rootCmd.SetVersionTemplate(fmt.Sprintf("metis %s (%s) built %s\n", version, commit, date))
	rootCmd.PersistentFlags().StringVarP(&workspaceFlag, "workspace", "w", "",
		"Operate on a registered workspace instead of the current directory")
	rootCmd.PersistentFlags().StringVarP(&outputFlag, "output", "o", "",
		"Output format: text or json (env: METIS_OUTPUT)")
}

// Execute runs the root command and returns the process exit code.
func Execute() int {
	configureHelp(rootCmd)
	// Update version template dynamically (since init() runs before SetVersionInfo)
	rootCmd.SetVersionTemplate(fmt.Sprintf("metis %s (%s) built %s\n", version, commit, date))
	err := rootCmd.Execute()
	releaseRepoLock()
	return resolveExitCode(err)
}
