package cards

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
)

// DiffV1 is the data of a diff@1 card (schema DiffCardV1, ADR-0036): the summary of a diff, an artifact of kind `diff` that a
// person opens beside the thread. The card names the artifact and carries counts and the first files; it never holds a hunk.
type DiffV1 struct {
	ArtifactID string         `json:"artifact_id"`
	Title      string         `json:"title,omitempty"`
	Source     DiffV1Source   `json:"source"`
	Base       DiffV1Revision `json:"base"`
	Head       DiffV1Revision `json:"head"`
	Stats      DiffV1Stats    `json:"stats"`
	Files      []DiffV1File   `json:"files"`
}

// DiffV1Source is where the diff was computed from.
type DiffV1Source struct {
	Kind string `json:"kind"`
	Repo string `json:"repo,omitempty"`
	PR   int    `json:"pr,omitempty"`
}

// DiffV1Revision is a side of the diff, its commit short.
type DiffV1Revision struct {
	Ref   string `json:"ref,omitempty"`
	SHA   string `json:"sha,omitempty"`
	Dirty bool   `json:"dirty,omitempty"`
}

// DiffV1Stats are the totals of the whole diff, not only of the files the card lists.
type DiffV1Stats struct {
	Files     int `json:"files"`
	Additions int `json:"additions"`
	Deletions int `json:"deletions"`
	Collapsed int `json:"collapsed"`
}

// DiffV1File is one of the first files of the diff.
type DiffV1File struct {
	Path      string `json:"path"`
	Status    string `json:"status"`
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	Collapsed string `json:"collapsed,omitempty"`
}

// Limits and enums of diff@1, as in the schema.
const (
	diffMaxFiles    = 20
	diffMaxTitle    = 200
	diffMaxName     = 200 // a repo or a ref
	diffMaxPath     = 300
	diffMaxBytes    = 8 * 1024
	diffMaxCount    = 1 << 31 // a count of files or rows: a whole number that fits any client
	diffArtifactKey = "art_"
)

var (
	diffSourceKinds = []string{"worktree", "commit", "pr", "range", "compare"}
	diffStatuses    = []string{"A", "M", "D", "R"}
	diffCollapsed   = []string{"generated", "lock", "binary", "large", "excluded", "withheld"}
	diffShortSHA    = regexp.MustCompile(`^[0-9a-f]{7,12}$`)
)

// DiffKey is the catalog entry of the diff card.
const DiffKey = "diff@1"

func checkDiffV1(c *checker, data any) {
	obj, ok := c.object(data, []string{"artifact_id", "source", "base", "head", "stats", "files"}, "title")
	if !ok {
		return
	}
	if v, ok := obj["artifact_id"]; ok {
		c.at("artifact_id", func(c *checker) {
			s, ok := c.text(v, 1, designMaxID)
			if ok && (!strings.HasPrefix(s, diffArtifactKey) || len(s) == len(diffArtifactKey)) {
				c.fail("invalid_id", "must be an artifact id (art_…)")
			}
		})
	}
	if v, ok := obj["title"]; ok {
		c.at("title", func(c *checker) { c.text(v, 1, diffMaxTitle) })
	}
	if v, ok := obj["source"]; ok {
		c.at("source", func(c *checker) { checkDiffV1Source(c, v) })
	}
	for _, side := range []string{"base", "head"} {
		if v, ok := obj[side]; ok {
			c.at(side, func(c *checker) { checkDiffV1Revision(c, v) })
		}
	}
	if v, ok := obj["stats"]; ok {
		c.at("stats", func(c *checker) { checkDiffV1Stats(c, v) })
	}
	if v, ok := obj["files"]; ok {
		c.at("files", func(c *checker) {
			list, ok := c.array(v, 1, diffMaxFiles)
			if !ok {
				return
			}
			for i, item := range list {
				c.at(strconv.Itoa(i), func(c *checker) { checkDiffV1File(c, item) })
			}
		})
	}
}

func checkDiffV1Source(c *checker, v any) {
	obj, ok := c.object(v, []string{"kind"}, "repo", "pr")
	if !ok {
		return
	}
	if kind, ok := obj["kind"]; ok {
		c.at("kind", func(c *checker) { c.oneOf(kind, diffSourceKinds) })
	}
	if repo, ok := obj["repo"]; ok {
		c.at("repo", func(c *checker) { c.text(repo, 1, diffMaxName) })
	}
	if pr, ok := obj["pr"]; ok {
		c.at("pr", func(c *checker) { c.integer(pr, 1, diffMaxCount) })
	}
}

func checkDiffV1Revision(c *checker, v any) {
	obj, ok := c.object(v, nil, "ref", "sha", "dirty")
	if !ok {
		return
	}
	if ref, ok := obj["ref"]; ok {
		c.at("ref", func(c *checker) { c.text(ref, 1, diffMaxName) })
	}
	if sha, ok := obj["sha"]; ok {
		c.at("sha", func(c *checker) {
			if s, ok := c.text(sha, 7, 12); ok && !diffShortSHA.MatchString(s) {
				c.fail("invalid_sha", "must be 7 to 12 lowercase hex characters")
			}
		})
	}
	if dirty, ok := obj["dirty"]; ok {
		c.at("dirty", func(c *checker) {
			if _, ok := dirty.(bool); !ok {
				c.fail("wrong_type", "must be true or false")
			}
		})
	}
}

func checkDiffV1Stats(c *checker, v any) {
	obj, ok := c.object(v, []string{"files", "additions", "deletions", "collapsed"})
	if !ok {
		return
	}
	for _, k := range []string{"files", "additions", "deletions", "collapsed"} {
		if n, ok := obj[k]; ok {
			c.at(k, func(c *checker) { c.integer(n, 0, diffMaxCount) })
		}
	}
}

func checkDiffV1File(c *checker, v any) {
	obj, ok := c.object(v, []string{"path", "status", "additions", "deletions"}, "collapsed")
	if !ok {
		return
	}
	if path, ok := obj["path"]; ok {
		c.at("path", func(c *checker) { c.text(path, 1, diffMaxPath) })
	}
	if status, ok := obj["status"]; ok {
		c.at("status", func(c *checker) { c.oneOf(status, diffStatuses) })
	}
	for _, k := range []string{"additions", "deletions"} {
		if n, ok := obj[k]; ok {
			c.at(k, func(c *checker) { c.integer(n, 0, diffMaxCount) })
		}
	}
	if reason, ok := obj["collapsed"]; ok {
		c.at("collapsed", func(c *checker) { c.oneOf(reason, diffCollapsed) })
	}
}

// diffV1Text renders what the card says in a few lines, the counts and the first files, as a terminal or an agent reads it:
//
//	Diff: Retry with capped backoff (art_01jd7k6n9fexbr5q2w8y3zt4hc)
//	  worktree acme/web-app: main@4e1c9d2 .. agent/export-retry (uncommitted changes)
//	  6 files, +458 -401, 3 collapsed
//	  M src/jobs/export-job.ts +3 -1
//	  A src/jobs/retry.ts +3 -0
//	  M pnpm-lock.yaml +412 -388 (collapsed: lock)
//	  … and 3 more files
func diffV1Text(data []byte) (string, error) {
	var d DiffV1
	if err := json.Unmarshal(data, &d); err != nil {
		return "", err
	}
	head := "Diff"
	if d.Title != "" {
		head += ": " + d.Title
	}
	lines := []string{head + " (" + d.ArtifactID + ")"}
	if where := diffWhere(d); where != "" {
		lines = append(lines, "  "+where)
	}
	counts := plural(d.Stats.Files, "file") + ", +" + strconv.Itoa(d.Stats.Additions) + " -" + strconv.Itoa(d.Stats.Deletions)
	if d.Stats.Collapsed > 0 {
		counts += ", " + strconv.Itoa(d.Stats.Collapsed) + " collapsed"
	}
	lines = append(lines, "  "+counts)
	for _, f := range d.Files {
		line := "  " + f.Status + " " + f.Path + " +" + strconv.Itoa(f.Additions) + " -" + strconv.Itoa(f.Deletions)
		if f.Collapsed != "" {
			line += " (collapsed: " + f.Collapsed + ")"
		}
		lines = append(lines, line)
	}
	if more := d.Stats.Files - len(d.Files); more > 0 {
		lines = append(lines, "  … and "+plural(more, "more file"))
	}
	return strings.Join(lines, "\n"), nil
}

// diffWhere is the source and the two sides on one line: `pr acme/web-app#42: main@4e1c9d2 .. feature/x@9ab12cd`.
func diffWhere(d DiffV1) string {
	where := d.Source.Kind
	switch {
	case d.Source.Repo != "" && d.Source.PR > 0:
		where += " " + d.Source.Repo + "#" + strconv.Itoa(d.Source.PR)
	case d.Source.Repo != "":
		where += " " + d.Source.Repo
	case d.Source.PR > 0:
		where += " #" + strconv.Itoa(d.Source.PR)
	}
	base, head := diffSide(d.Base), diffSide(d.Head)
	if d.Head.Dirty {
		head += " (uncommitted changes)"
	}
	if base == "" && head == "" {
		return where
	}
	return where + ": " + base + " .. " + strings.TrimSpace(head)
}

func diffSide(r DiffV1Revision) string {
	switch {
	case r.Ref != "" && r.SHA != "":
		return r.Ref + "@" + r.SHA
	case r.Ref != "":
		return r.Ref
	}
	return r.SHA
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return strconv.Itoa(n) + " " + noun + "s"
}

// ArtifactRef is an artifact a card names, with the kind of artifact the card shows: design@1 names designs, diff@1 a diff.
type ArtifactRef struct {
	ID   string
	Kind string
}

// ArtifactRefs lists the artifacts that the design@1 and diff@1 cards among cs name, in order (a card whose data doesn't decode names
// none; Validate has refused such a card before). The messaging write path asks the artifacts module about them.
func ArtifactRefs(cs []Card) []ArtifactRef {
	var refs []ArtifactRef
	for _, c := range cs {
		switch c.Key() {
		case DesignKey:
			var d DesignV1
			if json.Unmarshal(c.Data, &d) != nil {
				continue
			}
			for _, a := range d.Artifacts {
				refs = append(refs, ArtifactRef{ID: a.ID, Kind: "design"})
			}
		case DiffKey:
			var d DiffV1
			if json.Unmarshal(c.Data, &d) == nil {
				refs = append(refs, ArtifactRef{ID: d.ArtifactID, Kind: "diff"})
			}
		}
	}
	return refs
}
