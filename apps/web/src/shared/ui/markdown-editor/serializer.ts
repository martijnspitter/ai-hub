// How the editor writes Markdown (ADR-0040 decision 3): `remark-stringify` through our `text`, `link` and `table`
// handlers and a narrowed `unsafe` list. The rules, each pinned by the corpus (`__tests__/corpus.fixtures.ts`):
//
//  1. Never a backslash inside a word: tokens, snake_case, paths, `hubt_…`, `ENG-1234`, `acme/web-app#812` come out as
//     they went in.
//  2. Escape a character only if leaving it alone changes what the renderer shows. When in doubt the engine's escape stays:
//     fewer escapes, never wrong, and the parity test is the judge.
//  3. Autolinks are written as typed.
//  4. Fences are kept verbatim (the default `code` handler, plus the info string, see `schema.ts`).
//  5. Stable: writing what was just written and reading it back gives the same text.
//  6. Table delimiter rows are `|---|---|`.
import type { Parents } from "mdast";
import {
	defaultHandlers,
	type Handle,
	type Info,
	type State,
	type Options as StringifyOptions,
	type Unsafe,
} from "mdast-util-to-markdown";
import { parseMarkdown } from "@/shared/lib/markdown-pipeline";

type Parent = Parents | undefined;

export type { Handle };

const delimiterChars = new Set(["*", "_", "~", "`"]);
const whitespace = /^[\s\u00a0]$/u;
const punctuation = /^[\p{P}\p{S}]$/u;

const isSpace = (char: string) => char === "" || whitespace.test(char);
const isPunctuation = (char: string) => punctuation.test(char);

/** The node types whose output contains the delimiter characters of a mark, so they may pair with a lone one in the text. */
const producers: Record<string, readonly string[]> = {
	"*": ["emphasis", "strong"],
	_: ["emphasis", "strong"],
	"~": ["delete"],
	"`": ["inlineCode"],
};

interface Neighbours {
	readonly before: string;
	readonly after: string;
}

/** The runs of one delimiter character in a text, with what CommonMark says each can do. */
function delimiterRuns(value: string, around: Neighbours) {
	const runs: { start: number; end: number; char: string; canOpen: boolean; canClose: boolean }[] =
		[];
	for (let start = 0; start < value.length; ) {
		const char = value.charAt(start);
		if (!delimiterChars.has(char)) {
			start++;
			continue;
		}
		let end = start;
		while (value.charAt(end) === char) end++;
		const previous = start === 0 ? around.before : value.charAt(start - 1);
		const next = end === value.length ? around.after : value.charAt(end);
		const leftFlanking =
			!isSpace(next) && (!isPunctuation(next) || isSpace(previous) || isPunctuation(previous));
		const rightFlanking =
			!isSpace(previous) && (!isPunctuation(previous) || isSpace(next) || isPunctuation(next));
		const underscore = char === "_";
		runs.push({
			start,
			end,
			char,
			canOpen: underscore
				? leftFlanking && (!rightFlanking || isPunctuation(previous))
				: leftFlanking,
			canClose: underscore
				? rightFlanking && (!leftFlanking || isPunctuation(next))
				: rightFlanking,
		});
		start = end;
	}
	return runs;
}

interface Phrasing {
	readonly type: string;
	readonly value?: string;
	readonly children?: readonly Phrasing[];
}

interface Run {
	readonly char: string;
	readonly start: number;
	readonly end: number;
	readonly canOpen: boolean;
	readonly canClose: boolean;
}

/** The text nodes of what a parent holds, in order (not code, nor what is inside a link: emphasis cannot cross its brackets). */
function siblings(parent: Parent) {
	const nodes = (parent as { children?: readonly Phrasing[] } | undefined)?.children ?? [];
	const types = new Set(nodes.filter((node) => node.type !== "text").map((node) => node.type));
	return { nodes, types };
}

/**
 * The indexes of the delimiter characters (`*`, `_`, `~`, a backtick) that must be escaped: those that can open or close
 * emphasis, strong, strikethrough or code and have a partner in the same block that can close or open. A run between spaces, a
 * `_` inside a word, or the only one of its kind is text, and stays as typed (rule 1 and 2).
 */
function escapedDelimiters(
	value: string,
	node: Phrasing | undefined,
	parent: Parent,
	around: Neighbours,
) {
	const escaped = new Set<number>();
	const mine = delimiterRuns(value, around);
	if (mine.length === 0) return escaped;
	const { nodes, types } = siblings(parent);
	// Every run of the block in order, mine with their true neighbours. A run at the edge of another text sits next to
	// something we have not written yet (a mark's delimiter): it may open and close.
	const all: { run: Run; mine: boolean }[] = [];
	for (const sibling of nodes) {
		if (sibling === node) {
			for (const run of mine) all.push({ run, mine: true });
		} else if (sibling.type === "text") {
			const text = sibling.value ?? "";
			for (const run of delimiterRuns(text, { before: "", after: "" })) {
				const edge = run.start === 0 || run.end === text.length;
				all.push({ run: edge ? { ...run, canOpen: true, canClose: true } : run, mine: false });
			}
		}
	}
	if (!all.some((entry) => entry.mine)) {
		// The node is not among its parent's children (a handler called on a copy): every run is a candidate.
		for (const run of mine) all.push({ run, mine: true });
	}
	all.forEach((entry, index) => {
		if (!entry.mine) return;
		const { run } = entry;
		const joinsNeighbour =
			(around.before === run.char && run.start === 0) ||
			(around.after === run.char && run.end === value.length);
		const marked = (producers[run.char] ?? []).some((type) => types.has(type));
		const opensWithPartner =
			run.canOpen && all.slice(index + 1).some((o) => o.run.char === run.char && o.run.canClose);
		const closesWithPartner =
			run.canClose && all.slice(0, index).some((o) => o.run.char === run.char && o.run.canOpen);
		// A backtick has no flanking rules: any run of them may open a code span.
		const backtick =
			run.char === "`" && (all.filter((other) => other.run.char === "`").length > 1 || marked);
		if (
			joinsNeighbour ||
			(marked && (run.canOpen || run.canClose)) ||
			opensWithPartner ||
			closesWithPartner ||
			backtick
		) {
			for (let i = run.start; i < run.end; i++) escaped.add(i);
		}
	});
	return escaped;
}

/** The engine's own list, kept the first time a handler of ours sees a state: every narrowing starts from it, never from a narrowed one. */
const engineUnsafe = new WeakMap<State, readonly Unsafe[]>();

function withNarrowed<T>(state: State, flags: Flags, run: () => T): T {
	const saved = state.unsafe;
	if (!engineUnsafe.has(state)) engineUnsafe.set(state, saved);
	state.unsafe = narrow(engineUnsafe.get(state) ?? saved, flags);
	try {
		return run();
	} finally {
		state.unsafe = saved;
	}
}

/**
 * The text after a piece, as the patterns see it. `safe` doubles a backslash it finds in that context and writes it
 * again for the next piece, so only the first character is passed as it is (it is the one the piece's own last
 * backslash looks at); the rest has no backslash.
 */
const lookahead = (rest: string) => rest.charAt(0) + rest.slice(1).replaceAll("\\", "\u0001");

/** `safe` for a text whose delimiter characters are decided above: split around them so each piece sees its true neighbours. */
function safeText(
	state: State,
	value: string,
	node: Phrasing,
	parent: Parent,
	info: Info,
	flags: Flags,
) {
	const escaped = escapedDelimiters(value, node, parent, {
		before: info.before,
		after: info.after,
	});
	return withNarrowed(state, flags, () => {
		let out = "";
		let from = 0;
		const flush = (to: number) => {
			if (to > from) {
				out += state.safe(value.slice(from, to), {
					...info,
					// The rest of the text on both sides, not one character: a pattern such as `[` before `](` looks ahead.
					before: info.before + value.slice(0, from),
					after: lookahead(value.slice(to) + info.after),
				});
			}
		};
		for (let i = 0; i < value.length; i++) {
			if (escaped.has(i)) {
				flush(i);
				out += `\\${value.charAt(i)}`;
				from = i + 1;
			}
		}
		flush(value.length);
		return out;
	});
}

// What a character reference looks like: `&amp;`, `&#38;`, `&#x26;`. A lone `&` (`Q&A`, `a && b`) is text.
const characterReference = "(?:#\\d{1,7};|#[xX][\\da-fA-F]{1,6};|[A-Za-z][A-Za-z\\d]{1,31};)";
// A `[` starts a link or a reference only if a `]` follows, and then `(`, `[` or `:`.
const linkShaped = "[^\\]]*\\][(\\[:]";
// A `<` starts a tag or an autolink only if a `>` follows.
const tagShaped = "[!/?A-Za-z][^>]*>";

/** Where a text sits in its block: what follows it decides whether a `<` meets its `>`, what precedes it whether a `](` meets its `[`. */
interface Flags {
	readonly firstChild: boolean;
	readonly lastChild: boolean;
}

/** A copy of an entry with changes; the engine caches the compiled pattern on the entry, which must not come along. */
function changed(entry: Unsafe, patch: Partial<Unsafe>): Unsafe {
	const { _compiled: _stale, ...rest } = entry as Unsafe & { _compiled?: unknown };
	return { ...rest, ...patch };
}

/**
 * The engine's `unsafe` list, narrowed to what rule 2 says. Delimiter characters are not here: `escapedDelimiters` decides
 * them. `lastChild` is whether nothing follows this text in its block, which decides whether a `<` can still meet its `>`.
 */
function narrow(list: readonly Unsafe[], { lastChild, firstChild }: Flags): Unsafe[] {
	const out: Unsafe[] = [];
	for (const entry of list) {
		const { character, atBreak, inConstruct, before } = entry;
		const constructs = ([] as string[]).concat(inConstruct ?? []);
		const inLabelOrCode = constructs.some((c) =>
			/^(?:code|label|reference|destination|title)/.test(c),
		);
		if (delimiterChars.has(character) && !inLabelOrCode) {
			// Decided per run; at the start of a line a fence or a thematic break is a run of its own kind.
			if (character === "`" && atBreak) out.push(changed(entry, { after: "``" }));
			else if (character === "~" && atBreak) out.push(changed(entry, { after: "~~" }));
			else if (character === "*" && atBreak) out.push(entry);
			continue;
		}
		if (character === "#" && atBreak) {
			out.push(changed(entry, { after: "#{0,5}(?:[ \\t\\r\\n]|$)" }));
		} else if (character === "&") {
			out.push(changed(entry, { after: characterReference }));
		} else if (character === "=" && atBreak) {
			out.push(changed(entry, { after: "=*[ \\t]*(?:[\\r\\n]|$)" }));
		} else if (character === "[" && (atBreak || constructs.includes("phrasing"))) {
			out.push(changed(entry, { after: linkShaped }));
		} else if (character === "!" && constructs.includes("phrasing")) {
			// `![` is an image only if the `[` is a link, and the `[` is escaped then.
		} else if (character === "(" && before === "\\]" && firstChild) {
			// `](` is a link only after a `[` that is a link, and a `[` of this text is escaped then; nothing precedes it.
		} else if (character === "<" && !constructs.includes("destinationLiteral") && lastChild) {
			out.push(changed(entry, { after: tagShaped }));
		} else if (isAutolinkLiteralGuard(entry)) {
			// Bare URLs and emails are written as typed (rule 3): the autolink guards would write `\@`, `\.` and `\:`.
		} else {
			out.push(entry);
		}
	}
	// A task list marker at the start of a list item's text is a checkbox; everywhere else `[x]` is text.
	out.push({
		character: "[",
		atBreak: true,
		inConstruct: "listItem",
		after: "[ xX]\\](?:[ \\t]|$)",
	});
	// Three or more `_` alone on a line are a thematic break.
	out.push({ character: "_", atBreak: true, after: "_[ \\t_]*_(?:[\\r\\n]|$)" });
	return out;
}

/** The GFM extension's guards against its literal autolinks: `@` after a word, `.` after `www`, `:` after `http`. */
function isAutolinkLiteralGuard({ character, before }: Unsafe): boolean {
	return (
		(character === "@" && before !== undefined) ||
		(character === "." && before === "[Ww]{3}") ||
		(character === ":" && before === "[PSps]")
	);
}

const text: Handle = (node, parent, state, info) => {
	// The engine's rule for the end of a line: a space or tab before a line end stays as written (a hard break needs two),
	// the rest of the text is escaped.
	const value = node.value ?? "";
	const flags = {
		firstChild: parent?.children[0] === node,
		lastChild: parent?.children.at(-1) === node,
	};
	const next = info.after ?? "";
	const lineEnd = /^[\r\n]/.test(next);
	if (lineEnd && !flags.lastChild) {
		return safeText(state, value, node, parent, info, flags);
	}
	let end = value.length;
	while (end > 0 && (value[end - 1] === " " || value[end - 1] === "\t")) end--;
	const trailing = value.slice(end);
	const after = lineEnd ? next : trailing + next;
	return safeText(state, value.slice(0, end), node, parent, { ...info, after }, flags) + trailing;
};

/**
 * Whether `label`, written bare between the characters that will be next to it, is read back as this very link: a
 * paragraph of the text before, one link to `url` with this text, the text after. GFM ends an address before `.`, `,` or
 * an unbalanced `)`, and starts one only after a space, a bracket or a delimiter; this asks the parser instead of copying that.
 */
function readsBackAsLink(label: string, url: string, info: Info): boolean {
	// Space and a line end are what a block starts and ends with, and a paragraph drops them: they are no neighbour.
	const edge = (char: string) => (/^\s?$/.test(char) ? "" : char);
	const before = edge(info.before.slice(-1));
	const after = edge(info.after.slice(0, 1));
	const [paragraph, ...rest] = parseMarkdown(`${before}${label}${after}`).children;
	if (rest.length > 0 || paragraph?.type !== "paragraph") return false;
	const parts = paragraph.children;
	const at = before ? 1 : 0;
	const found = parts[at];
	const isText = (part: (typeof parts)[number] | undefined, value: string) =>
		part?.type === "text" && part.value === value;
	return (
		found?.type === "link" &&
		found.url === url &&
		found.children.length === 1 &&
		isText(found.children[0], label) &&
		parts.length === at + 1 + (after ? 1 : 0) &&
		(!before || isText(parts[0], before)) &&
		(!after || isText(parts[at + 1], after))
	);
}

const link: Handle = (node, parent, state, info) => {
	const only = node.children.length === 1 ? node.children[0] : undefined;
	if (only?.type === "text" && !node.title) {
		const label = only.value;
		const mailto = node.url === `mailto:${label}`;
		const www = label.startsWith("www.") && node.url === `http://${label}`;
		if ((label === node.url || mailto || www) && readsBackAsLink(label, node.url, info)) {
			return label;
		}
	}
	// The destination is raw text too: an `&` in a query is not a character reference.
	const flags = { firstChild: false, lastChild: false };
	return withNarrowed(state, flags, () => defaultHandlers.link(node, parent, state, info));
};

/**
 * Wraps the engine's table handler so the delimiter row is `|---|---|` with the alignment colons kept (rule 6), not
 * `| - | - |`: the width is three dashes or what the padding made.
 */
export function withTableDelimiters(write: Handle): Handle {
	return (node, parent, state, info) =>
		write(node, parent, state, info).replace(/^\|? *:?-+:? *(?:\| *:?-+:? *)*\|?$/m, (row) =>
			row.replace(/:?-+:?/g, (cell) => {
				const left = cell.startsWith(":") ? ":" : "";
				const right = cell.length > 1 && cell.endsWith(":") ? ":" : "";
				return `${left}${"-".repeat(Math.max(3, cell.length - left.length - right.length))}${right}`;
			}),
		);
}

/** The options of `remark-stringify` for the editor (decision 3). */
export const stringifyOptions: StringifyOptions = {
	handlers: { text, link },
	bullet: "-",
	bulletOther: "*",
	bulletOrdered: ".",
	fences: true,
	rule: "-",
	listItemIndent: "one",
	incrementListMarker: true,
	emphasis: "*",
	strong: "*",
};
