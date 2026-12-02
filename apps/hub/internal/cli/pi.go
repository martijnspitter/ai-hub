package cli

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/pibridge"
)

func newPiCmd(opts *options, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "pi",
		Short: "Use the pi hub bridge this hub carries in your own pi sessions",
		Long: `The hub carries the pi hub bridge of its own version (#142): hub daemon --harness pi loads it into the sessions
it runs, and hub pi install turns it on for your interactive pi sessions, so /hub on works there. The bridge is
extracted to $XDG_DATA_HOME/ai-hub/pi-hub-bridge/<content hash> (default ~/.local/share/…); "current" there points
at the newest one, and that is what pi loads.`,
		Args: cobra.NoArgs,
	}
	cmd.AddCommand(newPiInstallCmd(opts, stdout), newPiPathCmd(opts, stdout))
	return cmd
}

func newPiInstallCmd(opts *options, stdout io.Writer) *cobra.Command {
	var local bool
	cmd := &cobra.Command{
		Use:   "install [-l]",
		Short: "Turn the hub bridge on in your pi sessions (pi install), then use /hub on in pi",
		Long: `Extract the pi hub bridge this hub carries and add it to pi's packages with pi install: for all your pi
sessions (~/.pi/agent/settings.json), or with -l for this project only (.pi/settings.json). pi loads it from the
"current" link, which every newer hub repoints, so you install it once. Running it again changes nothing; a bridge
installed from an older location (install.sh --pi-bridge, a hash directory) is replaced. In a pi session, /hub on
then delivers your agent's inbox.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := piBridgeDir("")
			if err != nil {
				return err
			}
			piBin, err := exec.LookPath("pi")
			if err != nil {
				return &exitError{code: ExitConfig, msg: "can't find pi: " + err.Error(), hint: "install pi, then run hub pi install again"}
			}
			root := filepath.Dir(dir)
			current := filepath.Join(root, pibridge.Current)
			var scope []string
			res := piInstallResult{Bridge: dir, Path: current, Scope: "user", Removed: []string{}}
			section := "User packages:"
			if local {
				scope, res.Scope, section = []string{"-l"}, "project", "Project packages:"
			}
			listed, err := runPi(cmd.Context(), piBin, "list")
			if err != nil {
				return err
			}
			for _, p := range piPackagePaths(listed, section) {
				switch {
				case p == current:
					res.AlreadyInstalled = true
				case p == root || filepath.Dir(p) == root: // install.sh's location, or a hash directory
					if _, err := runPi(cmd.Context(), piBin, append(append([]string{"remove"}, scope...), p)...); err != nil {
						return err
					}
					res.Removed = append(res.Removed, p)
				}
			}
			if !res.AlreadyInstalled {
				if _, err := runPi(cmd.Context(), piBin, append(append([]string{"install"}, scope...), current)...); err != nil {
					return err
				}
			}
			if opts.json {
				return json.NewEncoder(stdout).Encode(res)
			}
			for _, p := range res.Removed {
				_, _ = fmt.Fprintf(stdout, "Removed the old hub bridge %s from pi\n", p)
			}
			if res.AlreadyInstalled {
				_, _ = fmt.Fprintf(stdout, "pi already loads the hub bridge from %s (now %s)\n", current, dir)
			} else {
				_, _ = fmt.Fprintf(stdout, "Installed the hub bridge in pi (%s packages): %s (now %s)\n", res.Scope, current, dir)
			}
			_, err = fmt.Fprintln(stdout, "In a pi session, /hub on delivers your agent's inbox.")
			return err
		},
	}
	cmd.Flags().BoolVarP(&local, "local", "l", false, "install it for this project only (.pi/settings.json)")
	return cmd
}

type piInstallResult struct {
	Bridge           string   `json:"bridge"` // the extracted bridge
	Path             string   `json:"path"`   // what pi loads: the current link
	Scope            string   `json:"scope"`  // user or project
	AlreadyInstalled bool     `json:"already_installed"`
	Removed          []string `json:"removed"` // older hub bridge paths taken out of pi's packages
}

func newPiPathCmd(opts *options, stdout io.Writer) *cobra.Command {
	return &cobra.Command{
		Use:   "path",
		Short: "Extract the pi hub bridge this hub carries and print its directory",
		Args:  cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			dir, err := piBridgeDir("")
			if err != nil {
				return err
			}
			if opts.json {
				return json.NewEncoder(stdout).Encode(map[string]string{"bridge": dir})
			}
			_, err = fmt.Fprintln(stdout, dir)
			return err
		},
	}
}

// piBridgeDir is the pi hub bridge pi sessions load: --pi-bridge when given, else the one this hub carries, extracted.
func piBridgeDir(override string) (string, error) {
	if override != "" {
		return override, nil
	}
	dir, err := pibridge.ExtractEmbedded()
	if err != nil {
		return "", &exitError{
			code: ExitConfig, msg: err.Error(),
			hint: "the hub extracts the pi hub bridge into $XDG_DATA_HOME/ai-hub/pi-hub-bridge (default ~/.local/share/ai-hub/pi-hub-bridge): make sure you can write there",
		}
	}
	return dir, nil
}

// runPi runs a pi package command and returns its output; when it fails, its output is the error.
func runPi(ctx context.Context, piBin string, args ...string) ([]byte, error) {
	out, err := exec.CommandContext(ctx, piBin, args...).CombinedOutput()
	if err != nil {
		return nil, &exitError{code: ExitConfig, msg: fmt.Sprintf("pi %s: %v: %s", strings.Join(args, " "), err, bytes.TrimSpace(out))}
	}
	return out, nil
}

// piPackagePaths are the absolute paths pi list shows in one section ("User packages:", "Project packages:"): pi
// prints each package's source and, indented below it, where it resolves.
func piPackagePaths(list []byte, section string) []string {
	var paths []string
	in := false
	sc := bufio.NewScanner(bytes.NewReader(list))
	for sc.Scan() {
		line := sc.Text()
		if !strings.HasPrefix(line, " ") {
			in = strings.TrimSpace(line) == section
			continue
		}
		if p := filepath.Clean(strings.TrimSpace(line)); in && filepath.IsAbs(p) && !slices.Contains(paths, p) {
			paths = append(paths, p)
		}
	}
	return paths
}
