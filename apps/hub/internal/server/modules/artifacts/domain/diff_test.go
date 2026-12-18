package domain

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/kernel"
)

const fakeSecret = "AKIA-FAKE-VALUE-0000" // the scanner below "finds" it; no real rule is involved, so the domain stays pure

// fakeScan finds fakeSecret on a line, like a rule of the secret guard: the rule, where, never the value.
func fakeScan(text string) []SecretFinding {
	var out []SecretFinding
	for i, line := range strings.Split(text, "\n") {
		if col := strings.Index(line, fakeSecret); col >= 0 {
			out = append(out, SecretFinding{Rule: "fake_key", Description: "a fake key", Line: i + 1, Column: col + 1})
		}
	}
	return out
}

func ptr(n int) *int { return &n }

// validDiff is a diff that passes: a modified file with one hunk, an added one, a rename, and a collapsed lock file.
func validDiff() DiffContent {
	return DiffContent{
		Version: 1, Title: "Retry with capped backoff",
		Source: DiffSource{Kind: "worktree", Repo: "acme/web-app", Worktree: "agent/export-retry"},
		Base:   DiffRevision{Ref: "main", SHA: "4e1c9d2a7b0f3c58e6d19a24b7f0c3e85d2a1b69"},
		Head:   DiffRevision{Ref: "agent/export-retry", Dirty: true},
		Stats:  DiffStats{Files: 4, Additions: 415, Deletions: 389, Collapsed: 1},
		Files: []DiffFile{
			{Path: "src/jobs/export-job.ts", Status: "M", Additions: 1, Deletions: 1, Hunks: []DiffHunk{{
				OldStart: 14, OldLines: 3, NewStart: 14, NewLines: 3, Header: "export async function runExport(job: ExportJob)",
				Lines: []DiffLine{
					{T: " ", O: ptr(14), N: ptr(14), S: "import { storage } from '../storage';"},
					{T: "-", O: ptr(15), S: "const a = 1 < 2 && b > 3;"},
					{T: "+", N: ptr(15), S: "const a = 1 < 2 && b > 4;"},
					{T: " ", O: ptr(16), N: ptr(16), S: ""},
				},
			}}},
			{Path: "src/jobs/retry.ts", Status: "A", Additions: 2, Deletions: 0, Hunks: []DiffHunk{{
				OldStart: 0, OldLines: 0, NewStart: 1, NewLines: 2,
				Lines: []DiffLine{{T: "+", N: ptr(1), S: "export const attempts = 3;"}, {T: "+", N: ptr(2), S: "export const delay = 200;"}},
			}}},
			{Path: "src/jobs/export.test.ts", OldPath: "src/jobs/export-job.test.ts", Status: "R", Hunks: []DiffHunk{}},
			{Path: "pnpm-lock.yaml", Status: "M", Additions: 412, Deletions: 388, Collapsed: &DiffCollapsed{Reason: "lock", Lines: 800}, Hunks: []DiffHunk{}},
		},
	}
}

// diffJSON is the document a client would send for d.
func diffJSON(t *testing.T, d DiffContent) string {
	t.Helper()
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func refusal(t *testing.T, err error, code string) *kernel.Error {
	t.Helper()
	var ke *kernel.Error
	if !asError(err, &ke) || ke.Code != code || ke.Hint == "" {
		t.Fatalf("want %s with a hint, got %v", code, err)
	}
	return ke
}

func TestAValidDiffIsStoredCompactWithOnlyWhatItKnows(t *testing.T) {
	d := validDiff()
	pretty, _ := json.MarshalIndent(d, "", "  ")
	stored, err := CheckDiff(string(pretty), fakeScan)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ContainsAny(string(stored), "\n") || strings.Contains(string(stored), `": `) {
		t.Fatalf("not compact: %s", stored)
	}
	if !strings.Contains(string(stored), `"s":"const a = 1 < 2 && b > 4;"`) {
		t.Fatalf("code is stored as written, without HTML escapes: %s", stored)
	}
	var back DiffContent
	if err := json.Unmarshal(stored, &back); err != nil || !reflect.DeepEqual(back, d) {
		t.Fatalf("stored content differs from what was sent: %v\n%+v\n%+v", err, back, d)
	}
	// Posting what was stored again gives the same bytes: the stored form is canonical.
	again, err := CheckDiff(string(stored), fakeScan)
	if err != nil || string(again) != string(stored) {
		t.Fatalf("not canonical: %v\n%s\n%s", err, stored, again)
	}
	// A file with no hunks, sent as null or left out, is stored with an empty list: clients always find the key.
	if !strings.Contains(string(stored), `"hunks":[]`) {
		t.Fatalf("a rename has hunks: [] in the stored form: %s", stored)
	}
}

func TestADiffThatIsNotTheSchemaIsRefusedWithTheField(t *testing.T) {
	ok := diffJSON(t, validDiff())
	for name, tc := range map[string]struct{ content, field, code string }{
		"not JSON":              {`{"version":1,`, "/", "invalid_json"},
		"two documents":         {ok + ` {}`, "/", "invalid_json"},
		"unknown field":         {strings.Replace(ok, `"version":1`, `"version":1,"id":"dif_1"`, 1), "/", "unknown_field"},
		"unknown nested":        {strings.Replace(ok, `"status":"R"`, `"status":"R","binary":false`, 1), "/", "unknown_field"},
		"a number as str":       {strings.Replace(ok, `"additions":412`, `"additions":"412"`, 1), "/files/3/additions", "wrong_type"},
		"a fraction":            {strings.Replace(ok, `"additions":412`, `"additions":4.5`, 1), "/files/3/additions", "wrong_type"},
		"a string as an object": {`{"version":1,"base":"main"}`, "/base", "wrong_type"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := CheckDiff(tc.content, fakeScan)
			ke := refusal(t, err, "invalid_diff")
			if len(ke.Fields) == 0 || ke.Fields[0].Code != tc.code || ke.Fields[0].Field != tc.field {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, ke.Fields)
			}
		})
	}
}

func TestADiffThatDoesNotAddUpIsRefusedWithTheField(t *testing.T) {
	line := func(d *DiffContent) *DiffLine { return &d.Files[0].Hunks[0].Lines[1] }
	for name, tc := range map[string]struct {
		mutate      func(d *DiffContent)
		field, code string
	}{
		"version 2":                  {func(d *DiffContent) { d.Version = 2 }, "/version", "invalid_version"},
		"no version":                 {func(d *DiffContent) { d.Version = 0 }, "/version", "invalid_version"},
		"title with a newline":       {func(d *DiffContent) { d.Title = "a\nb" }, "/title", "control_character"},
		"title with a bidi override": {func(d *DiffContent) { d.Title = "user\u202e admin" }, "/title", "control_character"},
		"title too long":             {func(d *DiffContent) { d.Title = strings.Repeat("t", 201) }, "/title", "too_long"},
		"unknown source":             {func(d *DiffContent) { d.Source.Kind = "patch" }, "/source/kind", "invalid_value"},
		"pr without a number":        {func(d *DiffContent) { d.Source.Kind = "pr" }, "/source/pr", "required"},
		"a number without a pr":      {func(d *DiffContent) { d.Source.PR = 7 }, "/source/pr", "unexpected"},
		"base without a commit":      {func(d *DiffContent) { d.Base.SHA = "" }, "/base/sha", "required"},
		"a dirty base":               {func(d *DiffContent) { d.Base.Dirty = true }, "/base/dirty", "unexpected"},
		"a dirty head with a commit": {func(d *DiffContent) { d.Head.SHA = "4e1c9d2" }, "/head/sha", "unexpected"},
		"a clean head, no commit":    {func(d *DiffContent) { d.Head.Dirty = false }, "/head/sha", "required"},
		"a sha in capitals":          {func(d *DiffContent) { d.Base.SHA = "4E1C9D2" }, "/base/sha", "invalid_sha"},
		"a short sha":                {func(d *DiffContent) { d.Base.SHA = "4e1c9d" }, "/base/sha", "invalid_sha"},
		"context lines 11":           {func(d *DiffContent) { d.ContextLines = ptr(11) }, "/context_lines", "out_of_range"},
		"no files":                   {func(d *DiffContent) { d.Files, d.Stats = nil, DiffStats{} }, "/files", "too_few"},
		"files stat":                 {func(d *DiffContent) { d.Stats.Files = 5 }, "/stats/files", "stats_mismatch"},
		"additions stat":             {func(d *DiffContent) { d.Stats.Additions = 1 }, "/stats/additions", "stats_mismatch"},
		"deletions stat":             {func(d *DiffContent) { d.Stats.Deletions = 0 }, "/stats/deletions", "stats_mismatch"},
		"collapsed stat":             {func(d *DiffContent) { d.Stats.Collapsed = 0 }, "/stats/collapsed", "stats_mismatch"},
		"a path twice":               {func(d *DiffContent) { d.Files[1].Path = d.Files[0].Path }, "/files/1/path", "duplicate"},
		"an empty path":              {func(d *DiffContent) { d.Files[0].Path = "" }, "/files/0/path", "too_short"},
		"a path with an escape":      {func(d *DiffContent) { d.Files[0].Path = "a\x1b[31m.ts" }, "/files/0/path", "control_character"},
		"unknown status":             {func(d *DiffContent) { d.Files[0].Status = "X" }, "/files/0/status", "invalid_value"},
		"a rename without old_path":  {func(d *DiffContent) { d.Files[2].OldPath = "" }, "/files/2/old_path", "required"},
		"old_path on a change":       {func(d *DiffContent) { d.Files[0].OldPath = "x.ts" }, "/files/0/old_path", "unexpected"},
		"an added file with removed": {func(d *DiffContent) { d.Files[1].Deletions = 1 }, "/files/1", "status_mismatch"},
		"file additions don't match": {func(d *DiffContent) { d.Files[0].Additions, d.Stats.Additions = 2, 416 }, "/files/0", "counts_mismatch"},
		"collapsed reason":           {func(d *DiffContent) { d.Files[3].Collapsed.Reason = "huge" }, "/files/3/collapsed/reason", "invalid_value"},
		"collapsed with hunks":       {func(d *DiffContent) { d.Files[3].Hunks = d.Files[1].Hunks }, "/files/3/hunks", "unexpected"},
		"a hunk with no rows":        {func(d *DiffContent) { d.Files[0].Hunks[0].Lines = nil }, "/files/0/hunks/0/lines", "too_few"},
		"hunk old count":             {func(d *DiffContent) { d.Files[0].Hunks[0].OldLines = 4 }, "/files/0/hunks/0", "counts_mismatch"},
		"hunk new count":             {func(d *DiffContent) { d.Files[0].Hunks[0].NewLines = 2 }, "/files/0/hunks/0", "counts_mismatch"},
		"unknown row type":           {func(d *DiffContent) { line(d).T = "~" }, "/files/0/hunks/0/lines/1/t", "invalid_value"},
		"a row with a newline":       {func(d *DiffContent) { line(d).S = "a\nb" }, "/files/0/hunks/0/lines/1/s", "invalid_text"},
		"a row with a NUL":           {func(d *DiffContent) { line(d).S = "a\x00b" }, "/files/0/hunks/0/lines/1/s", "invalid_text"},
		"a removed row with n":       {func(d *DiffContent) { line(d).N = ptr(15) }, "/files/0/hunks/0/lines/1/n", "unexpected"},
		"a removed row without o":    {func(d *DiffContent) { line(d).O = nil }, "/files/0/hunks/0/lines/1/o", "required"},
		"an old line out of order":   {func(d *DiffContent) { line(d).O = ptr(20) }, "/files/0/hunks/0/lines/1/o", "line_mismatch"},
		"a new line out of order":    {func(d *DiffContent) { d.Files[0].Hunks[0].Lines[2].N = ptr(99) }, "/files/0/hunks/0/lines/2/n", "line_mismatch"},
		"a hunk header, 2 lines":     {func(d *DiffContent) { d.Files[0].Hunks[0].Header = "a\nb" }, "/files/0/hunks/0/header", "control_character"},
	} {
		t.Run(name, func(t *testing.T) {
			d := validDiff()
			tc.mutate(&d)
			_, err := CheckDiff(diffJSON(t, d), fakeScan)
			ke := refusal(t, err, "invalid_diff")
			if ke.Fields[0].Code != tc.code || ke.Fields[0].Field != tc.field {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, ke.Fields)
			}
		})
	}
}

func TestAHunkHeaderMayHoldATab(t *testing.T) {
	d := validDiff()
	d.Files[0].Hunks[0].Header = "func\trun()"
	if _, err := CheckDiff(diffJSON(t, d), fakeScan); err != nil {
		t.Fatalf("git prints tabs in hunk headers: %v", err)
	}
}

func TestAHunkWithNoContextKeepsTheStartGitPrints(t *testing.T) {
	d := validDiff()
	// `git diff -U0` of one added row after line 14: old side has no rows and starts at 14, the new side at 15.
	d.Files[1] = DiffFile{Path: "src/jobs/retry.ts", Status: "M", Additions: 1, Hunks: []DiffHunk{{
		OldStart: 14, OldLines: 0, NewStart: 15, NewLines: 1, Lines: []DiffLine{{T: "+", N: ptr(15), S: "x"}},
	}}}
	d.Stats.Additions = 414
	if _, err := CheckDiff(diffJSON(t, d), fakeScan); err != nil {
		t.Fatal(err)
	}
}

func TestADiffOverALimitIsRefusedAndNothingIsTruncated(t *testing.T) {
	rows := func(n int) []DiffLine {
		out := make([]DiffLine, n)
		for i := range out {
			out[i] = DiffLine{T: "+", N: ptr(i + 1), S: "x"}
		}
		return out
	}
	bigFile := func(n int, collapsed *DiffCollapsed) DiffFile {
		f := DiffFile{Path: "src/big.ts", Status: "A", Additions: n, Collapsed: collapsed}
		if collapsed == nil {
			f.Hunks = []DiffHunk{{NewStart: 1, NewLines: n, Lines: rows(n)}}
		}
		return f
	}
	one := func(f DiffFile) DiffContent {
		d := validDiff()
		d.Files = []DiffFile{f}
		d.Stats = DiffStats{Files: 1, Additions: f.Additions}
		if f.Collapsed != nil {
			d.Stats.Collapsed = 1
		}
		return d
	}
	t.Run("2,000 rows in a file are fine", func(t *testing.T) {
		if _, err := CheckDiff(diffJSON(t, one(bigFile(MaxDiffFileRows, nil))), fakeScan); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("2,001 rows are not", func(t *testing.T) {
		_, err := CheckDiff(diffJSON(t, one(bigFile(MaxDiffFileRows+1, nil))), fakeScan)
		ke := refusal(t, err, "diff_too_large")
		if !strings.Contains(ke.Message, "src/big.ts") || !strings.Contains(ke.Message, "2001 rows") || !strings.Contains(ke.Hint, "--exclude") {
			t.Fatalf("the message names the file and its rows, the hint what to do: %q / %q", ke.Message, ke.Hint)
		}
	})
	t.Run("a collapsed file may be as large as it was", func(t *testing.T) {
		d := one(bigFile(MaxDiffFileRows*5, &DiffCollapsed{Reason: "large", Lines: MaxDiffFileRows * 5}))
		if _, err := CheckDiff(diffJSON(t, d), fakeScan); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("500 files are fine, 501 are not", func(t *testing.T) {
		many := func(n int) DiffContent {
			d := validDiff()
			d.Files = make([]DiffFile, n)
			for i := range d.Files {
				d.Files[i] = DiffFile{Path: fmt.Sprintf("f%d.bin", i), Status: "M", Collapsed: &DiffCollapsed{Reason: "binary"}}
			}
			d.Stats = DiffStats{Files: n, Collapsed: n}
			return d
		}
		if _, err := CheckDiff(diffJSON(t, many(MaxDiffFiles)), fakeScan); err != nil {
			t.Fatal(err)
		}
		_, err := CheckDiff(diffJSON(t, many(MaxDiffFiles+1)), fakeScan)
		_ = refusal(t, err, "diff_too_large")
	})
	t.Run("a line of 2,000 characters is fine, 2,001 are not", func(t *testing.T) {
		d := validDiff()
		d.Files[1].Hunks[0].Lines[0].S = strings.Repeat("é", MaxDiffLineChars) // characters, not bytes
		if _, err := CheckDiff(diffJSON(t, d), fakeScan); err != nil {
			t.Fatal(err)
		}
		d.Files[1].Hunks[0].Lines[0].S = strings.Repeat("é", MaxDiffLineChars+1)
		_, err := CheckDiff(diffJSON(t, d), fakeScan)
		ke := refusal(t, err, "diff_too_large")
		if strings.Contains(ke.Message, "éé") {
			t.Fatalf("the refusal never echoes the line: %q", ke.Message)
		}
	})
	t.Run("2 MiB", func(t *testing.T) {
		d := validDiff()
		d.Title = ""
		_, err := CheckDiff(diffJSON(t, d)+strings.Repeat(" ", MaxDiffBytes), fakeScan)
		_ = refusal(t, err, "diff_too_large")
	})
}

func TestTheSecretGuardReadsEveryLineAndNamesTheFileAndTheLineButNeverTheValue(t *testing.T) {
	at := func(f func(d *DiffContent)) DiffContent { d := validDiff(); f(&d); return d }
	for name, tc := range map[string]struct {
		d       DiffContent
		field   string // the first field the refusal names
		detail  string // what its detail says (where), besides the rule
		message string
	}{
		"an added row": {
			at(func(d *DiffContent) { d.Files[0].Hunks[0].Lines[2].S = "const k = '" + fakeSecret + "';" }),
			"/files/0/hunks/0/lines/2/s", "src/jobs/export-job.ts, line 15 (new side), column 12", "src/jobs/export-job.ts, line 15 (new side)",
		},
		"a removed row": {
			at(func(d *DiffContent) { d.Files[0].Hunks[0].Lines[1].S = fakeSecret }),
			"/files/0/hunks/0/lines/1/s", "src/jobs/export-job.ts, line 15 (old side), column 1", "src/jobs/export-job.ts, line 15 (old side)",
		},
		"a context row": {
			at(func(d *DiffContent) { d.Files[0].Hunks[0].Lines[0].S = "x " + fakeSecret }),
			"/files/0/hunks/0/lines/0/s", "src/jobs/export-job.ts, line 14 (new side), column 3", "src/jobs/export-job.ts, line 14 (new side)",
		},
		"a row of another file": {
			at(func(d *DiffContent) { d.Files[1].Hunks[0].Lines[1].S = fakeSecret }),
			"/files/1/hunks/0/lines/1/s", "src/jobs/retry.ts, line 2 (new side), column 1", "src/jobs/retry.ts, line 2 (new side)",
		},
		"a path":      {at(func(d *DiffContent) { d.Files[0].Path = "keys/" + fakeSecret + ".pem" }), "/files/0/path", "looks like a fake key", "/files/0/path"},
		"an old_path": {at(func(d *DiffContent) { d.Files[2].OldPath = fakeSecret }), "/files/2/old_path", "looks like a fake key", "/files/2/old_path"},
		"the title":   {at(func(d *DiffContent) { d.Title = fakeSecret }), "/title", "looks like a fake key", "/title"},
		"a ref":       {at(func(d *DiffContent) { d.Head.Ref = fakeSecret }), "/head/ref", "looks like a fake key", "/head/ref"},
		"the repo":    {at(func(d *DiffContent) { d.Source.Repo = fakeSecret }), "/source/repo", "looks like a fake key", "/source/repo"},
		"a header":    {at(func(d *DiffContent) { d.Files[0].Hunks[0].Header = fakeSecret }), "/files/0/hunks/0/header", "looks like a fake key", "/files/0/hunks/0/header"},
	} {
		t.Run(name, func(t *testing.T) {
			stored, err := CheckDiff(diffJSON(t, tc.d), fakeScan)
			ke := refusal(t, err, "secret_detected")
			if stored != nil {
				t.Fatalf("a refused diff has nothing to store, got %s", stored)
			}
			f := ke.Fields[0]
			if f.Field != tc.field || f.Code != "fake_key" || !strings.Contains(f.Detail, tc.detail) {
				t.Fatalf("want fake_key at %s (%s), got %+v", tc.field, tc.detail, f)
			}
			if !strings.Contains(ke.Message, tc.message) || !strings.Contains(ke.Message, "Nothing was saved") {
				t.Fatalf("the message says where: %q", ke.Message)
			}
			// Never the value: not in the message, the hint, any field, or the error as a whole.
			all := ke.Error() + ke.Hint + fmt.Sprint(ke.Fields)
			for _, part := range []string{fakeSecret, "AKIA-FAKE"} {
				if strings.Contains(all, part) {
					t.Fatalf("the refusal echoes the secret: %s", all)
				}
			}
		})
	}
}

func TestTheSecretGuardListsEveryFindingAndAHitInOneFileDoesNotHideAnother(t *testing.T) {
	d := validDiff()
	d.Files[0].Hunks[0].Lines[0].S = fakeSecret
	d.Files[1].Hunks[0].Lines[0].S = fakeSecret
	_, err := CheckDiff(diffJSON(t, d), fakeScan)
	ke := refusal(t, err, "secret_detected")
	if len(ke.Fields) != 2 || ke.Fields[0].Field == ke.Fields[1].Field {
		t.Fatalf("want both findings, got %+v", ke.Fields)
	}
}

func TestACollapsedFilesRowsAreNotInTheDiffSoTheyAreNotRead(t *testing.T) {
	// An excluded file's content never leaves the author's machine: a diff can name it and carry only its counts.
	d := validDiff()
	d.Files[3] = DiffFile{Path: ".env.fixture", Status: "M", Additions: 3, Deletions: 1, Collapsed: &DiffCollapsed{Reason: "excluded"}}
	d.Stats.Additions, d.Stats.Deletions = 6, 2
	if _, err := CheckDiff(diffJSON(t, d), fakeScan); err != nil {
		t.Fatal(err)
	}
}

func TestADiffRefusalNeverEchoesAnUnknownFieldThatLooksLikeASecret(t *testing.T) {
	ok := diffJSON(t, validDiff())
	_, err := CheckDiff(strings.Replace(ok, `"version":1`, `"version":1,"`+fakeSecret+`":1`, 1), fakeScan)
	ke := refusal(t, err, "invalid_diff")
	if strings.Contains(ke.Error()+fmt.Sprint(ke.Fields), "AKIA-FAKE") {
		t.Fatalf("echoed: %v %v", ke, ke.Fields)
	}
}
