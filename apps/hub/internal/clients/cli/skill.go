package cli

import (
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/skills"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/buildinfo"
)

func newSkillCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "skill [topic]",
		Short: "Print the agent skill: the core rules and the topics (hub skill <topic>, --all); install, status, uninstall",
		Long: `Print how coding agents should use the hub, in the version of this hub binary (#607).

  hub skill            the overview, the core rules and the list of topics
  hub skill <topic>    one topic, e.g. hub skill threads
  hub skill --all      everything: the core, then every topic

Agents load a small stub (a few dozen lines: the core rules and "run hub skill <topic>") from their harness's global
skills folder, so they know the hub in every repo and the text never goes stale:
  hub skill install    write the stub into the folders of the harnesses it finds (~/.pi/agent, ~/.claude, ~/.agents)
  hub skill status     where it is installed, and whether it is current
  hub skill uninstall  remove it`,
		Args: cobra.MaximumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			switch {
			case all && len(args) > 0:
				return &exitError{code: ExitUsage, msg: "--all prints everything: give a topic or --all, not both"}
			case all:
				_, err := io.WriteString(stdout, skills.All())
				return err
			case len(args) == 0:
				_, err := io.WriteString(stdout, skills.Core())
				return err
			}
			text, ok := skills.TopicText(args[0])
			if !ok {
				return &exitError{
					code: ExitUsage, msg: fmt.Sprintf("no skill topic %q", args[0]),
					hint: "the topics are: " + strings.Join(topicNames(), ", ") + " (hub skill lists them with what they cover)",
				}
			}
			_, err := io.WriteString(stdout, text)
			return err
		},
	}
	cmd.Flags().BoolVar(&all, "all", false, "print the whole skill: the core, then every topic")
	cmd.AddCommand(newSkillInstallCmd(opts, stdin, stdout, stderr), newSkillStatusCmd(opts, stdout), newSkillUninstallCmd(opts, stdout))
	return cmd
}

func topicNames() []string {
	var names []string
	for _, t := range skills.Topics() {
		names = append(names, t.Name)
	}
	return names
}

// skillHome is the folder the harnesses' folders are under. It comes from the environment seam, so tests use a temp one
// and never the real home.
func skillHome(opts *options) (string, error) {
	home := opts.sys.env("HOME")
	if home == "" {
		home = opts.sys.env("USERPROFILE")
	}
	if home == "" {
		return "", &exitError{code: ExitConfig, msg: "can't tell where your home folder is", hint: "set HOME"}
	}
	return home, nil
}

type skillLocationJSON struct {
	Harness string `json:"harness"`
	Path    string `json:"path"`
	State   string `json:"state"`
	Version string `json:"version,omitempty"`
}

func skillLocationsJSON(locs []skills.Location) []skillLocationJSON {
	out := make([]skillLocationJSON, 0, len(locs))
	for _, l := range locs {
		out = append(out, skillLocationJSON{Harness: l.Harness.Name, Path: l.Dir, State: string(l.State), Version: l.Version})
	}
	return out
}

func newSkillStatusCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show where the hub skill stub is installed and whether it is current",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			home, err := skillHome(opts)
			if err != nil {
				return err
			}
			locs := skills.Inspect(home, buildinfo.Get().Version)
			if opts.json {
				return encode(stdout, skillLocationsJSON(locs))
			}
			return printSkillStatus(stdout, locs)
		},
	}
}

func printSkillStatus(w io.Writer, locs []skills.Location) error {
	stale := false
	for _, l := range locs {
		var line string
		switch l.State {
		case skills.NotFound:
			line = "no " + l.Harness.Name + " folder here"
		case skills.Missing:
			line = "not installed"
		case skills.Current:
			line = "current (written by " + l.Version + ")"
		case skills.Stale:
			stale = true
			line = "stale (written by " + l.Version + ", this hub is " + buildinfo.Get().Version + ")"
		case skills.NotOurs:
			line = "a hub skill that isn't ours: left alone"
		default:
			line = string(l.State)
		}
		if _, err := fmt.Fprintf(w, "%-12s %s: %s\n", l.Harness.Name, l.Dir, line); err != nil {
			return err
		}
	}
	if stale {
		_, err := fmt.Fprintln(w, "Refresh it with: hub skill install")
		return err
	}
	return nil
}

func newSkillInstallCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var yes, refresh bool
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Write the hub skill stub into the skills folder of every harness found (asks first)",
		Long: `Write the hub skill stub (SKILL.md: the core rules and "run hub skill <topic>") into the global skills folder of
every harness that has a folder on this machine: ~/.pi/agent/skills/hub, ~/.claude/skills/hub and ~/.agents/skills/hub.
It lists what it will write and asks first (--yes skips the question). A hub skill that isn't ours (no stub marker, or a
link) is never touched. Running it again refreshes a stale stub; --refresh only refreshes stubs that are already there.`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			home, err := skillHome(opts)
			if err != nil {
				return err
			}
			version := buildinfo.Get().Version
			locs := skills.Inspect(home, version)
			todo, skipped := installPlan(locs, refresh)
			if !opts.json {
				for _, l := range skipped {
					_, _ = fmt.Fprintf(stderr, "leaving %s alone: it isn't a hub skill stub of ours\n", l.Dir)
				}
			}
			if len(todo) == 0 {
				return installNothing(opts, stdout, locs, refresh)
			}
			if !yes && !refresh {
				if err := confirmInstall(opts, stdin, stderr, todo); err != nil {
					return err
				}
			}
			return runInstall(opts, stdout, todo, version)
		},
	}
	cmd.Flags().BoolVar(&yes, "yes", false, "don't ask first")
	cmd.Flags().BoolVar(&refresh, "refresh", false, "only refresh stubs that are installed (what hub update runs); never asks")
	return cmd
}

// installPlan splits the folders into those to write and those left alone because the hub skill there isn't ours.
func installPlan(locs []skills.Location, refresh bool) (todo, skipped []skills.Location) {
	for _, l := range locs {
		switch l.State {
		case skills.Missing:
			if !refresh {
				todo = append(todo, l)
			}
		case skills.Stale:
			todo = append(todo, l)
		case skills.NotOurs:
			skipped = append(skipped, l)
		}
	}
	return todo, skipped
}

func installNothing(opts *options, stdout io.Writer, locs []skills.Location, refresh bool) error {
	if opts.json {
		return encode(stdout, skillLocationsJSON(locs))
	}
	if refresh {
		return nil // nothing installed, nothing to refresh
	}
	for _, l := range locs {
		if l.State == skills.Current {
			return printSkillStatus(stdout, locs)
		}
	}
	return &exitError{
		code: ExitNotFound, msg: "found no harness folder to install into (~/.pi/agent, ~/.claude, ~/.agents)",
		hint: "start your harness once so its folder exists, then run hub skill install again",
	}
}

func confirmInstall(opts *options, stdin io.Reader, stderr io.Writer, todo []skills.Location) error {
	if !opts.sys.interactive(stdin) {
		return &exitError{
			code: ExitUsage, msg: "hub skill install asks before it writes, and there is no terminal to ask on",
			hint: "pass --yes to write without asking",
		}
	}
	if _, err := io.WriteString(stderr, "Will write the hub skill stub to:\n"); err != nil {
		return err
	}
	for _, l := range todo {
		_, _ = fmt.Fprintf(stderr, "  %s\n", l.Dir)
	}
	_, _ = io.WriteString(stderr, "Install it? [y/N] ")
	answer, err := readLine(stdin)
	if err != nil {
		return err
	}
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		return &exitError{code: ExitError, msg: "cancelled: nothing written"}
	}
	return nil
}

func runInstall(opts *options, stdout io.Writer, todo []skills.Location, version string) error {
	var written []skills.Location
	for _, l := range todo {
		if _, err := skills.Install(l, version); err != nil {
			return &exitError{code: ExitError, msg: "couldn't write " + l.Dir + ": " + err.Error()}
		}
		l.State, l.Version = skills.Current, version
		written = append(written, l)
	}
	if opts.json {
		return encode(stdout, skillLocationsJSON(written))
	}
	for _, l := range written {
		if _, err := fmt.Fprintf(stdout, "Installed the hub skill stub (%s) in %s\n", version, l.Dir); err != nil {
			return err
		}
	}
	return nil
}

func newSkillUninstallCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: "Remove the hub skill stub from the harness folders (only ours)",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			home, err := skillHome(opts)
			if err != nil {
				return err
			}
			var removed []skills.Location
			for _, l := range skills.Inspect(home, buildinfo.Get().Version) {
				done, err := skills.Uninstall(l)
				if err != nil {
					return &exitError{code: ExitError, msg: "couldn't remove " + l.Dir + ": " + err.Error()}
				}
				if done {
					removed = append(removed, l)
				}
			}
			if opts.json {
				return encode(stdout, skillLocationsJSON(removed))
			}
			if len(removed) == 0 {
				_, err := fmt.Fprintln(stdout, "No hub skill stub of ours is installed.")
				return err
			}
			for _, l := range removed {
				if _, err := fmt.Fprintf(stdout, "Removed the hub skill stub from %s\n", l.Dir); err != nil {
					return err
				}
			}
			return nil
		},
	}
}

// offerSkillStub is the one question `hub login` and `hub daemon login` ask on a terminal (#607): teach the agents on
// this machine the hub. It is best effort: it never fails the command, and it asks only when there is something to
// write (a harness folder that has no stub, or a stale one) and a person to ask.
func offerSkillStub(opts *options, stdin io.Reader, stderr io.Writer) {
	if opts.json || !opts.sys.interactive(stdin) {
		return
	}
	home, err := skillHome(opts)
	if err != nil {
		return
	}
	version := buildinfo.Get().Version
	todo, _ := installPlan(skills.Inspect(home, version), false)
	if len(todo) == 0 {
		return
	}
	_, _ = io.WriteString(stderr, "\nYour agents know the hub in every repo with the hub skill: a short stub that points at `hub skill <topic>`, always current.\n")
	if confirmInstall(opts, stdin, stderr, todo) != nil {
		_, _ = io.WriteString(stderr, "Skipped. Install it any time with: hub skill install\n")
		return
	}
	for _, l := range todo {
		if _, err := skills.Install(l, version); err != nil {
			_, _ = fmt.Fprintf(stderr, "couldn't write %s: %v\n", l.Dir, err)
			continue
		}
		_, _ = fmt.Fprintf(stderr, "Installed the hub skill stub in %s\n", l.Dir)
	}
}

// warnSkillStub tells, once when `hub daemon` starts, that this machine's harnesses don't have a current hub skill stub:
// the woken sessions have the core rules in their prompts, but interactive sessions (pi, Claude Code in a terminal) only
// know the hub through the stub. Silent when a harness has a hub skill of someone else's, or none has a folder.
func warnSkillStub(opts *options, stderr io.Writer) {
	home, err := skillHome(opts)
	if err != nil {
		return
	}
	var missing, stale, current bool
	for _, l := range skills.Inspect(home, buildinfo.Get().Version) {
		switch l.State {
		case skills.Missing:
			missing = true
		case skills.Stale:
			stale = true
		case skills.Current:
			current = true
		case skills.NotOurs:
			return
		}
	}
	switch {
	case stale:
		_, _ = fmt.Fprintln(stderr, "warning: the hub skill stub on this machine is stale: refresh it with: hub skill install")
	case missing && !current:
		_, _ = fmt.Fprintln(stderr, "warning: the hub skill isn't installed on this machine, so interactive agent sessions don't know the hub: install it with: hub skill install")
	}
}
