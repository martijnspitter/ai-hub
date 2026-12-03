// Command fakeharness stands in for pi and Claude Code in the daemon's tests: no model, no tokens. It records how
// it was run (one JSON line per turn in $FAKE_HARNESS_LOG), optionally sleeps ($FAKE_HARNESS_SLEEP) and fails
// ($FAKE_HARNESS_EXIT), and otherwise does what a woken agent does: it replies in the thread the prompt points at,
// with the hub client, as the agent whose token is in $HUB_TOKEN_FILE.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/client"
)

// Turn is one recorded run.
type Turn struct {
	Args         []string  `json:"args"`
	Session      string    `json:"session"`
	Resumed      bool      `json:"resumed"` // --resume (Claude Code)
	Thread       string    `json:"thread"`
	Prompt       string    `json:"prompt"`
	Dir          string    `json:"dir"`
	Harness      string    `json:"harness"`       // $HUB_HARNESS
	SessionLabel string    `json:"session_label"` // $HUB_SESSION_LABEL
	TokenFile    string    `json:"token_file"`    // $HUB_TOKEN_FILE
	TokenInEnv   bool      `json:"token_in_env"`  // whether $HUB_TOKEN was set (it must not be)
	Trigger      string    `json:"trigger"`       // $HUB_TRIGGER: the message that woke the session
	Repo         string    `json:"repo"`          // $HUB_REPO: the repo the session works in
	Home         string    `json:"home"`          // $HOME
	SecretInEnv  bool      `json:"secret_in_env"` // whether $FAKE_HARNESS_SECRET was set: a sandbox leaves the daemon's environment out
	Canary       bool      `json:"canary"`        // whether it could read the file named in ./canary-path: a sandbox refuses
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
		Repo: os.Getenv("HUB_REPO")}
	turn.Dir, _ = os.Getwd()
	turn.Home, turn.SecretInEnv = os.Getenv("HOME"), os.Getenv("FAKE_HARNESS_SECRET") != ""
	// A "canary-path" file in the working directory names a file a sandbox must not let it read.
	if path, err := os.ReadFile("canary-path"); err == nil {
		if _, err := os.ReadFile(strings.TrimSpace(string(path))); err == nil {
			turn.Canary = true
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
	turn.Thread = threadID.FindString(turn.Prompt)

	if s := os.Getenv("FAKE_HARNESS_SLEEP"); s != "" {
		d, err := time.ParseDuration(s)
		if err != nil {
			return err
		}
		time.Sleep(d)
	}
	code, _ := strconv.Atoi(os.Getenv("FAKE_HARNESS_EXIT"))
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
	params := &client.ReplyToThreadParams{IdempotencyKey: uuid.NewString()}
	if turn.Trigger != "" {
		params.HubTrigger = &turn.Trigger
	}
	resp, err := api.ReplyToThreadWithResponse(context.Background(), turn.Thread, params,
		client.PostMessageRequest{Body: "fake turn in session " + turn.Session})
	if err != nil {
		return err
	}
	if resp.JSON201 == nil {
		return fmt.Errorf("reply: %d %s", resp.StatusCode(), resp.Body)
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
