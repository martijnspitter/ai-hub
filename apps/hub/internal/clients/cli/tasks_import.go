package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// `hub tasks import-github` (#298): a one-off importer that makes a task of a GitHub issue, so a work queue can live
// in a channel as tasks. It shells out to the local `gh` (the hub has no GitHub integration, ADR-0009), with
// arguments only (never a shell string) and no token in argv; the issue is the ref `issue:owner/repo#N`, and
// importing it twice finds the first task instead of making a second.

const maxImportTitleRunes = 200

type ghIssue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
	Body   string `json:"body"`
	URL    string `json:"url"`
	State  string `json:"state"`
	Labels []struct {
		Name string `json:"name"`
	} `json:"labels"`
}

var (
	ghIssueURL = regexp.MustCompile(`^https://[^/]+/([^/]+/[^/]+)/issues/(\d+)$`)
	// "Blocked by #12", "Depends on #12, #13": issues of the same repo that must be done first.
	ghDependsLine = regexp.MustCompile(`(?im)^[\s>*-]*(?:blocked by|depends on)\b[: ]*(.*)$`)
	ghIssueNumber = regexp.MustCompile(`#(\d+)`)
)

func fetchGitHubIssue(ctx context.Context, number int, repo string) (ghIssue, string, error) {
	gh, err := exec.LookPath("gh")
	if err != nil {
		return ghIssue{}, "", &exitError{
			code: ExitUsage, msg: "the GitHub CLI (gh) isn't installed or isn't on your PATH",
			hint: "install it from https://cli.github.com and sign in with `gh auth login`, then try again",
		}
	}
	args := []string{"issue", "view", strconv.Itoa(number), "--json", "number,title,body,labels,url,state"}
	if repo != "" {
		args = append(args, "-R", repo)
	}
	cmd := exec.CommandContext(ctx, gh, args...)
	var stderr strings.Builder
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return ghIssue{}, "", &exitError{
			code: ExitUsage, msg: "gh couldn't read issue " + strconv.Itoa(number) + ": " + msg,
			hint: "check the number, --repo, and that `gh auth status` is signed in",
		}
	}
	var issue ghIssue
	if err := json.Unmarshal(out, &issue); err != nil || issue.Number == 0 || issue.Title == "" {
		return ghIssue{}, "", &exitError{code: ExitUsage, msg: "gh returned something that isn't an issue", hint: "run `gh issue view " + strconv.Itoa(number) + " --json number,title,body,labels,url,state` to see"}
	}
	m := ghIssueURL.FindStringSubmatch(issue.URL)
	if m == nil {
		return ghIssue{}, "", &exitError{code: ExitUsage, msg: "gh returned an unexpected issue URL", hint: "only github.com-style issue URLs are imported"}
	}
	return issue, m[1], nil
}

func issueRef(repo string, number int) string { return fmt.Sprintf("issue:%s#%d", repo, number) }

// dependencyNumbers lists the issue numbers a body names after "Blocked by" or "Depends on".
func dependencyNumbers(body string) []int {
	var nums []int
	seen := map[int]bool{}
	for _, line := range ghDependsLine.FindAllStringSubmatch(body, -1) {
		for _, n := range ghIssueNumber.FindAllStringSubmatch(line[1], -1) {
			v, _ := strconv.Atoi(n[1])
			if v > 0 && !seen[v] {
				seen[v] = true
				nums = append(nums, v)
			}
		}
	}
	return nums
}

// issueLabels maps GitHub labels like area/web to task labels (area=web); others are left out.
func issueLabels(issue ghIssue) map[string]string {
	out := map[string]string{}
	for _, l := range issue.Labels {
		if k, v, ok := strings.Cut(strings.ToLower(l.Name), "/"); ok && k != "" && v != "" && len(out) < 8 {
			out[k] = v
		}
	}
	return out
}

func truncateRunes(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

func newTasksImportGitHubCmd(opts *options, stdout, stderr io.Writer) *cobra.Command {
	var issueNumber int
	var channel, repo, assignee, key string
	var labels, dependsOn []string
	cmd := &cobra.Command{
		Use:   "import-github --issue <n> --channel <name> [--repo owner/repo] [--label key=value] [--depends-on tsk_…]",
		Short: "Make a task of a GitHub issue, once (calls your local gh; the hub has no GitHub integration)",
		Long: `Import one GitHub issue as a task in a channel: the title, a ref issue:owner/repo#n, and the labels of the form
area/web as area=web. It runs your local gh (sign in with gh auth login); --repo picks another repository than the
current directory's. Importing the same issue into the same channel twice finds the first task and changes nothing.

Order: "Blocked by #12" or "Depends on #12" lines in the issue body become depends_on when that issue is already a task
in the channel (import it first; otherwise a note says it was left out). --depends-on adds task ids yourself.

  hub tasks import-github --issue 267 --channel queue --label lane=web
  hub tasks claim --ready --channel queue --label lane=web`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if issueNumber <= 0 || channel == "" {
				return &exitError{code: ExitUsage, msg: "pass --issue <number> and --channel <name>", hint: "e.g. hub tasks import-github --issue 267 --channel queue"}
			}
			channel = strings.TrimPrefix(channel, "#")
			labelMap := map[string]string{}
			for _, l := range labels {
				k, v, ok := strings.Cut(l, "=")
				if !ok || k == "" {
					return &exitError{code: ExitUsage, msg: "--label must be key=value", hint: "e.g. --label lane=web"}
				}
				labelMap[k] = v
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			issue, fullRepo, err := fetchGitHubIssue(cmd.Context(), issueNumber, repo)
			if err != nil {
				return err
			}
			ref := issueRef(fullRepo, issue.Number)

			existing, err := listChannelTasks(cmd.Context(), s, channel)
			if err != nil {
				return err
			}
			byRef := map[string]client.Task{}
			for _, t := range existing {
				for _, r := range t.Refs {
					byRef[r] = t
				}
			}
			if t, ok := byRef[ref]; ok {
				if opts.json {
					return encode(stdout, t)
				}
				return outputTask(opts, stdout, t, "Already imported as")
			}

			deps := append([]string(nil), dependsOn...)
			for _, n := range dependencyNumbers(issue.Body) {
				if n == issue.Number {
					continue
				}
				if dep, ok := byRef[issueRef(fullRepo, n)]; ok {
					deps = append(deps, dep.Id)
				} else {
					_, _ = fmt.Fprintf(stderr, "note: #%d isn't a task in #%s yet, so %s doesn't depend on it; import it first\n", n, channel, ref)
				}
			}
			for k, v := range issueLabels(issue) {
				if _, set := labelMap[k]; !set {
					labelMap[k] = v
				}
			}

			title := truncateRunes(strings.TrimSpace(issue.Title), maxImportTitleRunes)
			posted, err := s.api.PostMessageWithResponse(cmd.Context(), channel, &client.PostMessageParams{IdempotencyKey: newKey(key)},
				client.PostMessageRequest{Body: title + "\n\n" + issue.URL})
			if err != nil {
				return unreachable(s.server, err)
			}
			if posted.JSON201 == nil {
				return problemError(posted.ApplicationproblemJSONDefault, posted.StatusCode())
			}
			body := client.CreateTaskRequest{ThreadId: posted.JSON201.ThreadId, Title: title, Refs: &[]string{ref}}
			if len(labelMap) > 0 {
				body.Labels = &labelMap
			}
			if len(deps) > 0 {
				body.DependsOn = &deps
			}
			if assignee != "" {
				body.AssigneeHint = &assignee
			}
			resp, err := s.api.CreateTaskWithResponse(cmd.Context(), &client.CreateTaskParams{IdempotencyKey: newKey(taskKey(key, channel))}, body)
			if err != nil {
				return unreachable(s.server, err)
			}
			if resp.JSON201 == nil {
				return problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
			}
			if issue.State != "" && !strings.EqualFold(issue.State, "open") {
				_, _ = fmt.Fprintf(stderr, "note: the issue is %s on GitHub; the task is open anyway\n", strings.ToLower(issue.State))
			}
			return outputTask(opts, stdout, *resp.JSON201, "Imported")
		},
	}
	cmd.Flags().IntVar(&issueNumber, "issue", 0, "the GitHub issue number")
	cmd.Flags().StringVar(&channel, "channel", "", "the channel to make the task in (e.g. queue)")
	cmd.Flags().StringVar(&repo, "repo", "", "owner/repo (default: the repository of the current directory, as gh decides)")
	cmd.Flags().StringArrayVar(&labels, "label", nil, "a task label, key=value (repeat for several)")
	cmd.Flags().StringArrayVar(&dependsOn, "depends-on", nil, "a task that must be done first (tsk_…, repeat for several)")
	cmd.Flags().StringVar(&assignee, "assignee", "", "who the task is meant for: a handle like bob or bob/agent")
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to retry a write safely")
	return cmd
}

// listChannelTasks lists every task of a channel, in any state.
func listChannelTasks(ctx context.Context, s *session, channel string) ([]client.Task, error) {
	params := &client.ListTasksParams{Limit: intp(200), Channel: &channel}
	var all []client.Task
	for {
		resp, err := s.api.ListTasksWithResponse(ctx, params)
		if err != nil {
			return nil, unreachable(s.server, err)
		}
		if resp.JSON200 == nil {
			return nil, problemError(resp.ApplicationproblemJSONDefault, resp.StatusCode())
		}
		all = append(all, resp.JSON200.Data...)
		if params.After = resp.JSON200.NextCursor; params.After == nil {
			return all, nil
		}
	}
}
