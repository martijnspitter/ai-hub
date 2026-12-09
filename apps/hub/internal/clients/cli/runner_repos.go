package cli

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Where a runner works in each of the org's repos (#603, ADR-0013 amendment 2): `automatic` (the daemon's own folders)
// or a folder the owner chose. The folder is a local path the hub keeps for the owner and that runner only; the
// daemon follows a change within about 30 seconds and tells the hub what it found there. Owner-only (a person token).

func newRunnerReposCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer) *cobra.Command {
	var runner string
	cmd := &cobra.Command{
		Use:   "repos",
		Short: "Where a runner works in each of the org's repos: automatic, or a folder you chose (owner-only)",
		Long: `Where a runner works in each repo of the org's list (hub repos): automatic (the default: the folders the daemon was
started with, as before) or a folder you chose on the runner's machine. By default the runner is this machine's
(hub daemon login); --runner picks another (hub runners). The CHECK column is what the daemon found at the folder:
ok, not found, not a git repo, or a different remote (none of the folder's remotes is the repo); "set by environment" says
--home / HUB_DAEMON_HOMES of that run names the repo and wins over your choice.

The folder is the one local path the hub keeps: only you and that runner's daemon read it, never other people,
agents or inventories.`,
		Example: "  hub runner repos\n  hub runner repos set github.com/acme/web-app --folder ~/src/acme/web-app\n  hub runner repos set github.com/acme/web-app --automatic",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			id, _, err := placementRunnerID(opts, s, runner)
			if err != nil {
				return err
			}
			all, err := listAll(func(after *string) ([]client.RunnerRepoPlacement, *string, error) {
				resp, err := s.api.ListRunnerRepoPlacementsWithResponse(cmd.Context(), id, &client.ListRunnerRepoPlacementsParams{After: after, Limit: intp(200)})
				if err = checkBody(s.server, resp, err); err != nil {
					return nil, nil, err
				}
				return resp.JSON200.Data, resp.JSON200.NextCursor, nil
			})
			if err != nil {
				return err
			}
			if opts.json {
				if all == nil {
					all = []client.RunnerRepoPlacement{}
				}
				return encode(stdout, all)
			}
			return printPlacements(stdout, all)
		},
	}
	cmd.PersistentFlags().StringVar(&runner, "runner", "", "the runner (run_…, from hub runners); default: this machine's")
	cmd.AddCommand(newRunnerReposSetCmd(opts, stdin, stdout, stderr, &runner))
	return cmd
}

func newRunnerReposSetCmd(opts *options, stdin io.Reader, stdout, stderr io.Writer, runner *string) *cobra.Command {
	var folder string
	var automatic bool
	cmd := &cobra.Command{
		Use:   "set <repo> (--folder <path> | --automatic)",
		Short: "Choose where a runner works in a repo (owner-only)",
		Long: `Choose a folder for a repo (github.com/acme/web-app, any form of its remote, or its id repo_…), or go back to
automatic. The folder is on the runner's machine: absolute, or under home as ~/src/acme/web-app. The daemon
checks it (it exists, is a git repo, one of its remotes is the repo) and works in it for that repo; a folder named to
the daemon with --home or HUB_DAEMON_HOMES wins. Clearing or replacing a folder removes it from the hub, as does
revoking the runner.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if automatic == (folder != "") {
				return &exitError{code: ExitUsage, msg: "give --folder <path> or --automatic", hint: "hub runner repos set github.com/acme/web-app --folder ~/src/acme/web-app"}
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			id, here, err := placementRunnerID(opts, s, *runner)
			if err != nil {
				return err
			}
			body := client.SetRunnerRepoPlacementRequest{Mode: client.RepoPlacementAutomatic}
			if !automatic {
				if folder, err = placementFolder(folder, here); err != nil {
					return err
				}
				body = client.SetRunnerRepoPlacementRequest{Mode: client.RepoPlacementFolder, Folder: &folder}
			}
			repo, err := repoID(cmd, s, args[0])
			if err != nil {
				return err
			}
			question := "Make runner " + id + " work in " + folder + " for " + args[0] + " on " + s.server + "?"
			if automatic {
				question = "Make runner " + id + " work where it decides itself for " + args[0] + " on " + s.server + "?"
			}
			if err := confirmOwnerAction(opts, stdin, stderr, "hub runner repos set", question); err != nil {
				return err
			}
			resp, err := s.api.SetRunnerRepoPlacementWithResponse(cmd.Context(), id, repo, &client.SetRunnerRepoPlacementParams{IdempotencyKey: newKey("")}, body)
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			_, err = fmt.Fprintf(stdout, "%s: %s. The daemon checks it within about 30 seconds: hub runner repos.\n", resp.JSON200.Repo, placementLabel(*resp.JSON200))
			return err
		},
	}
	cmd.Flags().StringVar(&folder, "folder", "", "the folder on the runner's machine: absolute, or ~/…")
	cmd.Flags().BoolVar(&automatic, "automatic", false, "let the daemon decide, as before")
	return cmd
}

// placementRunnerID is the runner whose placements the command is about: --runner, else this machine's. here says it
// is this machine's, so a relative folder means one of this machine's.
func placementRunnerID(opts *options, s *session, flag string) (id string, here bool, err error) {
	key, ok, err := runnerKeyFor(opts.sys.env, s.server)
	if err != nil {
		return "", false, err
	}
	switch {
	case flag != "":
		return flag, ok && key.RunnerID == flag, nil
	case ok:
		return key.RunnerID, true, nil
	}
	return "", false, &exitError{code: ExitUsage, msg: "this machine has no runner: say which one with --runner <id>", hint: "list your runners with hub runners, or register this machine with hub daemon login"}
}

// placementFolder is the folder as the hub takes it: absolute or ~/…; a relative one is this machine's (here) or an error.
func placementFolder(folder string, here bool) (string, error) {
	if filepath.IsAbs(folder) || folder == "~" || strings.HasPrefix(folder, "~/") {
		return folder, nil
	}
	if !here {
		return "", &exitError{code: ExitUsage, msg: "the folder must be absolute (/…) or ~/… for a runner on another machine", hint: "give e.g. ~/src/acme/web-app"}
	}
	abs, err := filepath.Abs(folder)
	if err != nil {
		return "", &exitError{code: ExitUsage, msg: err.Error()}
	}
	return abs, nil
}

func placementLabel(p client.RunnerRepoPlacement) string {
	if p.Mode == client.RepoPlacementFolder && p.Folder != nil {
		return *p.Folder
	}
	return "automatic"
}

func checkLabel(p client.RunnerRepoPlacement) string {
	if p.Check == nil {
		if p.Mode == client.RepoPlacementFolder {
			return "waiting for the daemon"
		}
		return "-"
	}
	switch *p.Check {
	case client.RepoPlacementOk:
		return "ok"
	case client.RepoPlacementNotFound:
		return "folder not found"
	case client.RepoPlacementNotARepo:
		return "not a git repo"
	case client.RepoPlacementDifferentRemote:
		return "a different remote"
	case client.RepoPlacementSetByEnvironment:
		return "set by environment"
	}
	return string(*p.Check)
}

func printPlacements(w io.Writer, placements []client.RunnerRepoPlacement) error {
	if len(placements) == 0 {
		_, err := fmt.Fprintln(w, "No repos on the org's list yet. An admin adds one with hub admin repos add <remote>.")
		return err
	}
	tw := tabwriter.NewWriter(w, 0, 2, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "REPO\tWORKS IN\tCHECK")
	for _, p := range placements {
		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\n", p.Repo, placementLabel(p), checkLabel(p))
	}
	if err := tw.Flush(); err != nil {
		return err
	}
	_, err := fmt.Fprintln(w, "(hub runner repos set <repo> --folder <path> | --automatic)")
	return err
}
