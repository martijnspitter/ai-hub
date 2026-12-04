package selfupdate

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func archiveWith(t *testing.T, name, content string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	tw := tar.NewWriter(zw)
	for _, f := range []struct{ n, c string }{{"LICENSE", "MIT"}, {name, content}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.n, Mode: 0o644, Size: int64(len(f.c)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		_, _ = tw.Write([]byte(f.c))
	}
	_ = tw.Close()
	_ = zw.Close()
	return buf.Bytes()
}

func sumOf(b []byte) string { s := sha256.Sum256(b); return hex.EncodeToString(s[:]) }

// fakeGitHub serves a releases API and release files; files maps a path under /acme/hub/releases/download/ to a body.
func fakeGitHub(t *testing.T, latest string, prerelease bool, files map[string][]byte) Source {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/repos/acme/hub/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "hub/test" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Errorf("the check sends more than a User-Agent: %v", r.Header)
		}
		prerel := "false"
		if prerelease {
			prerel = "true"
		}
		_, _ = w.Write([]byte(`{"tag_name":"` + latest + `","draft":false,"prerelease":` + prerel + `}`))
	})
	mux.HandleFunc("/acme/hub/releases/download/", func(w http.ResponseWriter, r *http.Request) {
		b, ok := files[strings.TrimPrefix(r.URL.Path, "/acme/hub/releases/download/")]
		if !ok {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(b)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return Source{APIBase: srv.URL, DownloadBase: srv.URL, Repo: "acme/hub", UserAgent: "hub/test"}
}

func release(t *testing.T, tag string, mutate func(sums *string, archive *[]byte)) map[string][]byte {
	t.Helper()
	archive := archiveWith(t, "hub", "NEW BINARY")
	sums := sumOf(archive) + "  " + AssetName("linux", "arm64") + "\n" + sumOf([]byte("x")) + "  hub-server_linux_arm64.tar.gz\n"
	if mutate != nil {
		mutate(&sums, &archive)
	}
	return map[string][]byte{tag + "/checksums.txt": []byte(sums), tag + "/" + AssetName("linux", "arm64"): archive}
}

func installed(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "hub")
	if err := os.WriteFile(exe, []byte("OLD BINARY"), 0o755); err != nil {
		t.Fatal(err)
	}
	return exe
}

func leftovers(t *testing.T, exe string) []string {
	t.Helper()
	entries, _ := os.ReadDir(filepath.Dir(exe))
	var names []string
	for _, e := range entries {
		if e.Name() != "hub" {
			names = append(names, e.Name())
		}
	}
	return names
}

func TestLatestIsTheLatestNonPrerelease(t *testing.T) {
	src := fakeGitHub(t, "v0.2.0", false, nil)
	if got, err := src.Latest(context.Background()); err != nil || got != "v0.2.0" {
		t.Fatalf("Latest = %q, %v", got, err)
	}
	for name, s := range map[string]Source{
		"prerelease": fakeGitHub(t, "v0.3.0", true, nil),
		"bad tag":    fakeGitHub(t, "../../evil", false, nil),
	} {
		if got, err := s.Latest(context.Background()); err == nil {
			t.Errorf("%s: Latest = %q, want an error", name, got)
		}
	}
}

func TestInstallReplacesTheBinaryAfterVerifyingItsChecksum(t *testing.T) {
	src := fakeGitHub(t, "v0.2.0", false, release(t, "v0.2.0", nil))
	exe := installed(t)
	res, err := src.Install(context.Background(), "v0.2.0", "linux", "arm64", exe)
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(exe); string(b) != "NEW BINARY" {
		t.Fatalf("binary = %q", b)
	}
	if fi, _ := os.Stat(exe); fi.Mode().Perm() != 0o755 {
		t.Fatalf("mode = %v", fi.Mode())
	}
	if res.Version != "v0.2.0" || res.Asset != "hub_linux_arm64.tar.gz" || len(res.SHA256) != 64 {
		t.Fatalf("result = %+v", res)
	}
	if l := leftovers(t, exe); len(l) != 0 {
		t.Fatalf("left behind: %v", l)
	}
}

func TestInstallRefusesAndLeavesTheBinaryAlone(t *testing.T) {
	for name, tc := range map[string]struct {
		mutate func(*string, *[]byte)
		want   string
	}{
		"mismatch": {func(s *string, _ *[]byte) { *s = strings.Repeat("0", 64) + "  " + AssetName("linux", "arm64") + "\n" }, "checksum mismatch"},
		"missing":  {func(s *string, _ *[]byte) { *s = sumOf([]byte("x")) + "  other.tar.gz\n" }, "no entry"},
		"tampered": {func(_ *string, a *[]byte) { *a = archiveWith(t, "hub", "EVIL") }, "checksum mismatch"},
		"no hub in the archive": {func(s *string, a *[]byte) {
			*a = archiveWith(t, "not-hub", "x")
			*s = sumOf(*a) + "  " + AssetName("linux", "arm64") + "\n"
		}, "no hub binary"},
	} {
		src := fakeGitHub(t, "v0.2.0", false, release(t, "v0.2.0", tc.mutate))
		exe := installed(t)
		_, err := src.Install(context.Background(), "v0.2.0", "linux", "arm64", exe)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err = %v, want %q", name, err, tc.want)
		}
		if b, _ := os.ReadFile(exe); string(b) != "OLD BINARY" {
			t.Errorf("%s: binary changed to %q", name, b)
		}
		if l := leftovers(t, exe); len(l) != 0 {
			t.Errorf("%s: left behind %v", name, l)
		}
	}
}

func TestInstallNeedsAChecksumsFileAndAValidTag(t *testing.T) {
	files := release(t, "v0.2.0", nil)
	delete(files, "v0.2.0/checksums.txt")
	src := fakeGitHub(t, "v0.2.0", false, files)
	exe := installed(t)
	if _, err := src.Install(context.Background(), "v0.2.0", "linux", "arm64", exe); err == nil {
		t.Fatal("installed without checksums.txt")
	}
	if _, err := src.Install(context.Background(), "v0.2.0/../x", "linux", "arm64", exe); err == nil {
		t.Fatal("accepted a tag that isn't a version")
	}
	if b, _ := os.ReadFile(exe); string(b) != "OLD BINARY" {
		t.Fatalf("binary changed to %q", b)
	}
}

func TestDownloadsNeverFollowARedirectFromHTTPSToHTTP(t *testing.T) {
	plain := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("x")) }))
	defer plain.Close()
	tls := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, plain.URL, http.StatusFound)
	}))
	defer tls.Close()
	src := Source{HTTP: tls.Client(), UserAgent: "hub/test"}
	src.HTTP.CheckRedirect = refuseDowngrade
	if _, err := src.get(context.Background(), tls.URL, 10); err == nil || !strings.Contains(err.Error(), "https to http") {
		t.Fatalf("err = %v", err)
	}
}

func TestCheckIsCachedForADay(t *testing.T) {
	src := fakeGitHub(t, "v0.2.0", false, nil)
	dir := t.TempDir()
	now := time.Date(2026, 5, 1, 12, 0, 0, 0, time.UTC)
	if !Due(dir, now) || Cached(dir) != "" {
		t.Fatal("a fresh cache dir should be due and empty")
	}
	src.Refresh(context.Background(), dir, now)
	if Cached(dir) != "v0.2.0" {
		t.Fatalf("cached = %q", Cached(dir))
	}
	if Due(dir, now.Add(23*time.Hour)) || !Due(dir, now.Add(25*time.Hour)) {
		t.Fatal("due should flip after a day")
	}
}

func TestAFailedCheckIsNotRetriedUntilTomorrow(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	Source{APIBase: "http://127.0.0.1:1", UserAgent: "hub/test"}.Refresh(context.Background(), dir, now)
	if Due(dir, now.Add(time.Hour)) || Cached(dir) != "" {
		t.Fatal("a failed check should count as today's check and remember nothing")
	}
}
