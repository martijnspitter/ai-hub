package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

var review = Command{ID: "review", Kind: "prompt", Title: "Review a pull request", Effects: "read", Args: []Arg{
	{ID: "pr", Title: "Pull request", Type: "reference", Required: true, Kinds: []string{"pull_request"}},
}}

// The thread's references as its Overview shows them (#732): a pull request with live state and CI, an issue, a pull request of
// another repo with the same number, and a Linear issue.
func threadRefs() ThreadReferences {
	return ThreadReferences{Repo: "acme/web-app", Items: []ThreadItem{
		{Key: "acme/web-app#812", Reference: Reference{
			Kind: "pull_request", Repo: "acme/web-app", Number: 812, URL: "https://github.com/acme/web-app/pull/812",
			Label: "acme/web-app#812", Title: "Fix login", State: "open", CI: &CI{State: "passed", Done: 5, Total: 5},
		}},
		{Key: "acme/web-app#77", Reference: Reference{
			Kind: "issue", Repo: "acme/web-app", Number: 77, URL: "https://github.com/acme/web-app/issues/77",
			Label: "acme/web-app#77", Title: "Login fails", State: "open",
		}},
		{Key: "acme/api#812", Reference: Reference{
			Kind: "pull_request", Repo: "acme/api", Number: 812, URL: "https://github.com/acme/api/pull/812",
			Label: "acme/api#812", State: "merged",
		}},
		{Key: "linear:eng-1234", Reference: Reference{
			Kind: "issue", Repo: "ENG", Number: 1234, URL: "https://linear.app/acme/issue/ENG-1234",
			Label: "ENG-1234", Title: "Login", State: "open",
		}},
	}}
}

func reviewRun(value string, refs ThreadReferences) Run {
	return Run{
		InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "hub", AgentID: "agt_anna", InvokerID: "usr_anna", ThreadID: "msg_1",
		OwnerTurn: true, Args: map[string]string{"pr": value}, Thread: refs,
	}
}

func invokedWith(ref Reference) CommandInvoked {
	return CommandInvoked{
		InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "hub", CommandID: "review", Kind: "prompt", Effects: "read",
		AgentID: "agt_anna", InvokerID: "usr_anna", ThreadID: "msg_1", Args: map[string]string{"pr": ref.Label},
		References: map[string]Reference{"pr": ref},
	}
}

func TestAReferenceOfTheThreadIsResolvedWithItsStateAndCI(t *testing.T) {
	want := threadRefs().Items[0].Reference
	want.InThread = true
	for _, typed := range []string{"acme/web-app#812", "Acme/Web-App#812", "#812", "812", "https://github.com/acme/web-app/pull/812"} {
		kerneltest.Given(t, state{}, none).When(run(&review, reviewRun(typed, threadRefs()))).Then(invokedWith(want))
	}
}

func TestABareNumberWithoutARepoIsTheThreadsOneReferenceWithThatNumber(t *testing.T) {
	refs := threadRefs()
	refs.Repo = ""
	refs.Items = refs.Items[:2] // acme/api#812 left out: one #812
	want := refs.Items[0].Reference
	want.InThread = true
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("#812", refs))).Then(invokedWith(want))

	// Two references with that number, and no repo to choose by: say which.
	both := threadRefs()
	both.Repo = ""
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("#812", both))).ThenError("invalid_argument")
	// None: name the repository.
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("#9", both))).ThenError("invalid_argument")
	// Outside a thread there is nothing to choose from.
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("#812", ThreadReferences{}))).ThenError("invalid_argument")
}

func TestATypedReferenceOutsideTheThreadIsTakenAsTypedWithStateUnknown(t *testing.T) {
	want := Reference{Kind: "either", Repo: "acme/web-app", Number: 9, URL: "https://github.com/acme/web-app/issues/9", Label: "acme/web-app#9", State: "unknown"}
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("acme/web-app#9", threadRefs()))).Then(invokedWith(want))
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("#9", threadRefs()))).Then(invokedWith(want)) // the thread's repo
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("acme/web-app#9", ThreadReferences{}))).Then(invokedWith(want))
	url := Reference{Kind: "pull_request", Repo: "acme/web-app", Number: 9, URL: "https://github.com/acme/web-app/pull/9", Label: "acme/web-app#9", State: "unknown"}
	kerneltest.Given(t, state{}, none).When(run(&review, reviewRun("https://github.com/acme/web-app/pull/9", ThreadReferences{}))).Then(invokedWith(url))
}

func TestAReferenceOfAKindTheArgumentDoesntTakeIsRefusedOnItsField(t *testing.T) {
	for _, typed := range []string{"acme/web-app#77", "#77", "ENG-1234"} {
		_, err := Invoke(&review, reviewRun(typed, threadRefs()))
		var ke *kernel.Error
		if !errors.As(err, &ke) || ke.Code != "invalid_argument" || len(ke.Fields) != 1 || ke.Fields[0].Field != "/args/pr" ||
			!strings.Contains(ke.Fields[0].Detail, "is an issue, and this argument takes a pull request") {
			t.Errorf("%s: %v", typed, err)
		}
	}
	// A Linear issue the thread doesn't reference has no state to read and no link: refused.
	issues := review
	issues.Args = []Arg{{ID: "pr", Title: "Issue", Type: "reference", Required: true}}
	kerneltest.Given(t, state{}, none).When(run(&issues, reviewRun("ENG-9", threadRefs()))).ThenError("invalid_argument")
	want := threadRefs().Items[3].Reference
	want.InThread = true
	kerneltest.Given(t, state{}, none).When(run(&issues, reviewRun("eng-1234", threadRefs()))).Then(invokedWith(want))
}

func TestAnOptionalReferenceLeftOutResolvesNothing(t *testing.T) {
	opt := review
	opt.Args = []Arg{{ID: "pr", Title: "Pull request", Type: "reference"}}
	r := reviewRun("", threadRefs())
	r.Args = nil
	kerneltest.Given(t, state{}, none).When(run(&opt, r)).Then(CommandInvoked{
		InvocationID: "cmi_1", UserID: "usr_anna", ExtensionID: "hub", CommandID: "review", Kind: "prompt", Effects: "read",
		AgentID: "agt_anna", InvokerID: "usr_anna", ThreadID: "msg_1", Args: map[string]string{},
	})
}
