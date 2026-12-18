package cli

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// Keep the offline guide in sync with the real command tree. Resolve examples
// without executing them: some of them commit, launch agents or retire work.
func TestCommandHelp(t *testing.T) {
	configureHelp(rootCmd)
	rootCmd.InitDefaultHelpCmd()
	var walk func(*cobra.Command)
	walk = func(parent *cobra.Command) {
		for _, cmd := range parent.Commands() {
			if cmd.Hidden || cmd.Name() == "help" || cmd.Name() == "completion" {
				continue
			}
			if parent == rootCmd && cmd.GroupID == "" {
				t.Errorf("%s is missing from help groups", cmd.CommandPath())
			}
			if cmd.Example == "" {
				t.Errorf("%s needs an example", cmd.CommandPath())
			}
			walk(cmd)
		}
	}
	walk(rootCmd)
	for name, text := range examples {
		cmd, rest, err := rootCmd.Find(strings.Fields(name))
		if err != nil || len(rest) != 0 || cmd.CommandPath() != "metis "+name {
			t.Errorf("no command for help entry %q", name)
		}
		for _, line := range strings.Split(text, "\n") {
			args := strings.Fields(line)
			target, _, err := rootCmd.Find(args[1:])
			if err != nil {
				t.Errorf("%s: %v", line, err)
				continue
			}
			for _, arg := range args[1:] {
				if strings.HasPrefix(arg, "--") && target.Flag(strings.TrimPrefix(arg, "--")) == nil {
					t.Errorf("%s: unknown flag %s", line, arg)
				}
			}
		}
	}
}
