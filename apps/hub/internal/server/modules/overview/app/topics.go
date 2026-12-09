package app

import (
	"github.com/martijnspitter/ai-hub/apps/hub/internal/server/platform/auth"
)

// Buckets a topic is in (#278).
const (
	BucketDone       = "done"
	BucketInProgress = "in_progress"
	BucketNotStarted = "not_started"
	BucketStuck      = "stuck"
	BucketWaiting    = "waiting"
)

// Topic kinds.
const (
	TopicOpenPoint = "open_point"
	TopicStep      = "step"
	TopicAsk       = "ask"
	TopicHandoff   = "handoff"
	TopicReference = "reference"
)

// Topic is one thing a thread is about: derived from what the overview reads, never typed in.
type Topic struct {
	Kind, Title, Bucket, State string
	Who                        []auth.Profile
	MessageID                  string // the ask's or handoff's message in the thread, when known (for the web to jump to)
	ID                         string // the thread (its Overview's points and steps), the message with the link, or the ask or handoff id
}

// TopicCounts is how many topics are in each bucket.
type TopicCounts struct{ Total, Done, InProgress, NotStarted, Stuck, Waiting int }

// Topics are a thread's topics and their counts.
type Topics struct {
	Items  []Topic
	Counts TopicCounts
}

// DeriveTopics maps the Overview's open points and steps, the asks, handoffs and the references with
// a known state to topics. Sources with a state that is no topic (expired or cancelled ask, declined handoff,
// reference without a link card) are left out. Nothing is merged across sources. Pure.
func DeriveTopics(sum Summary, threadID string, asks []Ask, handoffs []Handoff, refs []LinkedItem, known []auth.Profile) Topics {
	out := Topics{Items: []Topic{}}
	add := func(t Topic) {
		if t.Who == nil {
			t.Who = []auth.Profile{}
		}
		out.Items = append(out.Items, t)
		out.Counts.Total++
		switch t.Bucket {
		case BucketDone:
			out.Counts.Done++
		case BucketInProgress:
			out.Counts.InProgress++
		case BucketNotStarted:
			out.Counts.NotStarted++
		case BucketStuck:
			out.Counts.Stuck++
		case BucketWaiting:
			out.Counts.Waiting++
		}
	}
	for _, p := range sum.OpenPoints {
		if b, ok := map[string]string{"open": BucketNotStarted, "in_progress": BucketInProgress, "done": BucketDone, "stuck": BucketStuck}[p.State]; ok {
			var who []auth.Profile
			if p.Owner != nil {
				who = []auth.Profile{*p.Owner}
			}
			add(Topic{Kind: TopicOpenPoint, Title: p.Text, Bucket: b, State: p.State, Who: who, ID: threadID})
		}
	}
	for _, s := range sum.Steps {
		if b, ok := map[string]string{"pending": BucketNotStarted, "working": BucketInProgress, "done": BucketDone, "blocked": BucketStuck, "failed": BucketStuck}[s.State]; ok {
			add(Topic{Kind: TopicStep, Title: s.Title, Bucket: b, State: s.State, ID: threadID})
		}
	}
	for _, a := range asks {
		switch a.State {
		case "open":
			add(Topic{Kind: TopicAsk, Title: a.Question, Bucket: BucketWaiting, State: a.State, Who: a.AskedFor, ID: a.ID, MessageID: a.MessageID})
		case "answered":
			add(Topic{Kind: TopicAsk, Title: a.Question, Bucket: BucketDone, State: a.State, ID: a.ID, MessageID: a.MessageID})
		}
	}
	for _, h := range handoffs {
		t := Topic{Kind: TopicHandoff, Title: h.What, State: h.State, ID: h.ID, MessageID: h.MessageID}
		switch h.State {
		case "requested":
			t.Bucket, t.Who = BucketNotStarted, []auth.Profile{h.Owner}
		case "accepted", "working":
			t.Bucket, t.Who = BucketInProgress, []auth.Profile{h.Agent}
		case "done":
			t.Bucket = BucketDone
		case "failed":
			t.Bucket = BucketStuck
		default:
			continue
		}
		add(t)
	}
	for _, r := range refs {
		var b string
		switch r.State {
		case "open", "draft":
			b = BucketInProgress
		case "merged", "closed":
			b = BucketDone
		default: // unknown (a mention without a card): no state to count, so no topic
			continue
		}
		title := r.Label
		if r.Title != "" {
			title += " " + r.Title
		}
		add(Topic{Kind: TopicReference, Title: title, Bucket: b, State: r.State, ID: r.MessageID})
	}
	return out
}
