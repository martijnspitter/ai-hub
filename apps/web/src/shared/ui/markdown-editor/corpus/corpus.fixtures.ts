// The corpus of ADR-0040 decision 3: every construct the message renderer shows, and every case the escape rules name.
// Each case is a Markdown source and what must hold when it goes through the editor (`corpus.test.ts`):
//   G1 the renderer reads what the editor writes as it read the source (mdast, positions stripped);
//   G2 writing what was written changes nothing (idempotent);
//   G3 `verbatim`: the editor writes the source byte for byte;
//   G4 `noBackslash`: the editor writes no backslash (the secret guard and `hub read` see what was typed).
// Fake credentials only (ADR-0012): the shapes of the secret guard's rules, in values that are not and never were real.

export interface CorpusCase {
	readonly name: string;
	readonly markdown: string;
	/** G3: the output equals the source. */
	readonly verbatim?: boolean;
	/** G4: the output has no backslash although the source has none. */
	readonly noBackslash?: boolean;
	/** A documented normalisation: what the editor writes instead of the source (stable, same meaning). */
	readonly writes?: string;
	/** The source has a node the editor turns into text (raw HTML, an image): G1 compares what the renderer shows of it, as text. */
	readonly becomesText?: readonly ("html" | "image")[];
}

const fence = "```";

// Built from pieces, not written out: the secret guard reads the diff of this very file (ADR-0012), these have the shapes of
// its rules (`hubt_` and 43 more characters, `ghp_` and 36), and none of them is or was a credential.
const fakeHubToken = `hubt_${"Ab3dE5gH7j".repeat(4)}K9m`;
const fakeGithubToken = `ghp_${"AbCd".repeat(9)}`;

const verbatim = (name: string, markdown: string): CorpusCase => ({
	name,
	markdown,
	verbatim: true,
	noBackslash: !markdown.includes("\\"),
});

/** Constructs the renderer shows. */
const constructs: CorpusCase[] = [
	verbatim("a paragraph", "Hello, world."),
	verbatim("two paragraphs", "First paragraph.\n\nSecond paragraph."),
	verbatim("a soft line break inside a paragraph", "A line that was wrapped\nby whoever wrote it."),
	{ name: "a hard break", markdown: "one  \ntwo", writes: "one\\\ntwo" },
	{ name: "a hard break written as a backslash", markdown: "one\\\ntwo", writes: "one\\\ntwo" },
	verbatim("headings", "# One\n\n## Two\n\n### Three\n\nText"),
	verbatim("strong, both markers", "**bold** and __also bold__"),
	verbatim("emphasis, both markers", "*em* and _also em_"),
	verbatim("strong and emphasis together", "***both***"),
	verbatim("inline code", "use `snake_case_name` and `a * b` here"),
	verbatim("strikethrough", "~~gone~~ and kept"),
	verbatim("a link", "see [the docs](https://example.com/docs_v2?a=1&b=2) now"),
	verbatim("a link with a title", '[a](https://example.com "A title")'),
	verbatim("a quote", "> quoted\n> over two lines"),
	verbatim("a nested quote", "> outer\n>\n> > inner"),
	verbatim("a bullet list, dash", "- one\n- two\n- three"),
	verbatim("a bullet list, star", "* one\n* two"),
	verbatim("a numbered list", "1. one\n2. two\n3. three"),
	verbatim("a numbered list with a paren", "1) one\n2) two"),
	verbatim("a nested list", "- one\n  - nested\n  - nested too\n- two"),
	verbatim("a loose list", "- one\n\n- two\n\n- three"),
	verbatim("a task list", "- [ ] open\n- [x] done"),
	verbatim("a thematic break", "above\n\n---\n\nbelow"),
	verbatim("a fence with a language", `${fence}go\nfunc main() {}\n${fence}`),
	verbatim("a fence without a language", `${fence}\nplain  text\n  indented\n${fence}`),
	verbatim("a fence with an info string", `${fence}js title="a_b.js"\nlet a_b = 1;\n${fence}`),
	verbatim("a fence with a longer fence inside", `\`\`\`\`md\n${fence}js\nx\n${fence}\n\`\`\`\``),
	verbatim("a fence that keeps blank lines and trailing spaces", `${fence}\na\n\n\nb  \n${fence}`),
	verbatim(
		"a mermaid fence, byte for byte",
		`${fence}mermaid\nflowchart LR\n  A_1["Hub"] --> B_2{{"Runner"}}\n  B_2 -->|"a_b"| C[(DB)]\n${fence}`,
	),
	verbatim(
		"a vega-lite fence, byte for byte",
		`${fence}vega-lite\n{"mark": "bar", "data": {"values": [{"a_b": 1, "c": 2}]}, "encoding": {"x": {"field": "a_b"}}}\n${fence}`,
	),
	verbatim("a table", "| a | b |\n| --- | --- |\n| 1 | 2 |"),
	{
		name: "a table typed without spaces",
		markdown: "|a|b|\n|---|---|\n|1|2|",
		writes: "| a | b |\n| --- | --- |\n| 1 | 2 |",
	},
	{
		name: "a table with a one-dash delimiter row",
		markdown: "| a | b |\n|-|-|\n| 1 | 2 |",
		writes: "| a | b |\n| --- | --- |\n| 1 | 2 |",
	},
	{
		name: "a table with alignment",
		markdown: "| a | b | c |\n|:--|:-:|--:|\n| 1 | 2 | 3 |",
		writes: "| a | b | c |\n| :--- | :---: | ---: |\n| 1 | 2 | 3 |",
	},
	verbatim("a table cell with a pipe", "| a | b |\n| --- | --- |\n| x \\| y | 2 |"),
	verbatim("a footnote", "text[^1]\n\n[^1]: the note"),
];

/** Words that must come out as they went in: no backslash inside a word (rule 1), and nothing escaped that needs no escape (rule 2). */
const words: CorpusCase[] = [
	verbatim("a hub token (fake)", `token ${fakeHubToken} here`),
	verbatim("a hub token with underscores in it (fake)", "hubt_abc123_def456 and hubt_a_b_c"),
	verbatim("a GitHub token (fake)", `${fakeGithubToken} in the log`),
	verbatim("a GitHub-shaped token with underscores (fake)", "ghp_AbCd_efGh1234"),
	verbatim("a hub-shaped token on its own line", `hubt_${"0".repeat(43)}`),
	verbatim("snake_case and SCREAMING_SNAKE", "set the HUB_SESSION_LABEL and a snake_case_word"),
	verbatim("a path with underscores", "src/a_b/c_d.go:12 and ./internal/my_pkg/file_test.go"),
	verbatim("an issue reference", "see #812 and ENG-1234 and acme/web-app#812 for more"),
	verbatim("a reference at the start of a line", "#812 is the one"),
	verbatim("mentions", "@anna and @anna/agent and @bob_the_builder, please look"),
	verbatim("a bare URL with underscores and a query", "open https://x.y/a_b_c?q=1&r=2 today"),
	verbatim("a bare URL at the end of a sentence", "go to https://example.com/a_b."),
	verbatim("a bare www address", "visit www.example.com/a_b now"),
	verbatim("a bare email", "write to me@example.org please"),
	{
		name: "an autolink in brackets is written as typed in text",
		markdown: "<https://example.com/a_b>",
		writes: "https://example.com/a_b",
	},
	verbatim("a trailing underscore", "a trailing_"),
	verbatim("a leading underscore name inside code", "`_private_name`"),
	verbatim("an ampersand in prose", "Q&A and R&D and a && b"),
	verbatim("a lone star between spaces", "2 * 3 = 6"),
	verbatim("a lone star in a word", "a*b }"),
	verbatim("a lone tilde", "about ~5 minutes"),
	verbatim("a lone backtick", "it's a ` mark"),
	verbatim("brackets that are not a link", "[x] done and [ ] not and [WIP] title"),
	verbatim("a less-than that starts no tag", "if a<b then 2 < 3"),
	verbatim("a greater-than and an arrow", "a -> b => c >= d"),
	verbatim("a hash that is no heading", "issue #5 and C# and #hashtag"),
	verbatim("dashes and plus signs in prose", "a - b + c -- d"),
	verbatim("a number with a dot inside a sentence", "version 1.2.3 and 3. not a list"),
	verbatim("a percent, dollar and quote", '100% of $5 is "five"'),
	verbatim("non-ASCII text", "héllo wörld, 日本語のテキスト and 🙂"),
	verbatim("CJK next to emphasis", "**強調**です and *斜体*です"),
];

/** Text the editor must escape: what it writes is not the source, and the renderer shows the same either way. */
const escapes: CorpusCase[] = [
	{
		name: "raw HTML is text",
		markdown: "use <T> generics",
		writes: "use \\<T> generics",
		becomesText: ["html"],
	},
	{
		name: "a raw HTML element",
		markdown: "<b>x</b>",
		writes: "\\<b>x\\</b>",
		becomesText: ["html"],
	},
	{
		name: "a pasted image is text",
		markdown: "![alt](https://example.com/a.png)",
		writes: "!\\[alt](https://example.com/a.png)",
		becomesText: ["image"],
	},
	{ name: "an escaped star stays escaped", markdown: "\\*not emphasis\\*", verbatim: true },
	{
		name: "an escaped underscore pair stays escaped",
		markdown: "\\_not emphasis\\_",
		verbatim: true,
	},
	{ name: "an escaped hash stays escaped", markdown: "\\# not a heading", verbatim: true },
	{ name: "an escaped list marker stays escaped", markdown: "1\\. not a list", verbatim: true },
	{ name: "an escaped bracket pair stays escaped", markdown: "\\[a](b)", writes: "\\[a](b)" },
	{
		name: "an escaped character reference stays escaped",
		markdown: "\\&amp; stays",
		verbatim: true,
	},
	{
		name: "a character reference is read, then written plain",
		markdown: "fish &amp; chips",
		writes: "fish & chips",
	},
	{ name: "a literal backslash in a path", markdown: "C:\\\\Users\\\\a", writes: "C:\\Users\\a" },
];

/** Block shapes that look like Markdown only at the start of a line. */
const blockStarts: CorpusCase[] = [
	{ name: "text that looks like a heading", markdown: "\\# 812 is not a heading", verbatim: true },
	{ name: "text that looks like a list", markdown: "\\- a dash, then text", verbatim: true },
	{ name: "text that looks like a numbered list", markdown: "2026\\. was a year", verbatim: true },
	{ name: "text that looks like a quote", markdown: "\\> not a quote", verbatim: true },
	{
		name: "text that looks like a fence",
		markdown: "\\`\\`\\`not a fence",
		writes: "\\```not a fence",
	},
];

/** Long and plain-looking: a pasted log, as the paste rule makes it, and as a person would fence it. */
const logs: CorpusCase[] = [
	verbatim(
		"a log in a fence",
		`${fence}\n2026-12-20T10:21:03Z INFO hub-server starting addr=:8080\n2026-12-20T10:21:04Z WARN slow_query took=1.2s query="select * from a_b"\n2026-12-20T10:21:05Z ERROR runner_lost id=run_abc123_def456\n    at pkg/runner.go:44 +0x1d\n${fence}`,
	),
	verbatim(
		"a stack trace in a fence",
		`${fence}\nTraceback (most recent call last):\n  File "x.py", line 3, in <module>\n    foo_bar()\nValueError: a * b\n${fence}`,
	),
];

/** What a message from an agent usually is: a heredoc of everything above. */
const documents: CorpusCase[] = [
	verbatim(
		"a status update",
		[
			"## Status (#812)",
			"",
			"Done: the `hub_read` command now prints `ENG-1234` links as typed.",
			"",
			"- [x] parse the _fixtures_",
			"- [ ] write the **docs**",
			"  - see [the plan](https://example.com/plan_v2)",
			"",
			"> note from @anna/agent: keep `snake_case_names`",
			"",
			`${fence}go`,
			"if a_b < c_d { return }",
			fence,
			"",
			"| name | state |",
			"| --- | --- |",
			"| hubt_name_a | ok |",
			"",
			"Thanks! Q&A at 3 * 4 o'clock.",
		].join("\n"),
	),
];

export const corpus: readonly CorpusCase[] = [
	...constructs,
	...words,
	...escapes,
	...blockStarts,
	...logs,
	...documents,
];
