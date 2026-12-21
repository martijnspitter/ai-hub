package cli

import (
	"fmt"
	"io"
	"regexp"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

const diffCompareHelp = `Show what changed in a diff between two of its versions ("what changed since v1"): the change between their head commits,
as a diff like any other. The hub has no checkout, so it asks the source: for the versions of a pull request, GitHub's compare of the
two heads (read-only, through the org's GitHub App). The first ask fetches it and keeps it in the thread, in no version chain; the
next ask for the same pair, by anyone who can read the thread, returns the kept one and fetches nothing. Nothing is posted as a message.

Name the two versions by their art_… ids (the earlier first), or one version and a range of version numbers, oldest first:
hub diff compare art_01… v1..v3 (hub artifact get art_01… --json lists the versions).

There is no comparison when the hub can't tell what changed, and it says why: a version with no commit (a --worktree diff: commit
it and post the diff from the commit, exit code 4), versions that did not come from a pull request (a local --range or --commit: the
hint gives the hub diff post --range that posts the same change, exit 4), history rewritten by a force-push or a rebase (exit 4),
no GitHub connection (exit 4), GitHub out of reach (exit 10, nothing is kept). Comments stay on the version they were made on:
a comparison has none.`

var versionRange = regexp.MustCompile(`^v(\d+)\.\.v(\d+)$`)

func newDiffCompareCmd(opts *options, stdout io.Writer) *cobra.Command {
	var key string
	cmd := &cobra.Command{
		Use:   "compare <earlier art_…> (<later art_…> | v<m>..v<n>)",
		Short: "Show what changed in a diff between two of its versions (fetched from the source once, kept in the thread)",
		Long:  diffCompareHelp,
		Example: `  hub diff compare art_01jd7k6n9fexbr5q2w8y3zt4hc art_01jd7k6n9fexbr5q2w8y3zt4hd
  hub diff compare art_01jd7k6n9fexbr5q2w8y3zt4hd v1..v2
  hub diff compare art_01jd7k6n9fexbr5q2w8y3zt4hd v1..v3 --json`,
		Args: cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			from, to := args[0], args[1]
			if m := versionRange.FindStringSubmatch(args[1]); m != nil {
				if from, to, err = versionsByNumber(cmd, s, args[0], m[1], m[2]); err != nil {
					return err
				}
			}
			resp, err := s.api.GetDiffComparisonWithResponse(cmd.Context(), to,
				&client.GetDiffComparisonParams{IdempotencyKey: newKey(key)}, client.GetDiffComparisonRequest{From: from})
			if err = checkBody(s.server, resp, err); err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, resp.JSON200)
			}
			content, err := s.api.GetArtifactContentWithResponse(cmd.Context(), resp.JSON200.Artifact.Id, &client.GetArtifactContentParams{})
			if err != nil {
				return unreachable(s.server, err)
			}
			if content.ApplicationvndAiHubDiffJSON200 == nil {
				return problemOfResponse(content)
			}
			return printComparison(stdout, s.server, resp.JSON200.Artifact, *content.ApplicationvndAiHubDiffJSON200)
		},
	}
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry safely")
	return cmd
}

// versionsByNumber turns v<m>..v<n> into the ids of the m-th and n-th version (oldest first) of the diff that art is a version of.
func versionsByNumber(cmd *cobra.Command, s *session, art, m, n string) (from, to string, err error) {
	resp, err := s.api.GetArtifactWithResponse(cmd.Context(), art)
	if err = checkBody(s.server, resp, err); err != nil {
		return "", "", err
	}
	versions := resp.JSON200.Versions
	pick := func(s string) (string, error) {
		i, _ := strconv.Atoi(s)
		if i < 1 || i > len(versions) {
			return "", designUsage(fmt.Sprintf("v%d is not a version of this diff: it has %s", i, plural(len(versions), "version")),
				"count the versions oldest first; hub artifact get "+art+" --json lists them")
		}
		return versions[i-1].Id, nil
	}
	if from, err = pick(m); err != nil {
		return "", "", err
	}
	to, err = pick(n)
	return from, to, err
}

func printComparison(w io.Writer, server string, art client.Artifact, d client.DiffContentV1) error {
	st := d.Stats
	counts := fmt.Sprintf("%s, +%d -%d", plural(st.Files, "file"), st.Additions, st.Deletions)
	if st.Collapsed > 0 {
		counts += fmt.Sprintf(", %d collapsed", st.Collapsed)
	}
	if art.Compare != nil {
		_, _ = fmt.Fprintf(w, "Changes from %s to %s (kept as %s): %s\n", art.Compare.From, art.Compare.To, art.Id, art.Name)
	}
	_, _ = fmt.Fprintf(w, "  %s\n", counts)
	for _, f := range d.Files {
		_, _ = fmt.Fprintf(w, "  %s %s  +%d -%d\n", f.Status, f.Path, f.Additions, f.Deletions)
	}
	if d.Omitted != nil {
		_, _ = fmt.Fprintf(w, "  …and %d more files, on GitHub: %s\n", d.Omitted.Files, d.Omitted.Url)
	}
	_, err := fmt.Fprintf(w, "  open: %s\n  the rows: hub artifact get %s\n", diffURL(server, art.ThreadId, art.Id), art.Id)
	return err
}
