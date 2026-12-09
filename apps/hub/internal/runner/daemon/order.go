package daemon

import (
	"context"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/clients/transcript"
	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/client"
)

// The soft check of #608. When a person's message started a turn, the agent says in the thread what it will do before
// it acts. After such a turn the daemon reads the turn's tool calls from the harness's own transcript on this machine
// (the parsers behind `hub session tail`, #400) and, if a side-effecting call came before the first reply into that
// thread, tells the hub the fact and the tool's name: a quiet note on the session. Nothing of the transcript leaves the
// machine (ADR-0012): the request has no field for a command, a path or a sentence. It never fails or holds up a turn.

// personTriggered says whether a person's message started the turn: one of its inbox items is a person's message, and
// it isn't a lead's wake (no inbox item). A sub-agent's turn has its own path (swarm.go) and is never checked; an
// agent's or an integration's message (a connector's wake, #424) isn't a person asking for something.
func personTriggered(items []client.InboxItem, leadWake bool) bool {
	if leadWake {
		return false
	}
	for _, it := range items {
		if it.Message.Author.Type == client.ActorTypeUser {
			return true
		}
	}
	return false
}

// orderCheck remembers where a turn's own lines start in the harness's transcript.
type orderCheck struct {
	harness string
	resume  string // the harness's session id
	thread  string
	reply   []string
	offset  int64
}

// startOrderCheck is called before a person-triggered turn runs. reply are the message ids a reply into the thread may
// name: its root and the messages that woke the agent.
func (d *Daemon) startOrderCheck(resumeID, threadID string, items []client.InboxItem) *orderCheck {
	c := &orderCheck{harness: d.cfg.Recipe.Harness, resume: resumeID, thread: threadID, reply: []string{threadID}}
	for _, it := range items {
		c.reply = append(c.reply, it.MessageId)
	}
	path, _, _ := transcript.Find(c.harness, c.resume, d.transcriptRoots())
	c.offset = transcript.Size(path)
	return c
}

// transcriptRoots are where this machine's harness transcripts are: the harness's own folders, and where this daemon's
// sandboxed sessions write theirs.
func (d *Daemon) transcriptRoots() transcript.Roots {
	roots := d.cfg.Transcripts
	if roots == (transcript.Roots{}) {
		roots = transcript.DefaultRoots()
	}
	if d.cfg.SandboxRoot != "" {
		roots.SandboxRoot = d.cfg.SandboxRoot
	}
	return roots
}

// finish reads what the turn added to the transcript and reports an action before the first reply. A transcript that
// can't be found or read says nothing: the check is soft.
func (d *Daemon) finishOrderCheck(c *orderCheck, sessionID string, log *slog.Logger) {
	path, _, _ := transcript.Find(c.harness, c.resume, d.transcriptRoots())
	if path == "" {
		return
	}
	items, err := transcript.ItemsSince(c.harness, path, c.offset)
	if err != nil {
		log.Debug("couldn't read the turn's transcript for the order check", "session", sessionID, "error", err)
		return
	}
	tool, acted := transcript.ActedBeforeSaying(items, c.thread, c.reply)
	if !acted {
		return
	}
	d.reportActedBeforeSaying(sessionID, tool, log)
}

// reportActedBeforeSaying sends the fact and the tool's name while the session is still held. A failure is logged and
// never fails the turn.
func (d *Daemon) reportActedBeforeSaying(sessionID, tool string, log *slog.Logger) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	resp, err := d.cfg.API.ReportThreadSessionActedBeforeSayingWithResponse(ctx, sessionID,
		&client.ReportThreadSessionActedBeforeSayingParams{IdempotencyKey: uuid.NewString()},
		client.ReportThreadSessionActedBeforeSayingRequest{Holder: d.cfg.Holder, Tool: tool})
	if err == nil && resp.StatusCode() != 204 {
		err = problemError("report_thread_session_acted_before_saying", resp.StatusCode(), resp.ApplicationproblemJSONDefault)
	}
	if err != nil {
		log.Warn("couldn't report that the turn acted before saying what it would do", "session", sessionID, "error", err)
		return
	}
	log.Info("the turn acted before saying what it would do", "session", sessionID, "tool", tool)
}
