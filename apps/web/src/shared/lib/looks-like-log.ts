// Whether pasted text is a log or a stack trace, so the editor pastes it as a fenced code block (ADR-0040 decision 4,
// rule 3). Pure: the editor passes what the clipboard holds, the table test in `__tests__/looks-like-log.test.ts`
// is the specification.

/** What the clipboard holds that matters: the plain text, and the HTML flavour if there is one. */
export interface PastedContent {
	readonly text: string;
	readonly html?: string | undefined;
}

const MIN_LINES = 4;
const MIN_SHARE = 0.6;

const time = String.raw`\d{1,2}:\d{2}(?::\d{2})?`;
const timestamp = new RegExp(
	String.raw`^\s*\[?(?:\d{4}-\d{2}-\d{2}[T ]${time}|${time}|[A-Z][a-z]{2}\s+\d{1,2}\s+${time})`,
);
const level = /^\s*\[?(?:INFO|WARN|WARNING|ERROR|FATAL|DEBUG|TRACE|PANIC)\b|^\s*level=\S+/;
const frame =
	/^\s+at\s+\S+.*\(.+:\d+:\d+\)\s*$|^\s+at\s+\S+:\d+:\d+\s*$|^\s*File ".+", line \d+|^goroutine \d+ \[|^Traceback \(most recent call last\):/;
// A Go frame is two lines: the call, then its file and offset on a tab-indented line. Both count.
const goFile = /^\t\S+\.\w+:\d+(?:\s+\+0x[0-9a-f]+)?\s*$/;
const pair = /(?:^|\s)[A-Za-z_][\w.-]*=\S*/g;
const fence = /^ {0,3}(?:`{3,}|~{3,})/m;
// Elements a rendered page has and a terminal or an editor does not: copying them is rich text, not a log.
const structure = /<(?:p|h[1-6]|ul|ol|li|table|blockquote|a)[\s>/]/i;

function isLogLine(line: string): boolean {
	return (
		timestamp.test(line) ||
		level.test(line) ||
		frame.test(line) ||
		(line.match(pair)?.length ?? 0) >= 3
	);
}

/** Log-looking: at least four non-empty lines, 60% of them log lines, no fence of its own, no structured HTML. */
export function looksLikeLog({ text, html }: PastedContent): boolean {
	if (html !== undefined && structure.test(html)) {
		return false;
	}
	if (fence.test(text)) {
		return false;
	}
	const lines = text.split(/\r?\n/).filter((line) => line.trim() !== "");
	if (lines.length < MIN_LINES) {
		return false;
	}
	const matching = lines.filter(
		(line, index) => isLogLine(line) || goFile.test(line) || goFile.test(lines[index + 1] ?? ""),
	);
	return matching.length / lines.length >= MIN_SHARE;
}
