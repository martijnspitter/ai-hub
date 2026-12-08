// Package transcript finds, reads and renders the transcript a harness (pi, Claude Code) keeps of a session on the
// machine that ran it (#400). It is pure and local: nothing here talks to the hub, and a transcript never leaves the
// machine (ADR-0007, ADR-0012). The renderer shows it like the terminal: the prompt, the agent's messages, one line
// per tool call, its result truncated, and turn boundaries. Text goes through termsafe at the CLI's stdout.
package transcript

import (
	"encoding/json"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"
)

// Kind is what an Item is.
type Kind int

const (
	Prompt    Kind = iota // a user prompt: starts a turn
	Assistant             // the agent's message text
	Tool                  // a tool call, one line: Name and Arg
	Result                // a tool's result
)

// Item is one thing to show, read from one line of a transcript.
type Item struct {
	Kind  Kind
	Time  time.Time
	Text  string // Prompt, Assistant, Result
	Name  string // Tool: the tool's name, capitalised (Bash, Edit)
	Arg   string // Tool: what it works on (a command, a file's base name)
	IsErr bool   // Result
}

// Harnesses whose transcripts are understood.
const (
	HarnessPi         = "pi"
	HarnessClaudeCode = "claude-code"
)

// Parse reads one line of the harness's transcript. Lines that show nothing (headers, thinking, bookkeeping) and lines
// that aren't JSON give no items.
func Parse(harness string, line []byte) []Item {
	switch harness {
	case HarnessPi:
		return parsePi(line)
	case HarnessClaudeCode:
		return parseClaude(line)
	}
	return nil
}

func parseTime(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}

type block struct {
	Type      string          `json:"type"`
	Text      string          `json:"text"`
	Name      string          `json:"name"`
	Arguments json.RawMessage `json:"arguments"` // pi
	Input     json.RawMessage `json:"input"`     // Claude Code
	Content   json.RawMessage `json:"content"`   // Claude Code tool_result
	IsError   bool            `json:"is_error"`
}

// blocks reads a message's content: a string is one text block.
func blocks(raw json.RawMessage) []block {
	if len(raw) == 0 {
		return nil
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return []block{{Type: "text", Text: s}}
	}
	var bs []block
	_ = json.Unmarshal(raw, &bs)
	return bs
}

func joinText(bs []block) string {
	var parts []string
	for _, b := range bs {
		if b.Type == "text" && b.Text != "" {
			parts = append(parts, b.Text)
		}
	}
	return strings.Join(parts, "\n")
}

func parsePi(line []byte) []Item {
	var ev struct {
		Type      string `json:"type"`
		Timestamp string `json:"timestamp"`
		Message   struct {
			Role    string          `json:"role"`
			IsError bool            `json:"isError"`
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &ev) != nil || ev.Type != "message" {
		return nil
	}
	at := parseTime(ev.Timestamp)
	bs := blocks(ev.Message.Content)
	switch ev.Message.Role {
	case "user":
		if t := joinText(bs); t != "" {
			return []Item{{Kind: Prompt, Time: at, Text: t}}
		}
	case "toolResult":
		return []Item{{Kind: Result, Time: at, Text: joinText(bs), IsErr: ev.Message.IsError}}
	case "assistant":
		var items []Item
		for _, b := range bs {
			switch b.Type {
			case "text":
				if strings.TrimSpace(b.Text) != "" {
					items = append(items, Item{Kind: Assistant, Time: at, Text: b.Text})
				}
			case "toolCall":
				items = append(items, toolItem(at, b.Name, b.Arguments))
			}
		}
		return items
	}
	return nil
}

func parseClaude(line []byte) []Item {
	var ev struct {
		Type      string `json:"type"`
		Timestamp string `json:"timestamp"`
		IsMeta    bool   `json:"isMeta"` // text the harness injected itself (a skill's body): not a prompt
		Message   struct {
			Role    string          `json:"role"`
			Content json.RawMessage `json:"content"`
		} `json:"message"`
	}
	if json.Unmarshal(line, &ev) != nil || (ev.Type != "user" && ev.Type != "assistant") || ev.IsMeta {
		return nil
	}
	at := parseTime(ev.Timestamp)
	bs := blocks(ev.Message.Content)
	var items []Item
	if ev.Type == "user" {
		var prompt []block
		for _, b := range bs {
			if b.Type == "tool_result" {
				items = append(items, Item{Kind: Result, Time: at, Text: joinText(blocks(b.Content)), IsErr: b.IsError})
			} else {
				prompt = append(prompt, b)
			}
		}
		if t := joinText(prompt); t != "" {
			items = append([]Item{{Kind: Prompt, Time: at, Text: t}}, items...)
		}
		return items
	}
	for _, b := range bs {
		switch b.Type {
		case "text":
			if strings.TrimSpace(b.Text) != "" {
				items = append(items, Item{Kind: Assistant, Time: at, Text: b.Text})
			}
		case "tool_use":
			items = append(items, toolItem(at, b.Name, b.Input))
		}
	}
	return items
}

// toolItem is a tool call as one line: the tool's name and the one argument that says what it works on.
func toolItem(at time.Time, name string, args json.RawMessage) Item {
	it := Item{Kind: Tool, Time: at, Name: capitalise(name)}
	var m map[string]any
	if json.Unmarshal(args, &m) != nil {
		return it
	}
	for _, key := range []string{"command", "file_path", "path", "pattern", "url", "query", "description", "prompt"} {
		v, ok := m[key].(string)
		if !ok || v == "" {
			continue
		}
		if key == "file_path" || key == "path" {
			v = filepath.Base(v)
		}
		it.Arg = v
		return it
	}
	if len(m) > 0 {
		it.Arg = string(args)
	}
	return it
}

func capitalise(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// Options say how much Render shows.
type Options struct {
	Full bool // no truncation of prompts, tool lines and results
}

const (
	promptLines = 6
	resultLines = 3
	lineWidth   = 160
)

// Renderer prints Items like the terminal. It keeps the turn count, so feed it one transcript's items in order.
type Renderer struct {
	w    io.Writer
	opts Options
	turn int
}

// NewRenderer renders to w.
func NewRenderer(w io.Writer, opts Options) *Renderer { return &Renderer{w: w, opts: opts} }

// Render prints one item.
func (r *Renderer) Render(it Item) error {
	switch it.Kind {
	case Prompt:
		r.turn++
		head := fmt.Sprintf("── turn %d", r.turn)
		if !it.Time.IsZero() {
			head += " · " + it.Time.UTC().Format("15:04:05")
		}
		if _, err := fmt.Fprintf(r.w, "\n%s ──\n", head); err != nil {
			return err
		}
		return r.lines("> ", it.Text, promptLines)
	case Assistant:
		_, err := fmt.Fprintln(r.w, strings.TrimRight(it.Text, "\n"))
		return err
	case Tool:
		line := it.Name
		if it.Arg != "" {
			line += ": " + r.clip(firstLine(it.Arg))
		}
		_, err := fmt.Fprintf(r.w, "• %s\n", line)
		return err
	case Result:
		text := strings.TrimRight(it.Text, "\n")
		if it.IsErr {
			text = "error: " + text
		}
		if strings.TrimSpace(text) == "" {
			return nil
		}
		return r.lines("    ", text, resultLines)
	}
	return nil
}

// lines prints text with a prefix per line, at most max lines (all with Full), each cut at lineWidth.
func (r *Renderer) lines(prefix, text string, max int) error {
	ls := strings.Split(text, "\n")
	shown := ls
	if !r.opts.Full && len(ls) > max {
		shown = ls[:max]
	}
	for _, l := range shown {
		if _, err := fmt.Fprintf(r.w, "%s%s\n", prefix, r.clip(l)); err != nil {
			return err
		}
	}
	if len(shown) < len(ls) {
		_, err := fmt.Fprintf(r.w, "%s… %d more lines (--full shows all)\n", prefix, len(ls)-len(shown))
		return err
	}
	return nil
}

func (r *Renderer) clip(s string) string {
	if r.opts.Full {
		return s
	}
	if rs := []rune(s); len(rs) > lineWidth {
		return string(rs[:lineWidth]) + "…"
	}
	return s
}

func firstLine(s string) string {
	l, _, _ := strings.Cut(s, "\n")
	return l
}
