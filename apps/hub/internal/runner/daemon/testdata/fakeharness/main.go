// Command fakeharness stands in for pi and Claude Code in the daemon's tests: no model, no tokens. It records how
// it was run (one JSON line per turn in $FAKE_HARNESS_LOG), optionally sleeps ($FAKE_HARNESS_SLEEP), waits until a file
// exists ($FAKE_HARNESS_HOLD) and fails ($FAKE_HARNESS_EXIT), and otherwise does what a woken agent does: it replies in
// the thread the prompt points at, with the hub client, as the agent whose token is in $HUB_TOKEN_FILE.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// Turn is one recorded run.
type Turn struct {
	Args         []string  `json:"args"`
	Session      string    `json:"session"`
	Resumed      bool      `json:"resumed"` // --resume (Claude Code)
	Thread       string    `json:"thread"`
	Prompt       string    `json:"prompt"`
	Dir          string    `json:"dir"`
	Harness      string    `json:"harness"`        // $HUB_HARNESS
	SessionLabel string    `json:"session_label"`  // $HUB_SESSION_LABEL
	TokenFile    string    `json:"token_file"`     // $HUB_TOKEN_FILE
	TokenInEnv   bool      `json:"token_in_env"`   // whether $HUB_TOKEN was set (it must not be)
	Trigger      string    `json:"trigger"`        // $HUB_TRIGGER: the message that woke the session
	Repo         string    `json:"repo"`           // $HUB_REPO: the repo the session works in
	Home         string    `json:"home"`           // $HOME
	SecretInEnv  bool      `json:"secret_in_env"`  // whether $FAKE_HARNESS_SECRET was set: a sandbox leaves the daemon's environment out
	Canary       bool      `json:"canary"`         // whether it could read the file named in ./canary-path: a sandbox refuses
	SwarmKey     bool      `json:"swarm_key"`      // whether $HUB_SWARM_KEY was set: only an owner's work-mode turn has one
	SwarmStart   int       `json:"swarm_start"`    // the status of `start_swarm` ($FAKE_HARNESS_SWARM): 0 when not tried
	SwarmAdd     int       `json:"swarm_add"`      // the status of `add_sub_agent`: 0 when not tried
	Cut          bool      `json:"cut"`            // whether the run was cut off ($FAKE_HARNESS_CUTS)
	Limited      bool      `json:"limited"`        // whether it answered with a usage limit ($FAKE_HARNESS_LIMITS)
	SwarmKeyHash string    `json:"swarm_key_hash"` // SHA-256 (hex) of $HUB_SWARM_KEY, to compare with a swarm's key_hash
	SwarmSecret  bool      `json:"swarm_secret"`   // whether the swarm key showed in the arguments or the prompt (it must not)
	TokenHashEnd string    `json:"token_hash_end"` // the same after the turn's sleep: a renewal rewrote the file when it differs
	TokenHash    string    `json:"token_hash"`     // SHA-256 (hex) of the token in $HUB_TOKEN_FILE, to tell tokens apart without recording one
	TokenPerm    uint32    `json:"token_perm"`     // the permission bits of $HUB_TOKEN_FILE
	ProbeThread  int       `json:"probe_thread"`   // the status of a reply in $FAKE_HARNESS_PROBE_THREAD with its own token: 0 when not tried
	ProbeRunners int       `json:"probe_runners"`  // the status of list_runners with its own token (runner administration is never a session's)
	CommandJSON  string    `json:"command_json"`   // $HUB_COMMAND_CONTEXT_JSON: what a command's turn is about
	Start        time.Time `json:"start"`
	End          time.Time `json:"end"`
}

var threadID = regexp.MustCompile(`msg_[0-9a-z]{26}`)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "fakeharness:", err)
		os.Exit(1)
	}
}

func run() error {
	args := os.Args[1:]
	turn := Turn{Args: args, Start: time.Now(), Harness: os.Getenv("HUB_HARNESS"), SessionLabel: os.Getenv("HUB_SESSION_LABEL"),
		TokenFile: os.Getenv("HUB_TOKEN_FILE"), TokenInEnv: os.Getenv("HUB_TOKEN") != "", Trigger: os.Getenv("HUB_TRIGGER"),
		Repo: os.Getenv("HUB_REPO"), CommandJSON: os.Getenv("HUB_COMMAND_CONTEXT_JSON")}
	turn.Dir, _ = os.Getwd()
	turn.Home, turn.SecretInEnv = os.Getenv("HOME"), os.Getenv("FAKE_HARNESS_SECRET") != ""
	// A "canary-path" file in the working directory names a file a sandbox must not let it read.
	// One path per line; Canary is whether it could read any of them.
	if paths, err := os.ReadFile("canary-path"); err == nil {
		for path := range strings.SplitSeq(strings.TrimSpace(string(paths)), "\n") {
			if _, err := os.ReadFile(path); err == nil {
				turn.Canary = true
			}
		}
	}
	for i, a := range args {
		switch a {
		case "--session-id":
			turn.Session = args[i+1]
		case "--resume":
			turn.Session, turn.Resumed = args[i+1], true
		}
	}
	turn.Prompt = prompt(args)
	if raw, err := os.ReadFile(turn.TokenFile); err == nil {
		sum := sha256.Sum256([]byte(strings.TrimSpace(string(raw))))
		turn.TokenHash = hex.EncodeToString(sum[:])
		if st, err := os.Stat(turn.TokenFile); err == nil {
			turn.TokenPerm = uint32(st.Mode().Perm())
		}
		probe(&turn, strings.TrimSpace(string(raw)))
	}
	turn.SwarmKey = os.Getenv("HUB_SWARM_KEY") != ""
	if k := os.Getenv("HUB_SWARM_KEY"); k != "" {
		sum := sha256.Sum256([]byte(k))
		turn.SwarmKeyHash = hex.EncodeToString(sum[:])
	}
	turn.SwarmSecret = turn.SwarmKey && strings.Contains(strings.Join(args, " "), os.Getenv("HUB_SWARM_KEY"))
	turn.Thread = threadID.FindString(turn.Prompt)

	if out := os.Getenv("FAKE_HARNESS_KEY_OUT"); out != "" { // a leaked key: the test uses it after the turn
		if err := os.WriteFile(out, []byte(os.Getenv("HUB_SWARM_KEY")), 0o600); err != nil {
			return err
		}
	}
	if out := os.Getenv("FAKE_HARNESS_TOKEN_OUT"); out != "" { // a leaked token: the test uses it after the turn
		if raw, err := os.ReadFile(turn.TokenFile); err == nil {
			if err := os.WriteFile(out, raw, 0o600); err != nil {
				return err
			}
		}
	}
	subAgent := strings.HasPrefix(turn.SessionLabel, "sub-agent")
	if os.Getenv("FAKE_HARNESS_NOISY_FAILURE") != "" {
		// A turn that failed for another reason after reading code or logs that mention a limit, in pi's json events:
		// an ordinary failure, never a limit.
		fmt.Println(`{"type":"message_end","message":{"role":"toolResult","content":[{"type":"text","text":"if status == 429 { rate limit exceeded; overloaded; usage limit reached }"}]}}`)
		fmt.Println(`{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error","errorMessage":"Error: Cannot find module './extension.js'"}}`)
		turn.End = time.Now()
		if err := record(turn); err != nil {
			return err
		}
		os.Exit(1)
	}
	if style := os.Getenv("FAKE_HARNESS_ERROR_STYLE"); style != "" {
		// A turn the harness itself ended with an error, and exited 0 as pi's json mode does ("pi") or Claude Code's
		// json output does ("claude"): $FAKE_HARNESS_ERROR_TEXT is its message. Never a reply.
		text, _ := json.Marshal(os.Getenv("FAKE_HARNESS_ERROR_TEXT"))
		if style == "pi" {
			fmt.Printf(`{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error","errorMessage":%s}}`+"\n", text)
		} else {
			fmt.Printf(`{"type":"result","subtype":"success","is_error":true,"result":%s}`+"\n", text)
		}
		turn.End = time.Now()
		if err := record(turn); err != nil {
			return err
		}
		os.Exit(0)
	}
	if limited(&turn) {
		// $FAKE_HARNESS_LIMITS runs hit the usage limit, as Claude Code words it: "limit reached|<epoch>" with the reset in
		// $FAKE_HARNESS_LIMIT_RESET (epoch seconds), and fail. $FAKE_HARNESS_LIMIT_FOR limits only the runs whose
		// session label starts with it.
		// $FAKE_HARNESS_LIMIT_STYLE=pi words it as pi's `--mode json` does, and exits 0 as pi does.
		code := 1
		if os.Getenv("FAKE_HARNESS_LIMIT_STYLE") == "pi" {
			fmt.Printf(`{"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error","errorMessage":"Claude AI usage limit reached|%s"}}`+"\n", os.Getenv("FAKE_HARNESS_LIMIT_RESET"))
			code = 0
		} else {
			fmt.Printf("Claude AI usage limit reached|%s\n", os.Getenv("FAKE_HARNESS_LIMIT_RESET"))
		}
		turn.End = time.Now()
		if err := record(turn); err != nil {
			return err
		}
		os.Exit(code)
	}
	crash := false
	if n, _ := strconv.Atoi(os.Getenv("FAKE_HARNESS_WAKE_FAILS")); n > 0 && strings.Contains(turn.Prompt, "A sub-agent of your swarm ended") {
		// The first n lead wakes crash, as a harness may: a counter file next to the log tells which wake this is.
		counter := os.Getenv("FAKE_HARNESS_LOG") + ".wakes"
		seen, _ := os.ReadFile(counter)
		if err := os.WriteFile(counter, append(seen, 'x'), 0o600); err != nil {
			return err
		}
		if len(seen) < n {
			crash = true
		}
	}
	if os.Getenv("FAKE_HARNESS_SWARM") != "" && !crash {
		if err := trySwarm(&turn, subAgent); err != nil {
			return err
		}
	}
	if started := os.Getenv("FAKE_HARNESS_STARTED"); started != "" {
		// Says the harness really runs now (before its sleep), so a test can act while a turn is in flight.
		if err := os.WriteFile(started, nil, 0o600); err != nil {
			return err
		}
	}
	sleep := os.Getenv("FAKE_HARNESS_SLEEP")
	if subAgent {
		sleep = os.Getenv("FAKE_HARNESS_SUB_SLEEP")
	}
	if ready := os.Getenv("FAKE_HARNESS_READY"); ready != "" && subAgent {
		// A sub-agent that is about to sleep says so, so a test can stop a harness that is really running.
		if err := os.WriteFile(ready, nil, 0o600); err != nil {
			return err
		}
	}
	if pids := os.Getenv("FAKE_HARNESS_CHILD"); pids != "" {
		// A harness with a child of its own (a make check, a dev server): the file gets "<harness pid> <child pid>".
		child := exec.Command("sleep", "60")
		if err := child.Start(); err != nil {
			return err
		}
		if err := os.WriteFile(pids, fmt.Appendf(nil, "%d %d", os.Getpid(), child.Process.Pid), 0o600); err != nil {
			return err
		}
	}
	if s := sleep; s != "" {
		d, err := time.ParseDuration(s)
		if err != nil {
			return err
		}
		time.Sleep(d)
	}
	if hold := os.Getenv("FAKE_HARNESS_HOLD"); hold != "" && !subAgent {
		// The turn runs until the test creates this file (#749): a test that must act while a turn is in flight
		// releases it when it is done, instead of sleeping for a guess at how long that takes.
		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			if _, err := os.Stat(hold); err == nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	if os.Getenv("FAKE_HARNESS_AWAIT_RENEWAL") != "" {
		// Wait until a renewal rewrote the token file (no fixed sleep: it holds however loaded the machine is).
		deadline := time.Now().Add(30 * time.Second)
		for time.Now().Before(deadline) {
			if raw, err := os.ReadFile(turn.TokenFile); err == nil {
				sum := sha256.Sum256([]byte(strings.TrimSpace(string(raw))))
				if hex.EncodeToString(sum[:]) != turn.TokenHash {
					break
				}
			}
			time.Sleep(20 * time.Millisecond)
		}
	}
	if cut(&turn) {
		// $FAKE_HARNESS_CUTS runs (of the sessions whose label starts with $FAKE_HARNESS_CUT_FOR) are cut off after their
		// sleep, as a lost connection does: with $FAKE_HARNESS_CUT_STYLE=network the harness says so on stderr
		// (a fetch that failed), with "plain" it says some progress on stdout and exits 1 (what a machine's sleep leaves),
		// with "silent" it exits 1 before it wrote anything.
		switch os.Getenv("FAKE_HARNESS_CUT_STYLE") {
		case "network":
			fmt.Fprintln(os.Stderr, "TypeError: fetch failed (cause: Error: read ECONNRESET)")
		case "plain":
			fmt.Println("working on it")
		}
		turn.End = time.Now()
		if err := record(turn); err != nil {
			return err
		}
		os.Exit(1)
	}
	if raw, err := os.ReadFile(turn.TokenFile); err == nil {
		sum := sha256.Sum256([]byte(strings.TrimSpace(string(raw))))
		turn.TokenHashEnd = hex.EncodeToString(sum[:])
	}
	if err := writeTranscript(turn); err != nil {
		return err
	}
	code, _ := strconv.Atoi(os.Getenv("FAKE_HARNESS_EXIT"))
	if crash {
		code = 1
	}
	if code == 0 {
		if err := reply(turn); err != nil {
			return err
		}
	}
	if out := os.Getenv("FAKE_HARNESS_STDOUT"); out != "" {
		fmt.Println(out)
	}
	turn.End = time.Now()
	if err := record(turn); err != nil {
		return err
	}
	os.Exit(code)
	return nil
}

// writeTranscript keeps the harness's own transcript of the turn, as pi and Claude Code do on the machine that runs
// them (#608): $FAKE_HARNESS_TRANSCRIPT is a recorded one ({{THREAD}} is the thread the prompt points at), appended to
// the session's file under $FAKE_HARNESS_TRANSCRIPT_ROOT (pi-agent/ and claude/ in it, where the daemon's test looks).
func writeTranscript(turn Turn) error {
	fixture, root := os.Getenv("FAKE_HARNESS_TRANSCRIPT"), os.Getenv("FAKE_HARNESS_TRANSCRIPT_ROOT")
	if fixture == "" || root == "" || turn.Session == "" {
		return nil
	}
	raw, err := os.ReadFile(fixture)
	if err != nil {
		return err
	}
	text := strings.ReplaceAll(string(raw), "{{THREAD}}", turn.Thread)
	path := filepath.Join(root, "claude", "projects", "work", turn.Session+".jsonl")
	if turn.Harness == "pi" {
		path = filepath.Join(root, "pi-agent", "sessions", "work", "20260105T090000_"+turn.Session+".jsonl")
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	_, err = f.WriteString(text)
	return err
}

// cut says whether this run is one of the first $FAKE_HARNESS_CUTS that are cut off; a counter file tells which run this is.
func cut(turn *Turn) bool {
	n, _ := strconv.Atoi(os.Getenv("FAKE_HARNESS_CUTS"))
	if n <= 0 || !strings.HasPrefix(turn.SessionLabel, os.Getenv("FAKE_HARNESS_CUT_FOR")) {
		return false
	}
	counter := os.Getenv("FAKE_HARNESS_LOG") + ".cuts"
	seen, _ := os.ReadFile(counter)
	if len(seen) >= n {
		return false
	}
	if err := os.WriteFile(counter, append(seen, 'x'), 0o600); err != nil {
		return false
	}
	turn.Cut = true
	return true
}

// limited says whether this run is one of the first $FAKE_HARNESS_LIMITS that answer with a usage limit; a counter file
// next to the log tells which run this is.
func limited(turn *Turn) bool {
	n, _ := strconv.Atoi(os.Getenv("FAKE_HARNESS_LIMITS"))
	if n <= 0 || !strings.HasPrefix(turn.SessionLabel, os.Getenv("FAKE_HARNESS_LIMIT_FOR")) {
		return false
	}
	counter := os.Getenv("FAKE_HARNESS_LOG") + ".limits"
	seen, _ := os.ReadFile(counter)
	if len(seen) >= n {
		return false
	}
	if err := os.WriteFile(counter, append(seen, 'x'), 0o600); err != nil {
		return false
	}
	turn.Limited = true
	return true
}

// prompt is the argument after -p that isn't an option (Claude Code), or the one after -- (pi).
func prompt(args []string) string {
	if i := slices.Index(args, "--"); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	if i := slices.Index(args, "-p"); i >= 0 && i+1 < len(args) && !strings.HasPrefix(args[i+1], "-") {
		return args[i+1]
	}
	return ""
}

func reply(turn Turn) error {
	raw, err := os.ReadFile(turn.TokenFile)
	if err != nil {
		return err
	}
	api, err := client.NewClientWithResponses(os.Getenv("HUB_SERVER")+"/v1", client.WithCredentials(client.Credentials{
		Token: strings.TrimSpace(string(raw)), Harness: turn.Harness, Label: turn.SessionLabel, Repo: turn.Repo,
	}))
	if err != nil {
		return err
	}
	if os.Getenv("FAKE_HARNESS_OVERVIEW") != "" { // what `hub overview set` does: keep the thread's Overview current (#548), before the reply, which ends the turn
		if err := setOverview(api, turn); err != nil {
			return err
		}
	}
	params := &client.ReplyToThreadParams{IdempotencyKey: uuid.NewString()}
	if turn.Trigger != "" {
		params.HubTrigger = &turn.Trigger
	}
	resp, err := api.ReplyToThreadWithResponse(context.Background(), turn.Thread, params,
		client.ReplyToThreadRequest{Body: "fake turn in session " + turn.Session})
	if err != nil {
		return err
	}
	if resp.JSON201 == nil {
		return fmt.Errorf("reply: %d %s", resp.StatusCode(), resp.Body)
	}
	return nil
}

// setOverview reads the thread's Overview and sets its goal and status at that version, as hub overview set does.
func setOverview(api *client.ClientWithResponses, turn Turn) error {
	ctx := context.Background()
	cur, err := api.GetThreadOverviewWithResponse(ctx, turn.Thread, &client.GetThreadOverviewParams{ActivityLimit: new(int)})
	if err != nil {
		return err
	}
	if cur.JSON200 == nil {
		return fmt.Errorf("get overview: %d %s", cur.StatusCode(), cur.Body)
	}
	goal, status := "Explain the retry logic of the sync job", client.OverviewStatusRunning
	resp, err := api.UpdateThreadOverviewWithResponse(ctx, turn.Thread,
		&client.UpdateThreadOverviewParams{IfMatch: fmt.Sprintf("%q", fmt.Sprint(cur.JSON200.Overview.Version)), IdempotencyKey: uuid.NewString()},
		client.UpdateThreadOverviewRequest{Goal: &goal, Status: &status})
	if err != nil {
		return err
	}
	if resp.JSON200 == nil {
		return fmt.Errorf("set overview: %d %s", resp.StatusCode(), resp.Body)
	}
	return nil
}

func record(turn Turn) error {
	line, err := json.Marshal(turn)
	if err != nil {
		return err
	}
	path := os.Getenv("FAKE_HARNESS_LOG")
	if path == "" { // a sandboxed turn's environment is its own: it logs in its own home
		path = filepath.Join(os.Getenv("HOME"), "turns.jsonl")
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(line, '\n'))
	return err
}

// trySwarm does what a harness told to run a swarm does: `hub swarm start` with $HUB_SWARM_KEY (or the forged key
// $FAKE_HARNESS_SWARM_KEY), then `hub swarm add`. A sub-agent only tries to add to the swarm its brief is in.
func trySwarm(turn *Turn, subAgent bool) error {
	raw, err := os.ReadFile(turn.TokenFile)
	if err != nil {
		return err
	}
	api, err := client.NewClientWithResponses(os.Getenv("HUB_SERVER")+"/v1", client.WithCredentials(client.Credentials{
		Token: strings.TrimSpace(string(raw)), Harness: turn.Harness, Label: turn.SessionLabel, Repo: turn.Repo,
	}))
	if err != nil {
		return err
	}
	ctx := context.Background()
	var key *string
	if k := os.Getenv("HUB_SWARM_KEY"); k != "" {
		key = &k
	}
	if k := os.Getenv("FAKE_HARNESS_SWARM_KEY"); k != "" {
		key = &k
	}
	swarmID := ""
	if !subAgent && strings.Contains(turn.Prompt, "A sub-agent of your swarm ended") {
		// The lead woken by a sub-agent's end (#195): it adds a second sub-agent to its swarm (never more), with the same key.
		list, err := api.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{})
		if err != nil || list.JSON200 == nil || len(list.JSON200.Data) == 0 || len(list.JSON200.Data[0].SubAgents) >= 2 {
			return err
		}
		swarmID = list.JSON200.Data[0].Id
	} else if mine := swarmOfKey(ctx, api, key, subAgent); mine != "" {
		// An owner's turn in the lead thread of its swarm (#264, $FAKE_HARNESS_SWARM_ADD_MINE): adds to the swarm its key
		// is the key of, instead of starting another.
		swarmID = mine
	} else if subAgent {
		list, err := api.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{})
		if err != nil || list.JSON200 == nil || len(list.JSON200.Data) == 0 {
			return err
		}
		swarmID = list.JSON200.Data[0].Id
	} else {
		started, err := api.StartSwarmWithResponse(ctx, &client.StartSwarmParams{IdempotencyKey: uuid.NewString(), HubSwarmKey: key},
			client.StartSwarmRequest{Title: "Migrate the billing tests"})
		if err != nil {
			return err
		}
		turn.SwarmStart = started.StatusCode()
		if started.JSON201 == nil {
			return nil
		}
		swarmID = started.JSON201.Id
		if os.Getenv("FAKE_HARNESS_SWARM_NOADD") != "" {
			return nil
		}
	}
	if swarmID == "" {
		return nil
	}
	added, err := api.AddSubAgentWithResponse(ctx, swarmID, &client.AddSubAgentParams{IdempotencyKey: uuid.NewString(), HubSwarmKey: key},
		client.AddSubAgentRequest{Brief: "Port the invoice tests"})
	if err != nil {
		return err
	}
	turn.SwarmAdd = added.StatusCode()
	return nil
}

// swarmOfKey is the id of the swarm at work whose key is key, when $FAKE_HARNESS_SWARM_ADD_MINE asks the lead to add to it.
func swarmOfKey(ctx context.Context, api *client.ClientWithResponses, key *string, subAgent bool) string {
	if os.Getenv("FAKE_HARNESS_SWARM_ADD_MINE") == "" || subAgent || key == nil {
		return ""
	}
	list, err := api.ListSwarmsWithResponse(ctx, &client.ListSwarmsParams{})
	if err != nil || list.JSON200 == nil {
		return ""
	}
	sum := sha256.Sum256([]byte(*key))
	for _, sw := range list.JSON200.Data {
		if sw.KeyHash == hex.EncodeToString(sum[:]) && sw.State == client.SwarmStateWorking {
			return sw.Id
		}
	}
	return ""
}

// probe says what the harness's own token can reach, when $FAKE_HARNESS_PROBE_THREAD asks: a reply in that thread, and
// the agent's runner administration.
func probe(turn *Turn, token string) {
	other := os.Getenv("FAKE_HARNESS_PROBE_THREAD")
	if other == "" {
		return
	}
	api, err := client.NewClientWithResponses(os.Getenv("HUB_SERVER")+"/v1", client.WithCredentials(client.Credentials{Token: token, Harness: turn.Harness, Label: turn.SessionLabel, Repo: turn.Repo}))
	if err != nil {
		return
	}
	ctx := context.Background()
	if r, err := api.ReplyToThreadWithResponse(ctx, other, &client.ReplyToThreadParams{IdempotencyKey: uuid.NewString()}, client.ReplyToThreadRequest{Body: "a probe"}); err == nil {
		turn.ProbeThread = r.StatusCode()
	}
	if r, err := api.ListRunnersWithResponse(ctx, &client.ListRunnersParams{}); err == nil {
		turn.ProbeRunners = r.StatusCode()
	}
}
