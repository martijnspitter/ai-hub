package cards

import (
	"strings"
	"testing"
)

const diffOK = `{"artifact_id":"art_01jd7k6n9fexbr5q2w8y3zt4hc","title":"Retry with capped backoff","source":{"kind":"worktree","repo":"acme/web-app"},` +
	`"base":{"ref":"main","sha":"4e1c9d2"},"head":{"ref":"agent/export-retry","dirty":true},` +
	`"stats":{"files":6,"additions":458,"deletions":401,"collapsed":3},` +
	`"files":[{"path":"src/jobs/export-job.ts","status":"M","additions":3,"deletions":1},{"path":"src/jobs/retry.ts","status":"A","additions":3,"deletions":0},` +
	`{"path":"pnpm-lock.yaml","status":"M","additions":412,"deletions":388,"collapsed":"lock"}]}`

func TestDiffCardIsValidAndHasATextVersion(t *testing.T) {
	got, err := Validate([]Card{card("diff", diffOK)})
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Key() != DiffKey || HubOnly(DiffKey) {
		t.Fatalf("diff@1 is a card clients send: %+v", got)
	}
	want := `Diff: Retry with capped backoff (art_01jd7k6n9fexbr5q2w8y3zt4hc)
  worktree acme/web-app: main@4e1c9d2 .. agent/export-retry (uncommitted changes)
  6 files, +458 -401, 3 collapsed
  M src/jobs/export-job.ts +3 -1
  A src/jobs/retry.ts +3 -0
  M pnpm-lock.yaml +412 -388 (collapsed: lock)
  … and 3 more files`
	if text := Text(got[0]); text != want {
		t.Fatalf("text version:\n%s\nwant:\n%s", text, want)
	}
}

func TestDiffTextForAPullRequestWithNoTitleAndOneFile(t *testing.T) {
	data := `{"artifact_id":"art_1","source":{"kind":"pr","repo":"acme/web-app","pr":42},"base":{"ref":"main","sha":"4e1c9d2"},` +
		`"head":{"ref":"feature/x","sha":"9ab12cd"},"stats":{"files":1,"additions":1,"deletions":0,"collapsed":0},` +
		`"files":[{"path":"a.go","status":"R","additions":1,"deletions":0}]}`
	got, err := Validate([]Card{card("diff", data)})
	if err != nil {
		t.Fatal(err)
	}
	want := "Diff (art_1)\n  pr acme/web-app#42: main@4e1c9d2 .. feature/x@9ab12cd\n  1 file, +1 -0\n  R a.go +1 -0"
	if text := Text(got[0]); text != want {
		t.Fatalf("text version:\n%s\nwant:\n%s", text, want)
	}
}

func TestInvalidDiffCardsNameTheField(t *testing.T) {
	file := `{"path":"a.go","status":"M","additions":1,"deletions":0}`
	with := func(field, value string) string { // the OK card with one top-level member replaced
		return strings.Replace(diffOK, field, value, 1)
	}
	upToFiles, _, _ := strings.Cut(diffOK, `"files":[`)
	twentyOne := strings.TrimSuffix(strings.Repeat(file+",", 21), ",")
	for name, tc := range map[string]struct{ data, field, code string }{
		"no artifact":    {`{"source":{"kind":"pr","pr":1},"base":{},"head":{},"stats":{"files":0,"additions":0,"deletions":0,"collapsed":0},"files":[` + file + `]}`, "/cards/0/data/artifact_id", "required"},
		"not an art id":  {with(`"art_01jd7k6n9fexbr5q2w8y3zt4hc"`, `"msg_1"`), "/cards/0/data/artifact_id", "invalid_id"},
		"unknown kind":   {with(`"worktree"`, `"patch"`), "/cards/0/data/source/kind", "invalid_value"},
		"pr zero":        {with(`"repo":"acme/web-app"}`, `"pr":0}`), "/cards/0/data/source/pr", "too_small"},
		"long sha":       {with(`"4e1c9d2"`, `"4e1c9d2a7b0f3c58"`), "/cards/0/data/base/sha", "too_long"},
		"not hex":        {with(`"4e1c9d2"`, `"4E1C9D2Z"`), "/cards/0/data/base/sha", "invalid_sha"},
		"dirty a string": {with(`"dirty":true`, `"dirty":"yes"`), "/cards/0/data/head/dirty", "wrong_type"},
		"negative count": {with(`"additions":458`, `"additions":-1`), "/cards/0/data/stats/additions", "too_small"},
		"no files":       {upToFiles + `"files":[]}`, "/cards/0/data/files", "too_few"},
		"21 files":       {upToFiles + `"files":[` + twentyOne + `]}`, "/cards/0/data/files", "too_many"},
		"bad status":     {with(`"status":"A"`, `"status":"added"`), "/cards/0/data/files/1/status", "invalid_value"},
		"bad reason":     {with(`"collapsed":"lock"`, `"collapsed":"huge"`), "/cards/0/data/files/2/collapsed", "invalid_value"},
		"escape in path": {with(`"src/jobs/retry.ts"`, `"a\u001b[31m"`), "/cards/0/data/files/1/path", "control_character"},
		"hunks in card":  {with(`"pnpm-lock.yaml"`, `"pnpm-lock.yaml","hunks":[]`), "/cards/0/data/files/2/hunks", "unknown_field"},
		"unknown field":  {with(`"title"`, `"subtitle"`), "/cards/0/data/subtitle", "unknown_field"},
	} {
		t.Run(name, func(t *testing.T) {
			f := fieldError(t, card("diff", tc.data))
			if f.Field != tc.field || f.Code != tc.code {
				t.Fatalf("want %s at %s, got %+v", tc.code, tc.field, f)
			}
		})
	}
}

func TestADiffCardIsAtMost8KB(t *testing.T) {
	path := strings.Repeat("p", diffMaxPath)
	var files []string
	for range diffMaxFiles {
		files = append(files, `{"path":"`+path+`","status":"M","additions":1,"deletions":1,"collapsed":"generated"}`)
	}
	long := strings.Repeat("x", diffMaxName)
	data := `{"artifact_id":"art_1","title":"` + long + `","source":{"kind":"worktree","repo":"` + long + `"},"base":{"ref":"` + long + `"},"head":{"ref":"` + long + `","dirty":true},"stats":{"files":20,"additions":20,"deletions":20,"collapsed":20},"files":[` + strings.Join(files, ",") + `]}`
	if f := fieldError(t, card("diff", data)); f.Code != "too_long" {
		t.Fatalf("want too_long, got %+v", f)
	}
	if MaxBytes(DiffKey) != 8*1024 {
		t.Fatalf("diff@1 holds at most 8 KB, got %d", MaxBytes(DiffKey))
	}
}
