package domain

import (
	"errors"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel/kerneltest"
)

const sha = "5d41402abc4b2a76b9719d911017c5925d41402abc4b2a76b9719d911017c592"

func applyArtifact(a Artifact, ev kernel.Event) Artifact {
	switch ev := ev.(type) {
	case ArtifactPosted:
		a = Artifact{Exists: true, ID: ev.ArtifactID, ThreadID: ev.ThreadID, AuthorID: "agt_anna", SHA256: ev.SHA256}
	case ArtifactWithdrawn:
		a.Withdrawn = true
	}
	return a
}

var post = Post{ID: "art_b", ThreadID: "msg_t", Kind: KindDesign, Name: "B · Compact", Rationale: "Denser rows.", Size: 2048, SHA256: sha}

var posted = ArtifactPosted{
	ArtifactID: "art_b", Kind: "design", ThreadID: "msg_t", Name: "B · Compact", Rationale: "Denser rows.",
	MediaType: "text/html", Size: 2048, SHA256: sha,
}

func decide(p Post, u Usage, sup Predecessor) func(Artifact) ([]kernel.Event, error) {
	return func(Artifact) ([]kernel.Event, error) { return Decide(p, u, sup) }
}

func TestPostingKeepsAnArtifactWithItsMetadataOnly(t *testing.T) {
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(post, Usage{}, Predecessor{})).Then(posted)
}

func TestANewVersionSupersedesAnArtifactOfTheSameKindInTheSameThread(t *testing.T) {
	next := post
	next.Supersedes = "art_a"
	want := posted
	want.Supersedes = "art_a"
	ok := Predecessor{Exists: true, Kind: "design", ThreadID: "msg_t"}
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(next, Usage{}, ok)).Then(want)
	for name, sup := range map[string]struct {
		p    Predecessor
		code string
	}{
		"unknown":      {Predecessor{}, "invalid_supersedes"},
		"other thread": {Predecessor{Exists: true, Kind: "design", ThreadID: "msg_other"}, "invalid_supersedes"},
		"other kind":   {Predecessor{Exists: true, Kind: "diff", ThreadID: "msg_t"}, "invalid_supersedes"},
		"withdrawn":    {Predecessor{Exists: true, Kind: "design", ThreadID: "msg_t", Withdrawn: true}, "supersedes_withdrawn"},
	} {
		t.Run(name, func(t *testing.T) {
			kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(next, Usage{}, sup.p)).ThenError(sup.code)
		})
	}
}

func TestAThreadKeepsAtMost200ArtifactsAnd50MiB(t *testing.T) {
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(post, Usage{Count: MaxPerThread - 1}, Predecessor{})).Then(posted)
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(post, Usage{Count: MaxPerThread}, Predecessor{})).ThenError("artifact_thread_full")
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(post, Usage{LiveBytes: MaxThreadBytes - post.Size}, Predecessor{})).Then(posted)
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(post, Usage{LiveBytes: MaxThreadBytes - post.Size + 1}, Predecessor{})).ThenError("artifact_thread_full")
}

func TestUnknownKindsAreRefused(t *testing.T) {
	p := post
	p.Kind = "chart"
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(p, Usage{}, Predecessor{})).ThenError("invalid_artifact")
	if _, _, err := CheckRequest("chart", "x", ""); err == nil {
		t.Fatal("kind chart is not in the catalog")
	}
}

func TestADiffIsKeptAsAnArtifactOfKindDiff(t *testing.T) {
	p := post
	p.Kind, p.Size = KindDiff, 4096
	want := posted
	want.Kind, want.MediaType, want.Size = "diff", "application/vnd.ai-hub.diff+json", 4096
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(p, Usage{}, Predecessor{})).Then(want)
	if _, _, err := CheckRequest("diff", "Retry with capped backoff", ""); err != nil {
		t.Fatal(err)
	}
	// A diff versions a diff, never a design.
	next := p
	next.Supersedes = "art_a"
	kerneltest.Given(t, Artifact{}, applyArtifact).When(decide(next, Usage{}, Predecessor{Exists: true, Kind: "design", ThreadID: "msg_t"})).ThenError("invalid_supersedes")
}

func TestCheckRequestCleansAndLimitsTheNameAndTheRationale(t *testing.T) {
	name, rationale, err := CheckRequest("design", "  B · Compact \n", "   ")
	if err != nil || name != "B · Compact" || rationale != "" {
		t.Fatalf("got %q, %q, %v", name, rationale, err)
	}
	if _, r, err := CheckRequest("design", "x", " Denser rows. "); err != nil || r != "Denser rows." {
		t.Fatalf("rationale: %q, %v", r, err)
	}
	for name, tc := range map[string]struct{ name, rationale string }{
		"empty name":        {"  ", ""},
		"name too long":     {strings.Repeat("n", MaxNameRunes+1), ""},
		"two lines":         {"a\nb", ""},
		"escape in name":    {"a\x1b[31m", ""},
		"bidi in name":      {"user\u202e admin", ""},
		"rationale long":    {"x", strings.Repeat("r", MaxRationaleRunes+1)},
		"rationale 2 lines": {"x", "one\ntwo"},
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := CheckRequest("design", tc.name, tc.rationale); err == nil {
				t.Fatal("want an error")
			}
		})
	}
	// Counted in characters, not bytes.
	if _, _, err := CheckRequest("design", strings.Repeat("é", MaxNameRunes), ""); err != nil {
		t.Fatalf("80 characters are fine: %v", err)
	}
}

func TestCheckContent(t *testing.T) {
	for name, tc := range map[string]struct {
		content, code string
	}{
		"fine":      {"<p>hi</p>", ""},
		"at limit":  {strings.Repeat("a", MaxDesignBytes), ""},
		"empty":     {"", "invalid_artifact"},
		"too large": {strings.Repeat("a", MaxDesignBytes+1), "artifact_too_large"},
		"NUL":       {"a\x00b", "invalid_artifact"},
		"not UTF-8": {"a\xffb", "invalid_artifact"},
	} {
		t.Run(name, func(t *testing.T) {
			err := CheckContent("design", tc.content)
			var ke *kernel.Error
			switch {
			case tc.code == "" && err != nil:
				t.Fatal(err)
			case tc.code != "" && (!asError(err, &ke) || ke.Code != tc.code || ke.Hint == ""):
				t.Fatalf("want %s with a hint, got %v", tc.code, err)
			}
		})
	}
}

func TestADiffTooLargeForItsKindIsRefusedWithItsOwnCode(t *testing.T) {
	err := CheckContent("diff", strings.Repeat("a", MaxDiffBytes+1))
	var ke *kernel.Error
	if !asError(err, &ke) || ke.Code != "diff_too_large" || ke.Hint == "" || !strings.Contains(ke.Hint, "--exclude") {
		t.Fatalf("want diff_too_large with a hint naming --exclude, got %v", err)
	}
	if err := CheckContent("diff", strings.Repeat("a", MaxDiffBytes)); err != nil {
		t.Fatalf("2 MiB is fine: %v", err)
	}
	if err := CheckContent("design", strings.Repeat("a", MaxDiffBytes)); !asError(err, &ke) || ke.Code != "artifact_too_large" {
		t.Fatalf("a design keeps its own limit and code, got %v", err)
	}
}

func asError(err error, target **kernel.Error) bool { return errors.As(err, target) }

func withdraw(allowed bool) func(Artifact) ([]kernel.Event, error) {
	return func(a Artifact) ([]kernel.Event, error) { return Withdraw(a, allowed) }
}

func TestWithdrawing(t *testing.T) {
	withdrawn := ArtifactWithdrawn{ArtifactID: "art_b", ThreadID: "msg_t", SHA256: sha}
	kerneltest.Given(t, Artifact{}, applyArtifact, posted).When(withdraw(true)).Then(withdrawn)
	kerneltest.Given(t, Artifact{}, applyArtifact, posted, withdrawn).When(withdraw(true)).ThenNothing()
	kerneltest.Given(t, Artifact{}, applyArtifact, posted).When(withdraw(false)).ThenError("not_artifact_author")
	kerneltest.Given(t, Artifact{}, applyArtifact).When(withdraw(true)).ThenError("artifact_not_found")
}

func TestWhoMayWithdraw(t *testing.T) {
	unit := []string{"usr_anna", "agt_anna"}
	for name, tc := range map[string]struct {
		actor string
		admin bool
		want  bool
	}{
		"the author's agent":       {"agt_anna", false, true},
		"the agent's owner":        {"usr_anna", false, true},
		"an admin":                 {"usr_carol", true, true},
		"someone else":             {"usr_bob", false, false},
		"someone else's agent":     {"agt_bob", false, false},
		"an empty actor, no admin": {"", false, false},
	} {
		if got := CanWithdraw(tc.actor, unit, tc.admin); got != tc.want {
			t.Errorf("%s: %v, want %v", name, got, tc.want)
		}
	}
}
