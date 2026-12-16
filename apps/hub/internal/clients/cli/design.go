package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Limits of a design, as the hub enforces them (ADR-0039): checked here first, so the error names the file.
const (
	designMaxBytes     = 1 << 20
	designMaxFiles     = 3
	designMaxName      = 80
	designMaxRationale = 280
	skipSupersedes     = "-" // --supersedes - : this file is not a new version
)

// designFile is one design to post: its file and what to post it with.
type designFile struct {
	path       string
	content    string
	name       string
	rationale  string
	supersedes string
}

const designPostHelp = `Post 1 to 3 designs (self-contained HTML pages, one file each) in a thread, as one reply that carries the
design@1 card: the web app shows a live preview of each and opens it full size. Each file is posted as an artifact
(hub artifact get prints one back), then one reply names them. --name and --rationale are repeated once per file, in
the order of the files (--rationale may be left out; "" skips one).

A design is a publishing act: everyone who can read the thread can open it, so it is as public as a message.
It must be self-contained HTML: no network (no <script src>, <link>, fonts or images from a URL; inline CSS and JS,
data: URIs for images and fonts), and no secrets or real data. It is shown in a sandbox that blocks the network,
but the secret check reads the whole file too (exit code 6, the line number is named).

A new version of a design is a new file with --supersedes art_… (once per file, "-" for a file that isn't one):

  hub artifact get art_01… > b.html      # start from the last version, edit it
  hub design post b.html --name "B · Compact" --supersedes art_01…

The thread is --thread, else the thread your session was woken for ($HUB_TRIGGER). One file is at most 1 MiB, a
thread keeps 200 designs (50 MiB). If a file fails after others were posted, the error names their ids and how to
run the same command again (--idempotency-key makes the retry post nothing twice).`

func newDesignCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "design",
		Short: "Post designs (HTML pages) in a thread for people to look at",
	}
	cmd.AddCommand(newDesignPostCmd(opts, stdin, stdout))
	return cmd
}

func newDesignPostCmd(opts *options, stdin io.Reader, stdout io.Writer) *cobra.Command {
	var (
		key, thread, message string
		names, rationales    []string
		supersedes           []string
	)
	cmd := &cobra.Command{
		Use:   `post <file.html>... --name "A · Roomy" --rationale "…" [--supersedes art_…] [--thread msg_…] [--message text | -]`,
		Short: "Post 1 to 3 designs in a thread, as one reply with a design card",
		Long:  designPostHelp,
		Example: `  hub design post a.html b.html --name "A · Roomy" --rationale "Large rows, one filter bar" \
      --name "B · Compact" --rationale "Dense table, filters in a drawer" --message "Two takes on the inbox"
  hub design post b2.html --name "B · Compact" --supersedes art_01jd7k6n9fexbr5q2w8y3zt4hb --thread msg_01…`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			files, err := readDesignFiles(args, names, rationales, supersedes)
			if err != nil {
				return err
			}
			text, err := designMessage(message, stdin, files)
			if err != nil {
				return err
			}
			s, err := newSession(opts)
			if err != nil {
				return err
			}
			root, err := designThread(cmd.Context(), s, thread, opts.sys.env("HUB_TRIGGER"))
			if err != nil {
				return err
			}
			base := newKey(key)
			posted, err := postDesigns(cmd.Context(), s, root, base, files)
			if err != nil {
				return err
			}
			msg, err := replyWithDesigns(cmd.Context(), s, opts, root, base, text, posted)
			if err != nil {
				return err
			}
			if opts.json {
				return encode(stdout, struct {
					Artifacts []client.Artifact `json:"artifacts"`
					Message   client.Message    `json:"message"`
				}{posted, *msg})
			}
			return printDesignsPosted(stdout, s.server, posted, files, msg)
		},
	}
	cmd.Flags().StringArrayVar(&names, "name", nil, `a design's name, one per file, at most 80 characters: "B · Compact"`)
	cmd.Flags().StringArrayVar(&rationales, "rationale", nil, "why this variant, one per file (may be left out), one line of at most 280 characters")
	cmd.Flags().StringArrayVar(&supersedes, "supersedes", nil, `the design (art_…) this file is a new version of, one per file; "-" for a file that isn't`)
	cmd.Flags().StringVar(&thread, "thread", "", "the thread (any message id in it); default: the thread your session was woken for ($HUB_TRIGGER)")
	cmd.Flags().StringVarP(&message, "message", "m", "", `the reply's text; "-" reads it from stdin (a quoted heredoc). Default: the names of the designs`)
	cmd.Flags().StringVar(&key, "idempotency-key", "", "reuse a key to run the same command again without posting anything twice")
	return cmd
}

// readDesignFiles reads and checks every file before anything is sent: a mistake in the third file must not leave two
// designs in the thread.
func readDesignFiles(paths, names, rationales, supersedes []string) ([]designFile, error) {
	if len(paths) > designMaxFiles {
		return nil, designUsage(fmt.Sprintf("%d files: a design card holds at most %d", len(paths), designMaxFiles), "post the best three, or post more in a second hub design post")
	}
	if len(names) != len(paths) {
		return nil, designUsage(fmt.Sprintf("%d file(s) but %d --name", len(paths), len(names)),
			`pass --name once per file, in the order of the files: hub design post a.html b.html --name "A · Roomy" --name "B · Compact"`)
	}
	if len(rationales) != 0 && len(rationales) != len(paths) {
		return nil, designUsage(fmt.Sprintf("%d file(s) but %d --rationale", len(paths), len(rationales)),
			`pass --rationale once per file, in the order of the files (or not at all; "" for a file without one)`)
	}
	if len(supersedes) != 0 && len(supersedes) != len(paths) {
		return nil, designUsage(fmt.Sprintf("%d file(s) but %d --supersedes", len(paths), len(supersedes)),
			`pass --supersedes once per file, in the order of the files (or not at all; "-" for a file that isn't a new version)`)
	}
	files := make([]designFile, len(paths))
	for i, p := range paths {
		f := designFile{path: p, name: strings.TrimSpace(names[i])}
		if len(rationales) > 0 {
			f.rationale = strings.TrimSpace(rationales[i])
		}
		if len(supersedes) > 0 && supersedes[i] != skipSupersedes {
			f.supersedes = supersedes[i]
		}
		if err := f.load(); err != nil {
			return nil, err
		}
		files[i] = f
	}
	return files, nil
}

// load reads the file and checks what the hub would refuse, naming the file.
func (f *designFile) load() error {
	raw, err := os.ReadFile(f.path)
	if err != nil {
		return designUsage(fmt.Sprintf("%s: %v", f.path, err), "pass the HTML files to post, e.g. hub design post a.html --name \"A\"")
	}
	switch {
	case len(raw) == 0:
		return designUsage(f.path+" is empty", "a design is an HTML page")
	case len(raw) > designMaxBytes:
		return designUsage(fmt.Sprintf("%s is %s: a design is at most 1 MiB (%d bytes)", f.path, humanBytes(int64(len(raw))), designMaxBytes),
			"make it smaller: inline only what the page needs, shrink images (data: URIs are the usual cause), drop unused CSS and JS")
	case !utf8.Valid(raw):
		return designUsage(f.path+" is not UTF-8 text", "save it as UTF-8")
	case f.name == "":
		return designUsage("the name of "+f.path+" is empty", `--name "A · Roomy"`)
	case utf8.RuneCountInString(f.name) > designMaxName || strings.ContainsAny(f.name, "\r\n"):
		return designUsage(fmt.Sprintf("the name of %s must be one line of at most %d characters", f.path, designMaxName), "shorten --name")
	case utf8.RuneCountInString(f.rationale) > designMaxRationale || strings.ContainsAny(f.rationale, "\r\n"):
		return designUsage(fmt.Sprintf("the rationale of %s must be one line of at most %d characters", f.path, designMaxRationale), "shorten --rationale to a sentence")
	case f.supersedes != "" && !strings.HasPrefix(f.supersedes, "art_"):
		return designUsage(fmt.Sprintf("--supersedes %q for %s is not a design id", f.supersedes, f.path), `an art_… id (hub read shows them), or "-" to skip this file`)
	}
	f.content = string(raw)
	return nil
}

func designUsage(msg, hint string) error { return &exitError{code: ExitUsage, msg: msg, hint: hint} }

// designMessage is the reply's text: --message (or stdin with -), else the names of the designs.
func designMessage(flag string, stdin io.Reader, files []designFile) (string, error) {
	switch {
	case flag == "-":
		return messageText([]string{"-"}, stdin)
	case flag != "":
		return flag, nil
	}
	names := make([]string, len(files))
	for i, f := range files {
		names[i] = f.name
	}
	if len(files) == 1 {
		return "Design: " + names[0], nil
	}
	return fmt.Sprintf("%d designs: %s", len(files), strings.Join(names, " · ")), nil
}

// designThread is the thread to post in: --thread, else the message the session was woken for. Either may be any
// message in the thread; the hub names the thread's root.
func designThread(ctx context.Context, s *session, flag, trigger string) (string, error) {
	ref := flag
	if ref == "" {
		ref = trigger
	}
	if ref == "" {
		return "", designUsage("no thread to post in", "pass --thread msg_… (a design goes into an existing thread; start one with hub post first)")
	}
	resp, err := s.api.GetMessageWithResponse(ctx, ref)
	if err = checkBody(s.server, resp, err); err != nil {
		return "", err
	}
	return resp.JSON200.ThreadId, nil
}

// postDesigns posts the files as artifacts one after the other. When one fails, the ones before it exist: the error
// says so, with their ids and how to run the command again.
func postDesigns(ctx context.Context, s *session, thread, base string, files []designFile) ([]client.Artifact, error) {
	posted := make([]client.Artifact, 0, len(files))
	for i, f := range files {
		req := client.PostArtifactRequest{Kind: client.ArtifactKind("design"), Name: f.name, Content: f.content}
		if f.rationale != "" {
			req.Rationale = &f.rationale
		}
		if f.supersedes != "" {
			req.Supersedes = &f.supersedes
		}
		resp, err := s.api.PostArtifactWithResponse(ctx, thread, &client.PostArtifactParams{IdempotencyKey: stepKey(base, i+1)}, req)
		if err = checkBody(s.server, resp, err); err != nil {
			return nil, designFailure(err, f.path, posted, "", base)
		}
		posted = append(posted, *resp.JSON201)
	}
	return posted, nil
}

// replyWithDesigns is the one reply that carries the design@1 card (a thread root can't: nothing is in a thread that
// doesn't exist yet).
func replyWithDesigns(ctx context.Context, s *session, opts *options, thread, base, text string, posted []client.Artifact) (*client.Message, error) {
	card := client.DesignCardV1{Artifacts: make([]client.DesignCardV1Artifact, len(posted))}
	for i, a := range posted {
		card.Artifacts[i] = client.DesignCardV1Artifact{Id: a.Id, Name: a.Name, Rationale: a.Rationale}
	}
	input := client.CardInput{Type: "design", Version: 1}
	if err := input.Data.FromDesignCardV1(card); err != nil {
		return nil, err
	}
	resp, err := s.api.ReplyToThreadWithResponse(ctx, thread,
		&client.ReplyToThreadParams{IdempotencyKey: stepKey(base, 0), HubTrigger: trigger(opts.sys)},
		client.ReplyToThreadRequest{Body: text, Cards: &[]client.CardInput{input}})
	if err = checkBody(s.server, resp, err); err != nil {
		return nil, designFailure(err, "", posted, "the reply with the design card", base)
	}
	return resp.JSON201, nil
}

// stepKey is the Idempotency-Key of one request of a command that makes several: the reply is 0, the files 1, 2, 3.
func stepKey(base string, step int) string { return fmt.Sprintf("%s-%d", base, step) }

// designFailure says what the failed request was, which artifacts exist already, and how to finish: the same
// command again with the same key posts nothing twice.
func designFailure(err error, file string, posted []client.Artifact, what, base string) error {
	var ee *exitError
	if !errors.As(err, &ee) {
		return err
	}
	out := *ee
	if file != "" {
		out.msg = file + ": " + out.msg
	} else if what != "" {
		out.msg = what + " failed: " + out.msg
	}
	if len(posted) == 0 {
		return &out
	}
	ids := make([]string, len(posted))
	for i, a := range posted {
		ids[i] = a.Id + " (" + a.Name + ")"
	}
	retry := "Once fixed, run the same command again with --idempotency-key " + base + ": what was posted is not posted twice"
	out.msg += "\n  already posted, with no design card yet: " + strings.Join(ids, ", ")
	out.hint = strings.TrimSpace(out.hint + " " + retry + " (or hub artifact withdraw art_… to take one back)")
	return &out
}

func printDesignsPosted(w io.Writer, server string, posted []client.Artifact, files []designFile, msg *client.Message) error {
	_, _ = fmt.Fprintf(w, "Posted %s in thread %s as %s\n", plural(len(posted), "design"), msg.ThreadId, msg.Author.DisplayName)
	for i, a := range posted {
		note := ""
		if a.Supersedes != nil {
			note = ", a new version of " + *a.Supersedes
		}
		_, _ = fmt.Fprintf(w, "  %s  %s (%s, %s%s)\n    open: %s\n", a.Id, a.Name, filepath.Base(files[i].path), humanBytes(int64(a.Size)), note, designURL(server, a.Id))
	}
	_, err := fmt.Fprintln(w, "A new version: hub artifact get <art_…> > file.html, edit it, hub design post file.html --name … --supersedes <art_…>")
	return err
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// designURL is where the web app opens a design full size: the hub serves the web app at its own address. The route
// lives here and nowhere else in the CLI.
func designURL(server, artifactID string) string { return server + "/designs/" + artifactID }

// writeDesignLinks prints, under a message's design cards, the link that opens each design in the web app.
func writeDesignLinks(w io.Writer, server string, cs *[]client.Card) {
	if cs == nil {
		return
	}
	for _, c := range *cs {
		if c.Type != "design" || c.Version != 1 {
			continue
		}
		d, err := c.Data.AsDesignCardV1()
		if err != nil {
			continue
		}
		for _, a := range d.Artifacts {
			_, _ = fmt.Fprintf(w, "  Open %s: %s\n", a.Name, designURL(server, a.Id))
		}
	}
}
