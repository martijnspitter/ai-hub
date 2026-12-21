// What the formatting commands do to Markdown text (ADR-0040 decision 5): the textarea implementation inserts the syntax
// itself, and so does everything else that works on a string and a selection. Pure and tested (`__tests__/format.test.ts`);
// the rich editor has its own commands on the document, with the same names.

/** A formatting command: the same function a toolbar button, a shortcut and an action run. */
export type FormatKind =
	| "bold"
	| "italic"
	| "code"
	| "strike"
	| "link"
	| "bulletList"
	| "orderedList"
	| "quote"
	| "codeBlock";

/** A text and the selection in it (offsets, `start <= end`). */
export interface TextState {
	readonly value: string;
	readonly start: number;
	readonly end: number;
}

const marks: Partial<Record<FormatKind, string>> = {
	bold: "**",
	italic: "*",
	code: "`",
	strike: "~~",
};

const fenceLine = /^ {0,3}(`{3,}|~{3,})/;

const lineStart = (value: string, at: number) => value.lastIndexOf("\n", at - 1) + 1;
const lineEnd = (value: string, at: number) => {
	const end = value.indexOf("\n", at);
	return end === -1 ? value.length : end;
};

function replaceRange(
	state: TextState,
	from: number,
	to: number,
	text: string,
	caret: number,
): TextState {
	return {
		value: state.value.slice(0, from) + text + state.value.slice(to),
		start: caret,
		end: caret,
	};
}

/** Wraps the selection in `mark`, or takes the mark off if the selection already has it (inside it or around it). */
function toggleMark(state: TextState, mark: string): TextState {
	const { value, start, end } = state;
	const selected = value.slice(start, end);
	if (selected.length >= mark.length * 2 && selected.startsWith(mark) && selected.endsWith(mark)) {
		const inner = selected.slice(mark.length, selected.length - mark.length);
		return {
			value: value.slice(0, start) + inner + value.slice(end),
			start,
			end: start + inner.length,
		};
	}
	if (
		value.slice(start - mark.length, start) === mark &&
		value.slice(end, end + mark.length) === mark
	) {
		return {
			value: value.slice(0, start - mark.length) + selected + value.slice(end + mark.length),
			start: start - mark.length,
			end: end - mark.length,
		};
	}
	return {
		value: `${value.slice(0, start)}${mark}${selected}${mark}${value.slice(end)}`,
		start: start + mark.length,
		end: end + mark.length,
	};
}

/** The lines the selection touches, as offsets: the first line's start and the last line's end. */
function selectedLines(state: TextState) {
	const from = lineStart(state.value, state.start);
	// A selection that ends right after a line break ends on the line before it.
	const last =
		state.end > state.start && state.value.charAt(state.end - 1) === "\n"
			? state.end - 1
			: state.end;
	return { from, to: lineEnd(state.value, last) };
}

const bullet = /^(?:[-*+] (?:\[[ xX]\] )?)/;
const numbered = /^\d{1,9}[.)] /;

function prefixLines(state: TextState, kind: "bulletList" | "orderedList" | "quote"): TextState {
	const { from, to } = selectedLines(state);
	const lines = state.value.slice(from, to).split("\n");
	const has = (line: string) =>
		kind === "quote"
			? line.startsWith("> ")
			: kind === "bulletList"
				? bullet.test(line)
				: numbered.test(line);
	const strip = (line: string) =>
		line.replace(kind === "quote" ? /^> / : kind === "bulletList" ? bullet : numbered, "");
	const nonEmpty = lines.filter((line) => line.trim() !== "");
	const remove = nonEmpty.length > 0 && nonEmpty.every(has);
	let n = 0;
	const changed = lines.map((line) => {
		if (remove) return strip(line);
		if (line.trim() === "" && lines.length > 1) return line;
		const marker = kind === "quote" ? "> " : kind === "bulletList" ? "- " : `${++n}. `;
		// A line that is already another list item changes kind instead of nesting.
		return marker + (kind === "quote" ? line : line.replace(bullet, "").replace(numbered, ""));
	});
	const text = changed.join("\n");
	const value = state.value.slice(0, from) + text + state.value.slice(to);
	// The selection stays on the same text where it can; an empty one goes to the end of its line.
	return state.start === state.end
		? { value, start: from + text.length, end: from + text.length }
		: { value, start: from, end: from + text.length };
}

function codeBlock(state: TextState): TextState {
	const { value, start, end } = state;
	const selected = value.slice(start, end);
	const before = start === 0 || value.charAt(start - 1) === "\n" ? "" : "\n";
	const after = end === value.length || value.charAt(end) === "\n" ? "" : "\n";
	const fence = "```";
	if (selected === "") {
		const text = `${before}${fence}\n\n${fence}${after}`;
		const caret = start + before.length + fence.length + 1;
		return replaceRange(state, start, end, text, caret);
	}
	const text = `${before}${fence}\n${selected}\n${fence}${after}`;
	return {
		value: value.slice(0, start) + text + value.slice(end),
		start: start + before.length + fence.length + 1,
		end: start + before.length + fence.length + 1 + selected.length,
	};
}

function link(state: TextState): TextState {
	const { value, start, end } = state;
	const selected = value.slice(start, end);
	if (/^https?:\/\/\S+$/.test(selected)) {
		// An address selected: it is the target, and the text is for the person to type.
		return replaceRange(state, start, end, `[](${selected})`, start + 1);
	}
	const text = `[${selected}]()`;
	// With text selected the address is next; with nothing selected the text is.
	return replaceRange(
		state,
		start,
		end,
		text,
		selected === "" ? start + 1 : start + text.length - 1,
	);
}

/** Applies a formatting command to a text and its selection. */
export function applyFormat(kind: FormatKind, state: TextState): TextState {
	const mark = marks[kind];
	if (mark !== undefined) return toggleMark(state, mark);
	switch (kind) {
		case "link":
			return link(state);
		case "codeBlock":
			return codeBlock(state);
		case "bulletList":
		case "orderedList":
		case "quote":
			return prefixLines(state, kind);
		default:
			return state;
	}
}

/** Whether the caret is inside a fenced block that is not closed before it (the fence line it is on counts). */
export function inOpenFence(value: string, caret: number): boolean {
	let open: { char: string; length: number } | null = null;
	for (const line of value.slice(0, caret).split("\n")) {
		const match = fenceLine.exec(line);
		const marker = match?.[1];
		if (!marker) continue;
		if (open === null) {
			open = { char: marker.charAt(0), length: marker.length };
		} else if (
			marker.charAt(0) === open.char &&
			marker.length >= open.length &&
			line.trim() === marker
		) {
			open = null;
		}
	}
	return open !== null;
}

const listItem = /^(\s*)(?:([-*+])|(\d{1,9})([.)]))( \[[ xX]\])? /;

/**
 * `⇧↵`: continue the block. In a list a new item (an empty item ends the list), in a quote a new quoted line, in an open
 * fence it leaves the block; elsewhere a new line.
 */
export function continueBlock(state: TextState): TextState {
	const { value, start, end } = state;
	if (inOpenFence(value, start)) {
		const text = "\n```\n";
		return replaceRange(state, start, end, text, start + text.length);
	}
	const from = lineStart(value, start);
	const line = value.slice(from, start);
	const item = listItem.exec(line);
	const quote = /^(\s*(?:> ?)+)/.exec(line);
	if (item) {
		const [whole, indent = "", dash, digits, delimiter, task] = item;
		if (line.slice(whole.length).trim() === "" && lineEnd(value, start) === start) {
			// An empty item: the list ends here.
			return replaceRange(state, from, end, "", from);
		}
		const marker = dash ?? `${Number(digits) + 1}${delimiter}`;
		const text = `\n${indent}${marker}${task ? " [ ]" : ""} `;
		return replaceRange(state, start, end, text, start + text.length);
	}
	if (quote?.[1]) {
		if (line.slice(quote[1].length).trim() === "") {
			return replaceRange(state, from, end, "", from);
		}
		const text = `\n${quote[1].endsWith(" ") ? quote[1] : `${quote[1]} `}`;
		return replaceRange(state, start, end, text, start + text.length);
	}
	return replaceRange(state, start, end, "\n", start + 1);
}

/** What the suggestions read: the text of the caret's line up to the caret, and whether it is the first line (`/` commands). */
export function caretText(value: string, caret: number): { text: string; atStart: boolean } {
	const from = lineStart(value, caret);
	return { text: value.slice(from, caret), atStart: from === 0 };
}

/** Replaces the `length` characters before the caret (a mention being completed) with `text`; the caret goes after it. */
export function replaceBeforeCaret(state: TextState, length: number, text: string): TextState {
	const from = Math.max(0, state.start - length);
	return replaceRange(state, from, state.end, text, from + text.length);
}
