package gitdiff

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"sort"
	"strings"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The hub's limits on a diff (domain/diff.go, ADR-0036): the CLI checks them first, so the person learns what to do before
// anything is uploaded.
const (
	MaxBytes = 2 << 20
	MaxFiles = 500
)

// checkLimits says how to get under a limit, naming what costs the most. size is the document's length.
func checkLimits(doc client.DiffContentV1, size int) error {
	if len(doc.Files) > MaxFiles {
		return usage(fmt.Sprintf("this diff changes %d files; the hub keeps at most %d", len(doc.Files), MaxFiles),
			"a diff that wide is not reviewed in one piece: post a narrower one (--commit for one commit, --range a..b for part of the history). "+
				"Most files are under "+busiestFolders(doc.Files)+". --exclude keeps a file's name and counts, so it doesn't lower the number of files.")
	}
	if size <= MaxBytes {
		return nil
	}
	type sized struct {
		path string
		n    int
	}
	var all []sized
	for _, f := range doc.Files {
		if f.Collapsed != nil {
			continue
		}
		var buf bytes.Buffer
		enc := json.NewEncoder(&buf)
		enc.SetEscapeHTML(false)
		_ = enc.Encode(f)
		all = append(all, sized{f.Path, buf.Len()})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].n > all[j].n })
	var names []string
	for _, s := range all[:min(3, len(all))] {
		names = append(names, fmt.Sprintf("%s (%s)", s.path, humanSize(s.n)))
	}
	hint := "leave out what a reviewer doesn't need: --exclude keeps a file's name and counts and its content never leaves this machine"
	msg := fmt.Sprintf("this diff is %s; the hub keeps at most %s", humanSize(size), humanSize(MaxBytes))
	if len(all) > 0 {
		msg += ". The biggest files: " + strings.Join(names, ", ")
		hint += ", for example " + ExcludeExample(all[0].path)
	}
	return usage(msg, hint)
}

// busiestFolders names the folders that hold the most changed files.
func busiestFolders(files []client.DiffFile) string {
	count := map[string]int{}
	for _, f := range files {
		count[path.Dir(f.Path)]++
	}
	type fc struct {
		dir string
		n   int
	}
	var all []fc
	for d, n := range count {
		all = append(all, fc{d, n})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].n != all[j].n {
			return all[i].n > all[j].n
		}
		return all[i].dir < all[j].dir
	})
	var parts []string
	for _, f := range all[:min(3, len(all))] {
		parts = append(parts, fmt.Sprintf("%s/ (%d)", f.dir, f.n))
	}
	return strings.Join(parts, ", ")
}

func humanSize(n int) string {
	switch {
	case n >= 1<<20:
		return fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	case n >= 1<<10:
		return fmt.Sprintf("%.0f KiB", float64(n)/(1<<10))
	}
	return fmt.Sprintf("%d B", n)
}
