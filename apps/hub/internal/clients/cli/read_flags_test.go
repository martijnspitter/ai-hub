package cli

import (
	"errors"
	"testing"
)

func TestReadFlagsValidate(t *testing.T) {
	const thread, space = "msg_01", "spc_01"
	tests := []struct {
		name string
		f    readFlags
		msg  string // "" = accepted
		hint string
	}{
		{"thread plain", readFlags{ref: thread, contextN: 3}, "", ""},
		{"space plain", readFlags{ref: space, contextN: 3}, "", ""},
		{"space archived", readFlags{ref: space, archived: true, contextN: 3}, "", ""},
		{"thread tail new around", readFlags{ref: thread, tail: 5, onlyNew: true, around: "msg_02", contextN: 3, contextSet: true}, "", ""},
		{"mark-read on space", readFlags{ref: space, markRead: true}, "--mark-read is for a thread", "pass a thread id (msg_…): you mark what you have read, not a whole channel"},
		{"tail on space", readFlags{ref: space, tail: 3}, "--tail and --new are for a thread", "pass a thread id (msg_…)"},
		{"new on space", readFlags{ref: space, onlyNew: true}, "--tail and --new are for a thread", "pass a thread id (msg_…)"},
		{"around on space", readFlags{ref: space, around: "msg_02"}, "--around and --context are for a thread", "pass a thread id (msg_…), with the message id from hub search"},
		{"context on space", readFlags{ref: space, contextSet: true, contextN: 3}, "--around and --context are for a thread", "pass a thread id (msg_…), with the message id from hub search"},
		{"archived on thread", readFlags{ref: thread, archived: true}, "--archived is for a channel or conversation", "a thread is readable whatever its state: hub read <thread>"},
		{"context without around", readFlags{ref: thread, contextSet: true, contextN: 3}, "--context goes with --around", "hub read <thread> --around <message> --context 3"},
		{"context too big", readFlags{ref: thread, around: "msg_02", contextSet: true, contextN: 51}, "--context takes 0 to 50", "page with --after for more"},
		{"context negative", readFlags{ref: thread, around: "msg_02", contextSet: true, contextN: -1}, "--context takes 0 to 50", "page with --after for more"},
		{"tail too big", readFlags{ref: thread, tail: 201, contextN: 3}, "--tail takes 1 to 200", "page back with --after for more"},
		{"tail negative", readFlags{ref: thread, tail: -1, contextN: 3}, "--tail takes 1 to 200", "page back with --after for more"},
		{"overview thread", readFlags{ref: thread, overview: true}, "", ""},
		{"overview on space", readFlags{ref: space, overview: true}, "--overview is for a thread", "pass a thread id (msg_…)"},
		{"overview with tail", readFlags{ref: thread, overview: true, tail: 2}, "--overview shows no messages", "use it alone, or read the thread with --tail or --new afterwards"},
		{"overview with new", readFlags{ref: thread, overview: true, onlyNew: true}, "--overview shows no messages", "use it alone, or read the thread with --tail or --new afterwards"},
		{"overview with mark-read", readFlags{ref: thread, overview: true, markRead: true}, "--overview shows no messages", "use it alone, or read the thread with --tail or --new afterwards"},
		{"overview with around", readFlags{ref: thread, overview: true, around: "msg_02"}, "--overview shows no messages", "use it alone, or read the thread with --tail or --new afterwards"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.f.validate()
			if tc.msg == "" {
				if err != nil {
					t.Fatalf("want accepted, got %v", err)
				}
				return
			}
			var ee *exitError
			if !errors.As(err, &ee) {
				t.Fatalf("want exitError, got %v", err)
			}
			if ee.code != ExitUsage || ee.msg != tc.msg || ee.hint != tc.hint {
				t.Fatalf("got code=%d msg=%q hint=%q", ee.code, ee.msg, ee.hint)
			}
		})
	}
}
