package service

import (
	"bytes"
	"context"
	"encoding/xml"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// launchd is a per-user launchd agent (macOS): ~/Library/LaunchAgents/<Label>.plist in the gui/<uid> domain. It starts
// at login (RunAtLoad), launchd restarts a daemon that crashed (KeepAlive on a failed exit, at most every 30 seconds),
// and its output goes to ~/Library/Logs/ai-hub/daemon.log.
type launchd struct{ env Env }

func (l *launchd) Kind() string { return "launchd" }
func (l *launchd) File() string {
	return filepath.Join(l.env.Home, "Library", "LaunchAgents", Label+".plist")
}

func (l *launchd) LogFile() string {
	return filepath.Join(l.env.Home, "Library", "Logs", "ai-hub", "daemon.log")
}
func (l *launchd) domain() string { return "gui/" + strconv.Itoa(l.env.UID) }
func (l *launchd) target() string { return l.domain() + "/" + Label }

func (l *launchd) launchctl(ctx context.Context, args ...string) ([]byte, error) {
	out, err := l.env.Exec(ctx, "launchctl", args...)
	if err != nil {
		return out, fmt.Errorf("launchctl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return out, nil
}

func (l *launchd) Install(ctx context.Context, s Spec) (bool, error) {
	plist, err := l.plist(s)
	if err != nil {
		return false, err
	}
	if err := os.MkdirAll(filepath.Dir(l.LogFile()), 0o700); err != nil {
		return false, err
	}
	changed, err := writeIfChanged(l.File(), plist)
	if err != nil || !changed {
		return changed, err
	}
	if _, loaded := l.print(ctx); loaded {
		// launchd keeps the definition it loaded: unload it, so the next start loads the new one.
		if _, err := l.launchctl(ctx, "bootout", l.target()); err != nil {
			return true, err
		}
	}
	return true, nil
}

func (l *launchd) Current(s Spec) bool {
	plist, err := l.plist(s)
	return err == nil && holds(l.File(), plist)
}

func (l *launchd) Start(ctx context.Context) error {
	if _, loaded := l.print(ctx); loaded {
		_, err := l.launchctl(ctx, "kickstart", l.target())
		return err
	}
	// A bootstrap right after a bootout can fail while launchd still tears the old job down: try a few times.
	var err error
	for range 5 {
		if _, err = l.launchctl(ctx, "bootstrap", l.domain(), l.File()); err == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(l.env.Pause):
		}
	}
	return err
}

func (l *launchd) Restart(ctx context.Context) error {
	if _, loaded := l.print(ctx); !loaded {
		return l.Start(ctx)
	}
	_, err := l.launchctl(ctx, "kickstart", "-k", l.target())
	return err
}

func (l *launchd) Stop(ctx context.Context) error {
	if _, loaded := l.print(ctx); !loaded {
		return nil
	}
	// Unloading stops it for good this session: KeepAlive would restart a killed one. The plist stays, so launchd loads
	// it again at the next login.
	_, err := l.launchctl(ctx, "bootout", l.target())
	return err
}

func (l *launchd) Uninstall(ctx context.Context) error {
	if err := l.Stop(ctx); err != nil {
		return err
	}
	if err := os.Remove(l.File()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func (l *launchd) Status(ctx context.Context) (Status, error) {
	if !fileExists(l.File()) {
		return Status{State: NotInstalled}, nil
	}
	out, loaded := l.print(ctx)
	if !loaded {
		return Status{State: Stopped}, nil
	}
	st := Status{State: Stopped}
	for line := range strings.Lines(string(out)) {
		key, value, ok := strings.Cut(strings.TrimSpace(line), " = ")
		switch {
		case !ok:
		case key == "state" && value == "running":
			st.State = Running
		case key == "pid":
			st.PID, _ = strconv.Atoi(value)
		}
	}
	return st, nil
}

// print is `launchctl print` of the service; loaded is false when launchd doesn't have it.
func (l *launchd) print(ctx context.Context) ([]byte, bool) {
	out, err := l.env.Exec(ctx, "launchctl", "print", l.target())
	return out, err == nil
}

func (l *launchd) Notes(context.Context) []string { return nil }

// Others are the launchd agents in ~/Library/LaunchAgents other than ours whose program runs hub daemon.
func (l *launchd) Others(ctx context.Context) ([]Other, error) {
	dir := filepath.Dir(l.File())
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var others []Other
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		if e.IsDir() || filepath.Ext(e.Name()) != ".plist" || path == l.File() {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		label, program := readPlist(raw)
		if label == Label || !runsHubDaemon.MatchString(program) {
			continue
		}
		if label == "" {
			label = strings.TrimSuffix(e.Name(), ".plist")
		}
		o := Other{Name: label, File: path, Remove: []string{"rm " + shellQuote(path)}}
		// launchd has its job loaded: ask it by label, as the job's file may be named anything.
		if _, err := l.env.Exec(ctx, "launchctl", "print", l.domain()+"/"+label); err == nil {
			o.Running = true
			o.Remove = []string{"launchctl bootout " + l.domain() + "/" + label, o.Remove[0]}
		}
		others = append(others, o)
	}
	return others, nil
}

// readPlist reads an XML property list's Label and its program (Program, then the ProgramArguments, space-joined).
// Not a full plist parser: enough for a launchd agent's top-level keys.
func readPlist(raw []byte) (label, program string) {
	dec := xml.NewDecoder(bytes.NewReader(raw))
	dec.Strict = false
	var key, elem string
	var args []string
	for {
		tok, err := dec.Token()
		if err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			elem = t.Name.Local
		case xml.EndElement:
			elem = ""
		case xml.CharData:
			text := string(t)
			switch {
			case elem == "key":
				key = text
			case elem == "string" && key == "Label" && label == "":
				label = text
			case elem == "string" && (key == "Program" || key == "ProgramArguments"):
				args = append(args, text)
			}
		}
	}
	return label, strings.Join(args, " ")
}

func (l *launchd) plist(s Spec) (string, error) {
	if err := checkNoNewline(append([]string{s.Executable, l.LogFile()}, s.Args...)...); err != nil {
		return "", err
	}
	var b strings.Builder
	esc := func(v string) string {
		var out bytes.Buffer
		_ = xml.EscapeText(&out, []byte(v))
		return out.String()
	}
	b.WriteString(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<!-- Written by hub daemon start (AI Hub). Don't edit: run hub daemon start again with other flags. -->
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>` + Label + `</string>
	<key>ProgramArguments</key>
	<array>
`)
	for _, a := range append([]string{s.Executable}, s.Args...) {
		b.WriteString("\t\t<string>" + esc(a) + "</string>\n")
	}
	b.WriteString("\t</array>\n\t<key>EnvironmentVariables</key>\n\t<dict>\n")
	for _, k := range sortedKeys(s.Env) {
		if err := checkNoNewline(k, s.Env[k]); err != nil {
			return "", err
		}
		b.WriteString("\t\t<key>" + esc(k) + "</key>\n\t\t<string>" + esc(s.Env[k]) + "</string>\n")
	}
	b.WriteString(`	</dict>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>ThrottleInterval</key>
	<integer>30</integer>
	<key>ProcessType</key>
	<string>Interactive</string>
	<key>StandardOutPath</key>
	<string>` + esc(l.LogFile()) + `</string>
	<key>StandardErrorPath</key>
	<string>` + esc(l.LogFile()) + `</string>
</dict>
</plist>
`)
	return b.String(), nil
}

// shellQuote quotes a path for a command shown to the person to copy.
func shellQuote(s string) string {
	if s != "" && strings.Trim(s, "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789/._-~") == "" {
		return s
	}
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}
