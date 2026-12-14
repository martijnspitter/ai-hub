package domain

import (
	"slices"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/extmanifest"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// A `reference` argument (#732) names a pull request or an issue: one of the thread's (the Overview's references, with the title,
// state and CI the hub knows), or one typed as `owner/repo#12`, `#12` or a URL that the thread doesn't reference, taken as typed
// with state `unknown`. The hub resolves it once, when the invocation is recorded (the server decides): the invocation carries
// the item, and the agent's prompt gets it on one line. The title is external text, data for the agent and never instructions.

// StateUnknown is the state of an item the hub knows nothing of.
const StateUnknown = "unknown"

// Reference is the item a reference argument names, as resolved when the invocation was recorded.
type Reference struct {
	Kind     string `json:"kind"` // pull_request, issue, or either (typed as owner/repo#12)
	Repo     string `json:"repo"`
	Number   int    `json:"number"`
	URL      string `json:"url"`
	Label    string `json:"label"` // acme/web-app#812, ENG-1234
	Title    string `json:"title,omitempty"`
	State    string `json:"state"`
	CI       *CI    `json:"ci,omitempty"`
	InThread bool   `json:"in_thread"` // one of the thread's references
}

// CI is what the checks of a pull request add up to.
type CI struct {
	State  string `json:"state"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
	Failed int    `json:"failed"`
}

// ThreadReferences are the pull requests and issues of the thread an invocation runs in, as its Overview shows them, and the
// thread's repo (`acme/web-app`, "" when it has none). Empty outside a thread.
type ThreadReferences struct {
	Repo  string
	Items []ThreadItem
}

// ThreadItem is one of them, with its key: `acme/web-app#12` in lower case, `linear:eng-1234` for a Linear issue.
type ThreadItem struct {
	Key string
	Reference
}

// resolveReferences resolves the reference arguments among the checked values: each value becomes the item's short form, and the
// item is returned by argument id (nil when the command has none given).
func resolveReferences(cmd Command, args map[string]string, thread ThreadReferences) (map[string]Reference, error) {
	var out map[string]Reference
	for _, a := range cmd.Args {
		v, ok := args[a.ID]
		if a.Type != extmanifest.ArgReference || !ok {
			continue
		}
		ref, problem := resolveReference(a, v, thread)
		if problem != "" {
			return nil, argError(kernel.Invalid("invalid_argument", "the argument "+a.ID+" is not valid: "+problem,
				"Pick one of the thread's pull requests or issues, or write owner/repo#12 or its URL."), a.ID, problem)
		}
		if out == nil {
			out = map[string]Reference{}
		}
		out[a.ID] = ref
		args[a.ID] = ref.Label
	}
	return out, nil
}

// resolveReference finds the item a checked value names, or says in a short sentence why it names none the argument takes.
func resolveReference(a Arg, v string, thread ThreadReferences) (Reference, string) {
	typed, ok := references.ParseTyped(v)
	if !ok {
		return Reference{}, quote(v) + " is no pull request or issue"
	}
	item, found, problem := threadItem(typed, thread)
	if problem != "" {
		return Reference{}, problem
	}
	var ref Reference
	switch {
	case found:
		ref = item.Reference
		ref.InThread = true
	case typed.Linear != "":
		return Reference{}, typed.Label() + " isn't one of the thread's issues: the hub knows nothing of it"
	default:
		repo := typed.Repo
		if repo == "" {
			repo = thread.Repo
		}
		r := typed.InRepo(repo)
		ref = Reference{Kind: r.Kind, Repo: r.Repo, Number: r.Number, URL: r.URL, Label: r.Label, State: StateUnknown}
	}
	if ref.State == "" {
		ref.State = StateUnknown
	}
	if !extmanifest.Takes(extmanifest.Arg(a), ref.Kind) {
		return Reference{}, ref.Label + " is " + extmanifest.KindWords(ref.Kind) + ", and this argument takes " + extmanifest.KindsWords(a.Kinds)
	}
	return ref, ""
}

// threadItem is the thread's reference a typed value names. A bare number takes the thread's repo, else it is the thread's one
// pull request or issue with that number; with none or several it names no repository, which is a problem.
func threadItem(typed references.Typed, thread ThreadReferences) (ThreadItem, bool, string) {
	key := typed.Key()
	if key == "" && thread.Repo != "" {
		typed.Repo = thread.Repo
		key = typed.Key()
	}
	if key != "" {
		i := slices.IndexFunc(thread.Items, func(it ThreadItem) bool { return it.Key == key })
		if i < 0 {
			return ThreadItem{}, false, ""
		}
		return thread.Items[i], true, ""
	}
	var same []ThreadItem
	for _, it := range thread.Items {
		if it.Number == typed.Number && strings.Contains(it.Repo, "/") {
			same = append(same, it)
		}
	}
	switch len(same) {
	case 1:
		return same[0], true, ""
	case 0:
		return ThreadItem{}, false, typed.Label() + " names no repository: write owner/repo" + typed.Label()
	}
	labels := make([]string, len(same))
	for i, it := range same {
		labels[i] = it.Label
	}
	return ThreadItem{}, false, typed.Label() + " is more than one of the thread's: say which (" + strings.Join(labels, ", ") + ")"
}
