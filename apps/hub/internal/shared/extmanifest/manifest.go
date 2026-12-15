// Package extmanifest parses and checks an extension's manifest, hub-extension.toml (ADR-0038 decision 1, #430). It is pure
// (bytes or an fs.FS in, a value or the list of problems out) and shared: the `hub` CLI reads the manifest on the machine and
// reports the declared catalog to the hub; the hub checks the same rules again on what it receives (problemsOf), so a catalog is
// valid whoever sent it. In v1 an extension brings prompt commands only; the other contributions the manifest reserves (link
// handlers, event hooks, schedules, a connector) are refused as "not in v1", and so is any key this version doesn't know,
// so the manifest can grow without an old hub misreading a new one.
//
// The TOML library is used in exactly one place, Parse, and only to decode and to list what it did not decode (Undecoded).
package extmanifest

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/BurntSushi/toml"

	"github.com/martijnspitter/ai-hub/apps/hub/internal/shared/references"
)

// ManifestFile is the manifest's file name, at the root of the extension.
const ManifestFile = "hub-extension.toml"

// Kinds and effects of a command.
const (
	KindPrompt = "prompt"
	KindScript = "script"

	EffectsRead  = "read"
	EffectsWrite = "write"
)

// Argument types.
const (
	ArgString  = "string"
	ArgInteger = "integer"
	ArgBoolean = "boolean"
	ArgChoice  = "choice"
	// ArgReference is a pull request or an issue (#732): one of the thread's, or typed as `owner/repo#12`, `#12` or a URL. The hub
	// resolves it when the invocation is recorded.
	ArgReference = "reference"
)

// Kinds a reference argument takes (Arg.Kinds); none listed is both.
const (
	RefPullRequest = "pull_request"
	RefIssue       = "issue"
)

// Limits (the hub applies the same ones).
const (
	MaxCommands    = 50
	MaxArgs        = 10
	MaxOptions     = 20
	MaxNameRunes   = 80
	MaxTextRunes   = 400
	MaxValueRunes  = 400
	maxIDLen       = 40
	maxPlatforms   = 8
	maxVersionLen  = 64
	maxPromptBytes = 200
)

// Manifest is a parsed hub-extension.toml.
type Manifest struct {
	ID            string    `toml:"id" json:"id"`
	Name          string    `toml:"name" json:"name"`
	Version       string    `toml:"version" json:"version"`
	MinHubVersion string    `toml:"min_hub_version" json:"min_hub_version,omitempty"`
	Platforms     []string  `toml:"platforms" json:"platforms,omitempty"`
	Commands      []Command `toml:"commands" json:"commands"`
}

// Command is one command the extension declares.
type Command struct {
	Kind        string `toml:"kind" json:"kind"`
	ID          string `toml:"id" json:"id"`
	Title       string `toml:"title" json:"title"`
	Description string `toml:"description" json:"description"`
	Effects     string `toml:"effects" json:"effects"`
	// Prompt is the Markdown file of a prompt command, relative to the extension. It stays on the machine.
	Prompt string `toml:"prompt" json:"prompt,omitempty"`
	Args   []Arg  `toml:"args" json:"args,omitempty"`
	// Output is the shape of the command's answer ([commands.output], ADR-0038 amendment 2): nil, it answers with a message.
	Output *Output `toml:"output" json:"output,omitempty"`
}

// Arg is one argument of a command: a small schema the hub validates a run against.
type Arg struct {
	ID          string   `toml:"id" json:"id"`
	Title       string   `toml:"title" json:"title"`
	Description string   `toml:"description" json:"description,omitempty"`
	Type        string   `toml:"type" json:"type"`
	Required    bool     `toml:"required" json:"required"`
	Default     string   `toml:"default" json:"default,omitempty"`
	Options     []string `toml:"options" json:"options,omitempty"`
	// Kinds are what a reference argument takes: RefPullRequest, RefIssue or both (none listed).
	Kinds []string `toml:"kinds" json:"kinds,omitempty"`
}

// reserved are the tables the manifest keeps for later (ADR-0038 decisions 1, 9, 10): refused for now.
var reserved = []string{"link_handlers", "hooks", "event_hooks", "schedules", "connector"}

// Problems is what is wrong with a manifest: one line per problem, each naming the key.
type Problems []string

// Error implements error.
func (p Problems) Error() string {
	return "invalid " + ManifestFile + ":\n  - " + strings.Join(p, "\n  - ")
}

var (
	idPattern      = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)
	versionPattern = regexp.MustCompile(`^v?\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?$`)
)

// Parse decodes a manifest and checks it (problemsOf). Unknown keys are refused, reserved tables as "not in v1".
func Parse(data []byte) (Manifest, error) {
	var m Manifest
	md, err := toml.Decode(string(data), &m)
	if err != nil {
		return Manifest{}, Problems{"not valid TOML: " + strings.TrimSpace(err.Error())}
	}
	var problems Problems
	for _, key := range md.Undecoded() {
		problems = append(problems, undecoded(key))
	}
	problems = append(problems, problemsOf(m, true)...)
	if len(problems) > 0 {
		return Manifest{}, problems
	}
	return m, nil
}

func undecoded(key toml.Key) string {
	if len(key) > 0 && slices.Contains(reserved, key[0]) {
		return "[" + key[0] + "] is not in v1: the manifest reserves it, remove it for now"
	}
	return "unknown key " + key.String() + ": this version of the hub doesn't know it"
}

// CheckCatalog verifies what the hub receives (Parse applies the same rules to a file): the same rules, except that it never sees a prompt's path (it stays on the
// machine), so none is required.
func CheckCatalog(m Manifest) error { return asError(problemsOf(m, false)) }

func asError(p Problems) error {
	if len(p) > 0 {
		return p
	}
	return nil
}

func problemsOf(m Manifest, withPaths bool) Problems {
	c := checker{withPaths: withPaths}
	c.id("id", m.ID)
	c.text("name", m.Name, MaxNameRunes, true)
	if m.Version == "" || len(m.Version) > maxVersionLen || !versionPattern.MatchString(m.Version) {
		c.add("version must be a semantic version such as 0.1.0")
	}
	if m.MinHubVersion != "" && (len(m.MinHubVersion) > maxVersionLen || !versionPattern.MatchString(m.MinHubVersion)) {
		c.add("min_hub_version must be a semantic version such as 0.1.0")
	}
	if len(m.Platforms) > maxPlatforms {
		c.add("platforms lists more than 8 entries")
	}
	for _, p := range m.Platforms {
		c.text("platforms entry", p, 40, true)
	}
	if len(m.Commands) == 0 {
		c.add("the extension declares no [[commands]]: add at least one")
	}
	if len(m.Commands) > MaxCommands {
		c.add(fmt.Sprintf("more than %d commands", MaxCommands))
	}
	seen := map[string]bool{}
	for i, cmd := range m.Commands {
		where := fmt.Sprintf("commands[%d]", i)
		if cmd.ID != "" {
			where = "command " + cmd.ID
		}
		if seen[cmd.ID] {
			c.add(where + ": the id is used by another command")
		}
		seen[cmd.ID] = true
		c.command(where, cmd)
	}
	return c.problems
}

type checker struct {
	problems  Problems
	withPaths bool
}

func (c *checker) add(s string) { c.problems = append(c.problems, s) }

func (c *checker) id(what, v string) {
	if len(v) == 0 || len(v) > maxIDLen || !idPattern.MatchString(v) {
		c.add(what + " must be 1 to 40 characters: lower-case letters, digits and hyphens, starting with a letter (got " + strconv.Quote(clip(v)) + ")")
	}
}

func (c *checker) text(what, v string, limit int, required bool) {
	n := utf8.RuneCountInString(v)
	switch {
	case required && strings.TrimSpace(v) == "":
		c.add(what + " is empty")
	case n > limit:
		c.add(fmt.Sprintf("%s is longer than %d characters", what, limit))
	case strings.IndexFunc(v, unicode.IsControl) >= 0:
		c.add(what + " has a control character")
	}
}

func (c *checker) command(where string, cmd Command) {
	prefix := where + ": "
	c.id(prefix+"id", cmd.ID)
	c.text(prefix+"title", cmd.Title, MaxNameRunes, true)
	c.text(prefix+"description", cmd.Description, MaxTextRunes, false)
	switch cmd.Kind {
	case KindPrompt:
		if err := checkPromptPath(cmd.Prompt); err != nil && c.withPaths {
			c.add(prefix + err.Error())
		}
	case KindScript:
		c.add(prefix + `kind "script" is not in v1: only "prompt" commands are supported for now`)
	default:
		c.add(prefix + `kind must be "prompt" (got ` + strconv.Quote(clip(cmd.Kind)) + ")")
	}
	if cmd.Kind != KindPrompt && cmd.Prompt != "" && c.withPaths {
		c.add(prefix + "prompt belongs to prompt commands only")
	}
	if cmd.Effects != EffectsRead && cmd.Effects != EffectsWrite {
		c.add(prefix + `effects must be "read" or "write": say what the command may change, it is shown before anyone runs it`)
	}
	if len(cmd.Args) > MaxArgs {
		c.add(fmt.Sprintf("%smore than %d args", prefix, MaxArgs))
	}
	seen := map[string]bool{}
	for _, a := range cmd.Args {
		if seen[a.ID] {
			c.add(prefix + "arg " + a.ID + " is declared twice")
		}
		seen[a.ID] = true
		c.arg(prefix+"arg "+clip(a.ID), a)
	}
	if cmd.Output != nil {
		c.problems = append(c.problems, outputProblems(prefix+"output", *cmd.Output)...)
	}
}

func (c *checker) arg(where string, a Arg) {
	prefix := where + ": "
	c.id(prefix+"id", a.ID)
	c.text(prefix+"title", a.Title, MaxNameRunes, true)
	c.text(prefix+"description", a.Description, MaxTextRunes, false)
	if a.Type != ArgReference && len(a.Kinds) > 0 {
		c.add(prefix + "kinds belong to type \"reference\" only")
	}
	switch a.Type {
	case ArgString, ArgInteger, ArgBoolean:
		if len(a.Options) > 0 {
			c.add(prefix + "options belong to type \"choice\" only")
		}
	case ArgReference:
		c.reference(prefix, a)
	case ArgChoice:
		if len(a.Options) == 0 || len(a.Options) > MaxOptions {
			c.add(fmt.Sprintf("%sa choice needs 1 to %d options", prefix, MaxOptions))
		}
		for _, o := range a.Options {
			c.text(prefix+"option", o, MaxValueRunes, true)
		}
	default:
		c.add(prefix + "type must be string, integer, boolean, choice or reference (got " + strconv.Quote(clip(a.Type)) + ")")
		return
	}
	if a.Default != "" {
		c.text(prefix+"default", a.Default, MaxValueRunes, false)
		if err := CheckValue(a, a.Default); err != nil {
			c.add(prefix + "the default is not valid: " + err.Error())
		}
	}
	if a.Required && a.Default != "" {
		c.add(prefix + "a required arg has no use for a default: drop one")
	}
}

func (c *checker) reference(prefix string, a Arg) {
	if len(a.Options) > 0 {
		c.add(prefix + "options belong to type \"choice\" only")
	}
	if a.Default != "" {
		c.add(prefix + "a reference has no default: it names a pull request or an issue of the thread a command runs in")
	}
	seen := map[string]bool{}
	for _, k := range a.Kinds {
		switch {
		case k != RefPullRequest && k != RefIssue:
			c.add(prefix + `kinds must be "pull_request" and/or "issue" (got ` + strconv.Quote(clip(k)) + ")")
		case seen[k]:
			c.add(prefix + "kinds lists " + k + " twice")
		}
		seen[k] = true
	}
}

// Takes says whether a reference argument takes an item of kind: one of its kinds, or any when it lists none. An item typed as
// `owner/repo#12` (references.KindEither) may be either, so it passes.
func Takes(a Arg, kind string) bool {
	return len(a.Kinds) == 0 || kind == references.KindEither || slices.Contains(a.Kinds, kind)
}

// CheckValue checks one argument value against its declaration (the hub runs it on every invocation).
func CheckValue(a Arg, v string) error {
	if utf8.RuneCountInString(v) > MaxValueRunes {
		return fmt.Errorf("longer than %d characters", MaxValueRunes)
	}
	if strings.IndexFunc(v, func(r rune) bool { return r != '\n' && unicode.IsControl(r) }) >= 0 {
		return fmt.Errorf("has a control character")
	}
	switch a.Type {
	case ArgInteger:
		if _, err := strconv.ParseInt(v, 10, 64); err != nil {
			return fmt.Errorf("%q is not an integer", clip(v))
		}
	case ArgBoolean:
		if v != "true" && v != "false" {
			return fmt.Errorf(`%q is not "true" or "false"`, clip(v))
		}
	case ArgChoice:
		if !slices.Contains(a.Options, v) {
			return fmt.Errorf("%q is not one of: %s", clip(v), strings.Join(a.Options, ", "))
		}
	case ArgReference:
		t, ok := references.ParseTyped(v)
		if !ok {
			return fmt.Errorf("%q is no pull request or issue: write owner/repo#12, #12 or its URL", clip(v))
		}
		if !Takes(a, t.Kind) {
			return fmt.Errorf("%s is %s, and this argument takes %s", t.Label(), KindWords(t.Kind), KindsWords(a.Kinds))
		}
	}
	return nil
}

// KindWords is a kind of item in words: "a pull request", "an issue".
func KindWords(kind string) string {
	if kind == RefPullRequest {
		return "a pull request"
	}
	return "an issue"
}

// KindsWords is what a reference argument takes, in words: "a pull request or an issue".
func KindsWords(kinds []string) string {
	if len(kinds) == 0 {
		kinds = []string{RefPullRequest, RefIssue}
	}
	words := make([]string, len(kinds))
	for i, k := range kinds {
		words[i] = KindWords(k)
	}
	return strings.Join(words, " or ")
}

func checkPromptPath(p string) error {
	switch {
	case p == "":
		return fmt.Errorf(`a prompt command needs prompt = "prompts/<id>.md"`)
	case len(p) > maxPromptBytes:
		return fmt.Errorf("prompt path is too long")
	case !fs.ValidPath(p) || path.Clean(p) != p || path.IsAbs(p) || p == ".":
		return fmt.Errorf("prompt must be a plain relative path inside the extension (no .., no leading /): %q", clip(p))
	case path.Ext(p) != ".md":
		return fmt.Errorf("prompt must be a Markdown file (.md): %q", clip(p))
	}
	return nil
}

// CheckFiles verifies that every prompt file exists in the extension (a regular file, not a link) and is not empty.
// Only the CLI calls it: the hub never sees the files.
func CheckFiles(fsys fs.FS, m Manifest) error {
	var problems Problems
	for _, cmd := range m.Commands {
		if cmd.Kind != KindPrompt {
			continue
		}
		info, err := fs.Lstat(fsys, cmd.Prompt)
		switch {
		case err != nil:
			problems = append(problems, "command "+cmd.ID+": the prompt file "+cmd.Prompt+" doesn't exist")
		case !info.Mode().IsRegular():
			problems = append(problems, "command "+cmd.ID+": "+cmd.Prompt+" must be a regular file (links are not followed)")
		case info.Size() == 0:
			problems = append(problems, "command "+cmd.ID+": the prompt file "+cmd.Prompt+" is empty")
		}
	}
	if len(problems) > 0 {
		return problems
	}
	return nil
}

// Load reads hub-extension.toml from fsys, parses it and checks its prompt files.
func Load(fsys fs.FS) (Manifest, error) {
	data, err := fs.ReadFile(fsys, ManifestFile)
	if err != nil {
		return Manifest{}, fmt.Errorf("no %s in that folder: an extension is a folder with a manifest at its root", ManifestFile)
	}
	m, err := Parse(data)
	if err != nil {
		return Manifest{}, err
	}
	if err := CheckFiles(fsys, m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func clip(s string) string {
	if utf8.RuneCountInString(s) <= 40 {
		return s
	}
	return string([]rune(s)[:40]) + "…"
}

// MaxPromptFileBytes bounds the prompt file a runner reads.
const MaxPromptFileBytes = 64 << 10

// ReadPrompt reads the text of a prompt command from the extension's folder (the daemon's end of ADR-0038: the prompt is read
// and rendered on the machine, never sent to the hub). The manifest is parsed again, so a folder that changed since it was linked
// is read as it is now. The errors are short sentences without a path: they may reach the thread as a reason.
func ReadPrompt(fsys fs.FS, commandID string) (string, error) {
	raw, err := fs.ReadFile(fsys, ManifestFile)
	if err != nil {
		return "", fmt.Errorf("the linked folder has no %s any more: link it again (hub extension link)", ManifestFile)
	}
	m, err := Parse(raw)
	if err != nil {
		return "", fmt.Errorf("the linked folder's manifest isn't valid any more: %s", firstProblem(err))
	}
	for _, c := range m.Commands {
		if c.ID != commandID {
			continue
		}
		if c.Kind != KindPrompt {
			return "", fmt.Errorf("the command %s isn't a prompt command", commandID)
		}
		info, err := fs.Lstat(fsys, c.Prompt)
		if err != nil || !info.Mode().IsRegular() || info.Size() == 0 {
			return "", fmt.Errorf("the prompt file of %s is missing, empty or not a regular file", commandID)
		}
		data, err := fs.ReadFile(fsys, c.Prompt)
		switch {
		case err != nil:
			return "", fmt.Errorf("the prompt file of %s can't be read", commandID)
		case len(data) > MaxPromptFileBytes:
			return "", fmt.Errorf("the prompt file of %s is over %d KiB", commandID, MaxPromptFileBytes>>10)
		case !utf8.Valid(data):
			return "", fmt.Errorf("the prompt file of %s isn't UTF-8 text", commandID)
		}
		return string(data), nil
	}
	return "", fmt.Errorf("the linked folder has no command %s any more: link it again (hub extension link)", commandID)
}

func firstProblem(err error) string {
	var p Problems
	if errors.As(err, &p) && len(p) > 0 {
		return p[0]
	}
	return clip(err.Error())
}

// RenderPrompt fills a prompt's placeholders, `{{name}}`, from vars, in one pass (a value that holds a placeholder is not filled
// again). A placeholder nobody gave a value stays as written, so a missing optional argument shows. The arguments of a command
// are `{{arg.<id>}}`; the context is `{{thread}}`, `{{invoker}}` and `{{command}}`.
func RenderPrompt(text string, vars map[string]string) string {
	pairs := make([]string, 0, 2*len(vars))
	for k, v := range vars {
		pairs = append(pairs, "{{"+k+"}}", v)
	}
	return strings.NewReplacer(pairs...).Replace(text)
}
