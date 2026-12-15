package domain

import (
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

// A command run from a channel starts its own thread (ADR-0038 note, #769): the root is the invoker's, its first line the thread's
// title (the title asked for, else the command line as typed) and the command line under it, and the invocation is recorded in that
// new thread, in the same command. These are the pure parts of it; the posting is messaging's.

// MaxTitleRunes is the longest title of a thread started by a command: the length the thread's title is cut to everywhere
// (ThreadSearchResult.title).
const MaxTitleRunes = 120

// errThreadOrSpace says a run names its place wrongly: both fields are named, so a client points at both.
func errThreadOrSpace(msg string) *kernel.Error {
	e := kernel.Invalid("thread_or_space", msg,
		"Name the thread it runs in (thread, hub command run --thread msg_…) or a channel to start a new one in (space, hub command run --channel <name>), not both.")
	e.Fields = []kernel.FieldError{
		{Field: "/thread", Code: e.Code, Detail: "the thread to run in"},
		{Field: "/space", Code: e.Code, Detail: "or the channel to start one in"},
	}
	return e
}

func titleError(code, msg, hint string) *kernel.Error {
	e := kernel.Invalid(code, msg, hint)
	e.Fields = []kernel.FieldError{{Field: "/title", Code: code, Detail: msg}}
	return e
}

// CheckTarget checks where a run happens: exactly one of a thread (any message id of it) and a space (a channel, to start a thread
// in), and a title and a repo only with a space: the title one line of at most MaxTitleRunes characters. A refusal names its fields.
// Whether a repo is a remote the hub knows is messaging's to check (the same checks as post_message's).
func CheckTarget(thread, space, title, repo string) error {
	switch {
	case thread == "" && space == "":
		return errThreadOrSpace("a command runs in a thread, and this names none")
	case thread != "" && space != "":
		return errThreadOrSpace("a command runs in one thread: this names a thread and a channel")
	case thread != "" && title != "":
		return titleError("title_needs_space", "a title is for the thread a command starts in a channel; this runs in an existing thread",
			"Drop the title, or name a channel (space, hub command run --channel) instead of the thread.")
	case thread != "" && repo != "":
		e := kernel.Invalid("repo_needs_space", "a repo is for the thread a command starts in a channel; this runs in an existing thread, which has its own",
			"Drop the repo, or name a channel (space, hub command run --channel) instead of the thread.")
		e.Fields = []kernel.FieldError{{Field: "/repo", Code: e.Code, Detail: e.Message}}
		return e
	case title == "":
		return nil
	}
	switch trimmed := strings.TrimSpace(title); {
	case trimmed == "" || strings.ContainsAny(trimmed, "\r\n"):
		return titleError("invalid_title", "a title is one line of text", "Write the title on one line, or leave it out to use the command line.")
	case utf8.RuneCountInString(trimmed) > MaxTitleRunes:
		return titleError("invalid_title", "a title is at most 120 characters", "Shorten the title, or leave it out to use the command line.")
	}
	return nil
}

// Listed names a command of the catalog a member can run: enough to say how it is typed.
type Listed struct {
	ExtensionID string
	ID          string
	Source      string
}

// SlashID is how a command is typed after the slash: its own id, unless another command competes for it (then `<extension>/<id>`).
// A linked command wins the bare id over the hub's; two linked ones sharing an id both go in full. The web's composer and
// `hub command run` resolve a bare id the same way.
func SlashID(c Listed, all []Listed) string {
	for _, other := range all {
		if (other.ExtensionID != c.ExtensionID || other.ID != c.ID) && other.ID == c.ID && (c.Source == SourceHub || other.Source == SourceLinked) {
			return c.ExtensionID + "/" + c.ID
		}
	}
	return c.ID
}

var namedValue = regexp.MustCompile(`^[a-z0-9-]+=`)

// CommandLine is the line a run reads as when typed: `/review acme/web-app#812 focus=tests`: the slash id, the first declared
// argument as plain words, the others as `name=value`, in declared order; a value of several words in double quotes. Only the
// values given are in it, never a default. It is text for people (and for the web's composer to parse again), never what runs.
func CommandLine(slashID string, cmd Command, given map[string]string) string {
	var b strings.Builder
	b.WriteString("/" + slashID)
	for i, a := range cmd.Args {
		v := strings.ReplaceAll(given[a.ID], `"`, "")
		if v == "" {
			continue
		}
		if strings.ContainsFunc(v, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' }) {
			v = `"` + v + `"`
		}
		if i == 0 && !namedValue.MatchString(v) {
			b.WriteString(" " + v)
		} else {
			b.WriteString(" " + a.ID + "=" + v)
		}
	}
	return b.String()
}

// RootBody is the body of the root a run starts a thread with: the command line alone when no title was asked for (it is the
// title), else the title on the first line and the command line under it.
func RootBody(title, commandLine string) string {
	title = strings.TrimSpace(title)
	if title == "" {
		return commandLine
	}
	return title + "\n\n" + commandLine
}
