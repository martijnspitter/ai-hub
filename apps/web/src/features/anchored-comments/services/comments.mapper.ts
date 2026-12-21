import { formatDateTime } from "@/core/i18n/format";
import { isTranslationKey, translate } from "@/core/i18n/translate";
import type { Message, MessageAnchor, MessageQuote } from "@/features/channels";
import type { DiffDocument, DiffFile } from "@/features/diff-code";
import type {
	CommentBoxViewModel,
	DiffCommentState,
	DiffCommentsViewModel,
	InlineCommentViewModel,
	InlineThreadViewModel,
	OlderCommentsViewModel,
	OutdatedThreadViewModel,
	PlaceCommentsViewModel,
} from "../types/anchored-comments.types";
import { hunkKey, lineKey } from "../types/place-keys";
import { lineParamOf, placeLabel, selectionKey, selectionLabel } from "./anchor.mapper";

/** The versions of a diff (its artifact's chain), oldest first, and where each one is opened. */
export interface DiffVersionLinks {
	readonly versions: readonly { readonly id: string; readonly label: string }[];
	/** The link that opens the version `diffId` at `file` and, with `line` (`R9`, `@-14,9+14,17`), at a line of it. */
	readonly href: (diffId: string, file: string, line: string | undefined) => string;
}

/** The chain of versions (their artifact ids, oldest first) with the link that opens each; `href` is the diff view's own. */
export function toVersionLinks(
	versions: readonly string[],
	href: DiffVersionLinks["href"],
): DiffVersionLinks {
	return {
		versions: versions.map((id, index) => ({
			id,
			label: translate("anchored.version", { number: String(index + 1) }),
		})),
		href,
	};
}

export interface DiffCommentsInput {
	readonly diffId: string;
	/** The diff as drawn; without it nothing can be placed yet. */
	readonly document: DiffDocument | undefined;
	/** The messages of the diff's thread. */
	readonly messages: readonly Message[];
	readonly links: DiffVersionLinks;
	readonly state: DiffCommentState;
}

type Row = {
	readonly kind: " " | "+" | "-";
	readonly old: number | null;
	readonly new: number | null;
	readonly text: string;
};

function fileOf(document: DiffDocument, path: string): DiffFile | undefined {
	return document.files.find((file) => file.path === path && !file.collapsed);
}

/** The text of a line of a file on one side, as the diff shows it; null where the diff has no such line. */
function textAt(file: DiffFile, side: "old" | "new", line: number): string | null {
	for (const hunk of file.hunks) {
		for (const row of hunk.lines) {
			if ((side === "old" ? row.oldNumber : row.newNumber) === line) {
				return row.text;
			}
		}
	}
	return null;
}

/** The rows an anchor quoted, without the ones around them. */
function quoted(quote: MessageQuote): readonly MessageQuote["lines"][number][] {
	return quote.lines.filter((line) => !line.context);
}

/**
 * Whether what a comment was made on is still there, the same, in `document`: the same file, and every quoted line on
 * its side with the same number and the same text (a plain text match: no fuzzy mapping, it would be wrong in
 * confusing ways, §6). A hunk is the same when the file has it and its first rows are the quoted ones. A row the hub
 * withheld has no text to match.
 */
export function isUnchanged(
	anchor: MessageAnchor,
	quote: MessageQuote,
	document: DiffDocument,
): boolean {
	const file = fileOf(document, anchor.path);
	if (!file) {
		return false;
	}
	const rows = quoted(quote);
	if (anchor.hunk !== undefined) {
		const hunk = file.hunks.find(
			(candidate) =>
				`-${candidate.oldStart},${candidate.oldLines}+${candidate.newStart},${candidate.newLines}` ===
				anchor.hunk,
		);
		return (
			hunk !== undefined &&
			rows.length > 0 &&
			rows.every((row, index) => {
				const there = hunk.lines[index] as Row | undefined;
				return row.s !== undefined && there?.kind === row.t && there.text === row.s;
			})
		);
	}
	const side = anchor.side ?? "new";
	const onSide = rows.filter((row) => (side === "old" ? row.o : row.n) !== undefined);
	return (
		onSide.length > 0 &&
		onSide.every((row) => {
			const number = side === "old" ? row.o : row.n;
			return row.s !== undefined && number !== undefined && textAt(file, side, number) === row.s;
		})
	);
}

function commentOf(message: Message): InlineCommentViewModel {
	return {
		id: message.id,
		author: message.author.display_name,
		agent: message.author.type === "agent",
		time: formatDateTime(message.createdAt),
		body: message.body,
	};
}

/** The anchor's own identity: the diff, the file and the place. Comments with the same one are one thread. */
function anchorId(anchor: MessageAnchor): string {
	return [
		anchor.diff_id,
		anchor.path,
		anchor.hunk ?? `${anchor.side}:${anchor.line}:${anchor.end_line ?? anchor.line}`,
	].join("|");
}

/** Where a comment on `anchor` is drawn: under its last line, or under its hunk's `@@`. */
function placeOf(anchor: MessageAnchor): string {
	return anchor.hunk !== undefined
		? hunkKey(anchor.path, anchor.hunk)
		: lineKey(anchor.path, anchor.side ?? "new", anchor.end_line ?? anchor.line ?? 0);
}

function boxOf(state: DiffCommentState): CommentBoxViewModel | null {
	const { selection } = state;
	if (!selection || !state.open) {
		return null;
	}
	const failure = state.failure;
	const key = failure ? `problem.${failure.code}` : "";
	const title = failure && isTranslationKey(key) ? translate(key) : (failure?.title ?? "");
	return {
		title: translate("anchored.box.title", {
			place: selectionLabel(selection),
			path: selection.path,
		}),
		draft: state.draft,
		sending: state.status === "sending",
		error: failure?.hint ? translate("anchored.box.error", { title, hint: failure.hint }) : title,
		canComment: state.draft.trim() !== "",
	};
}

interface Group {
	readonly anchor: MessageAnchor;
	readonly quote: MessageQuote | undefined;
	readonly messages: Message[];
}

/**
 * The comments of a diff, placed (#444, §6): messages of its thread that carry an anchor on a version of this diff.
 * One on this version sits under its line; one made on another version stays on its version, and a newer version shows it
 * as "1 comment on v1" under the same line only when the line's text is unchanged, and lists it as outdated otherwise.
 * The box for a comment being written sits under the selection. Messages in the order they were posted.
 */
export function toDiffCommentsViewModel(input: DiffCommentsInput): DiffCommentsViewModel {
	const { diffId, document, messages, links, state } = input;
	const chain = new Map(links.versions.map((version) => [version.id, version.label]));
	const groups = new Map<string, Group>();
	for (const message of messages) {
		const { anchor } = message;
		if (anchor?.kind !== "diff" || message.deleted || !chain.has(anchor.diff_id)) {
			continue;
		}
		const id = anchorId(anchor);
		const group = groups.get(id) ?? { anchor, quote: message.quote, messages: [] };
		group.messages.push(message);
		groups.set(id, group);
	}

	const here = new Map<
		string,
		{ threads: InlineThreadViewModel[]; older: OlderCommentsViewModel[] }
	>();
	const outdated: OutdatedThreadViewModel[] = [];
	const at = (key: string) => {
		const place = here.get(key) ?? { threads: [], older: [] };
		here.set(key, place);
		return place;
	};

	for (const [id, group] of groups) {
		const { anchor } = group;
		const thread: InlineThreadViewModel = {
			key: id,
			label: placeLabel(anchor),
			comments: group.messages.map(commentOf),
		};
		const version = chain.get(anchor.diff_id) ?? "";
		const line = lineParamOf(anchor);
		const href = links.href(anchor.diff_id, anchor.path, line);
		if (anchor.diff_id === diffId) {
			if (document && fileOf(document, anchor.path)) {
				at(placeOf(anchor)).threads.push(thread);
			}
			continue;
		}
		if (document && group.quote && isUnchanged(anchor, group.quote, document)) {
			at(placeOf(anchor)).older.push({
				key: id,
				text: translate(
					group.messages.length === 1 ? "anchored.older.one" : "anchored.older.other",
					{ count: String(group.messages.length), version },
				),
				href,
			});
		} else if (document) {
			outdated.push({
				...thread,
				where: translate("anchored.outdated.where", { path: anchor.path, version }),
				href,
			});
		}
	}

	const places: Record<string, PlaceCommentsViewModel> = {};
	for (const [key, place] of here) {
		places[key] = { box: null, threads: place.threads, older: place.older };
	}
	const box = boxOf(state);
	if (box && state.selection && document) {
		const key = selectionKey(state.selection);
		places[key] = { threads: [], older: [], ...places[key], box };
	}
	return {
		at: places,
		outdatedTitle:
			outdated.length > 0
				? translate("anchored.outdated.title", { count: String(outdated.length) })
				: "",
		outdated,
	};
}
