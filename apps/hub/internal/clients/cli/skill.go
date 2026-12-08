package cli

import (
	"io"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
)

func newSkillCmd(stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "skill",
		Short: "Print the agent skill: how coding agents should use the hub",
		Long:  "Print the agent skill (Markdown). Load it into any agent harness, e.g. hub skill > .claude/skills/hub/SKILL.md",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			_, err := stdout.Write(skills.Hub)
			return err
		},
	}
}
