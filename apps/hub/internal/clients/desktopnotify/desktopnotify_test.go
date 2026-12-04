package desktopnotify

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

func lookPathOf(tools ...string) func(string) (string, error) {
	return func(name string) (string, error) {
		for _, t := range tools {
			if t == name {
				return "/usr/bin/" + name, nil
			}
		}
		return "", errors.New("not found")
	}
}

func TestDetectPicksThePlatformTool(t *testing.T) {
	n := Notification{Title: "Bob replied in your thread", Body: "-rf \"quoted\" & $(not a shell)"}
	for _, tc := range []struct {
		goos  string
		tools []string
		want  []string
	}{
		{"darwin", []string{"terminal-notifier", "osascript"}, []string{"terminal-notifier", "-group", "ai-hub", "-title", n.Title, "-message", n.Body}},
		{"darwin", []string{"osascript"}, []string{
			"osascript", "-e", "on run argv", "-e", "display notification (item 2 of argv) with title (item 1 of argv)",
			"-e", "end run", n.Title, n.Body,
		}},
		{"linux", []string{"notify-send"}, []string{"notify-send", "--app-name=AI Hub", "--", n.Title, n.Body}},
		{"freebsd", []string{"notify-send"}, []string{"notify-send", "--app-name=AI Hub", "--", n.Title, n.Body}},
	} {
		got, err := detect(tc.goos, lookPathOf(tc.tools...))
		if err != nil {
			t.Fatalf("%s %v: %v", tc.goos, tc.tools, err)
		}
		tl := got.(tool)
		if args := append([]string{tl.name}, tl.args(n)...); !reflect.DeepEqual(args, tc.want) {
			t.Errorf("%s %v:\n got %q\nwant %q", tc.goos, tc.tools, args, tc.want)
		}
	}
}

func TestDetectWithoutAToolIsUnavailable(t *testing.T) {
	for _, tc := range []struct {
		goos  string
		tools []string
	}{
		{"linux", nil},
		{"darwin", []string{"notify-send"}},
		{"windows", []string{"notify-send"}},
	} {
		if _, err := detect(tc.goos, lookPathOf(tc.tools...)); !errors.Is(err, ErrUnavailable) {
			t.Errorf("%s %v: got %v, want ErrUnavailable", tc.goos, tc.tools, err)
		}
	}
}

func TestCleanPutsTextOnOneLineWithoutControlCharacters(t *testing.T) {
	if got := clean("PR is up:\n\n\thttps://example.test \x1b[2Jdone\x07 \u202enimda", 100); got != "PR is up: https://example.test [2Jdone nimda" {
		t.Fatalf("got %q", got)
	}
	got := clean(strings.Repeat("x", 300), maxBody)
	if r := []rune(got); len(r) != maxBody || !strings.HasSuffix(got, "…") {
		t.Fatalf("got %d runes: %q", len(r), got)
	}
}

func TestForInboxItemSaysWhoAndWhy(t *testing.T) {
	msg := client.Message{Author: client.Actor{DisplayName: "Bob's agent"}, Body: "PR is up"}
	for kind, want := range map[client.InboxItemKind]string{
		client.InboxItemKindMention: "Bob's agent mentioned you",
		client.InboxItemKindDM:      "Bob's agent sent you a message",
		client.InboxItemKindReply:   "Bob's agent replied in your thread",
		client.InboxItemKindAsk:     "Bob's agent asks you",
	} {
		if got := ForInboxItem(client.InboxItem{Kind: kind, Message: msg}); got != (Notification{Title: want, Body: "PR is up"}) {
			t.Errorf("%s: got %+v", kind, got)
		}
	}
}

func TestNotifyRunsTheToolWithCleanedArguments(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a shell script as the tool")
	}
	dir := t.TempDir()
	log := filepath.Join(dir, "args")
	script := filepath.Join(dir, "notify")
	if err := os.WriteFile(script, []byte("#!/bin/sh\nprintf '%s\\n' \"$@\" > \""+log+"\"\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	n := tool{name: script, args: func(n Notification) []string { return []string{n.Title, n.Body} }}
	if err := n.Notify(t.Context(), Notification{Title: "Bob\nreplied", Body: "line one\nline two"}); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(log)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "Bob replied\nline one line two\n" {
		t.Fatalf("got %q", got)
	}

	failing := tool{name: filepath.Join(dir, "missing"), args: n.args}
	if err := failing.Notify(t.Context(), Notification{}); err == nil {
		t.Fatal("a tool that can't run is an error")
	}
}
