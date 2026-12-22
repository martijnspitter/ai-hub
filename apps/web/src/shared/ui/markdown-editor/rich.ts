// The rich editor without React: Milkdown's engine (`engine.ts`) with a view, history, our keys (ADR-0040 decision 6) and our
// paste rules (decision 4). `markdown-editor-rich.tsx` wraps this in a component. Everything that imports Milkdown or
// ProseMirror is in this folder and in that file (`lint/guardrails.test.ts` checks it).
import "@milkdown/kit/prose/view/style/prosemirror.css";
import {
	commandsCtx,
	defaultValueCtx,
	Editor,
	editorViewCtx,
	editorViewOptionsCtx,
	parserCtx,
	rootCtx,
	schemaCtx,
	serializerCtx,
} from "@milkdown/kit/core";
import type { Ctx } from "@milkdown/kit/ctx";
import { history } from "@milkdown/kit/plugin/history";
import {
	createCodeBlockCommand,
	findLink,
	removeLinkCommand,
	setLinkCommand,
	toggleBlockquoteCommand,
	toggleBulletListCommand,
	toggleEmphasisCommand,
	toggleInlineCodeCommand,
	toggleOrderedListCommand,
	toggleStrongCommand,
} from "@milkdown/kit/preset/commonmark";
import { toggleStrikethroughCommand } from "@milkdown/kit/preset/gfm";
import { chainCommands, exitCode, liftEmptyBlock, splitBlock } from "@milkdown/kit/prose/commands";
import { textblockTypeInputRule } from "@milkdown/kit/prose/inputrules";
import { type NodeType, Slice } from "@milkdown/kit/prose/model";
import { splitListItem } from "@milkdown/kit/prose/schema-list";
import { Plugin, PluginKey, Selection } from "@milkdown/kit/prose/state";
import type { EditorView } from "@milkdown/kit/prose/view";
import { $inputRule, $prose, $shortcut } from "@milkdown/kit/utils";
import { looksLikeLog } from "@/shared/lib/looks-like-log";
import { isMacPlatform } from "@/shared/lib/platform";
import { configureStringify, engineParts } from "./engine";
import type { FormatKind } from "./format";
import { linkTarget } from "./link-target";

/** What the editor tells its owner; read at the time of the event, so the owner may replace the functions. */
export interface RichCallbacks {
	onChange(markdown: string): void;
	onSubmit(): void;
	onCaretText(before: { text: string; atStart: boolean }): void;
	onKeyDownCapture(event: KeyboardEvent): boolean;
	/** A log was pasted as a code block (`asText` puts the text back), or the offer is over (null). */
	onLogPaste(offer: { asText: () => void } | null): void;
	/** What `↵` does outside a code block: send, or continue the block like `⇧↵` (a form, where only `⌘↵` submits). */
	enter: "send" | "newline";
	/** An edit that makes the Markdown longer than this is refused; one that does not make it longer is not. */
	maxLength: number | undefined;
}

export interface RichEditor {
	readonly dom: HTMLElement;
	setMarkdown(markdown: string): void;
	/** Focus the editor; `atEnd` puts the caret after the text first, where a textarea that was given its text has it. */
	focus(atEnd?: boolean): void;
	/** `⇧↵` as a button. */
	newParagraph(): void;
	setEditable(editable: boolean): void;
	replaceBeforeCaret(length: number, text: string): void;
	format(kind: Exclude<FormatKind, "link">): void;
	/** The link the selection is in or may become: its address, and whether there is one. */
	linkAtSelection(): { href: string; isLink: boolean };
	/** `null` removes the link; an address that is no web or mail link changes nothing and returns false. */
	setLink(address: string | null): boolean;
	destroy(): Promise<void>;
}

const fenceLine = /^```([^\s`]*)$/;
interface LogPaste {
	readonly block: number;
	readonly text: string;
}
const logPasteKey = new PluginKey<LogPaste | null>("hub-log-paste");

/** The text before the caret in its block, as plain text, and whether that block is the first of the document. */
function caretBefore(view: EditorView) {
	const { $from } = view.state.selection;
	return {
		text: $from.parent.textBetween(0, $from.parentOffset, undefined, "\ufffc"),
		atStart: $from.depth === 1 && $from.index(0) === 0,
	};
}

/** `⇧↵`: a new paragraph; in a list a new item, in a quote a new paragraph in it, in a code block out of it. */
function continueCommand(listItem: NodeType) {
	return chainCommands(exitCode, splitListItem(listItem), liftEmptyBlock, splitBlock);
}

/** The keys of decision 6 that are about `↵`, and the offer of a pasted log. */
function keysAndPaste(callbacks: () => RichCallbacks) {
	let plainUntil = 0;
	// On iOS the view lets the browser handle `↵` first and, if nothing changed, hands `handleKeyDown` a synthetic `↵` with no
	// modifiers 200 ms later: `⇧↵` of a hardware keyboard would send. The real key press is seen here.
	let lastEnter = { shift: false, at: 0 };
	const mac = isMacPlatform();

	return $prose((ctx) => {
		const schema = ctx.get(schemaCtx);
		const codeBlock = schema.nodes.code_block;
		const listItem = schema.nodes.list_item;
		if (!codeBlock || !listItem)
			throw new Error("the editor's schema has no code block or list item");

		const inCode = (view: EditorView) => view.state.selection.$from.parent.type.spec.code === true;

		/** ```` ```js ```` then `↵`: the line becomes a code block, as it does when typing a space after it. */
		const openFence = (view: EditorView): boolean => {
			const { selection } = view.state;
			const { $from } = selection;
			const match = fenceLine.exec($from.parent.textContent);
			if (!selection.empty || $from.parent.type.name !== "paragraph" || !match) return false;
			if ($from.parentOffset !== $from.parent.content.size) return false;
			const tr = view.state.tr
				.delete($from.start(), $from.end())
				.setNodeMarkup($from.before(), codeBlock, { language: match[1] ?? "" });
			view.dispatch(tr.scrollIntoView());
			return true;
		};

		const continueBlock = continueCommand(listItem);

		const pasteLog = (view: EditorView, text: string) => {
			const body = text.replace(/\r\n?/g, "\n").replace(/\n+$/, "");
			const node = codeBlock.create(
				{ language: "", meta: "" },
				body === "" ? undefined : schema.text(body),
			);
			const tr = view.state.tr.replaceSelectionWith(node);
			tr.setMeta(logPasteKey, { block: tr.selection.$from.before(), text: body });
			view.dispatch(tr.scrollIntoView().setMeta("paste", true));
		};

		return new Plugin({
			key: logPasteKey,
			state: {
				init: (): LogPaste | null => null,
				// The offer holds until anything else changes the document.
				apply: (tr, value) => {
					const set = tr.getMeta(logPasteKey) as LogPaste | null | undefined;
					if (set !== undefined) return set;
					return tr.docChanged ? null : value;
				},
			},
			view: () => ({
				update: (view, previous) => {
					const was = logPasteKey.getState(previous);
					const now = logPasteKey.getState(view.state);
					if (!was && now) {
						callbacks().onLogPaste({ asText: () => asText(view) });
					} else if (was && !now) {
						callbacks().onLogPaste(null);
					}
				},
			}),
			props: {
				handleDOMEvents: {
					keydown: (_view, event) => {
						if (event.key === "Enter") lastEnter = { shift: event.shiftKey, at: Date.now() };
						return false;
					},
				},
				handleKeyDown: (view, event) => {
					if (callbacks().onKeyDownCapture(event)) {
						event.preventDefault();
						return true;
					}
					const mod = mac ? event.metaKey : event.ctrlKey;
					if (mod && event.shiftKey && event.key.toLowerCase() === "v")
						plainUntil = Date.now() + 2000;
					// A composition owns its keys; `↵` only confirms it.
					if (event.isComposing || event.keyCode === 229) return false;
					if (mod && !event.shiftKey && !event.altKey && event.key.toLowerCase() === "z") {
						// One undo turns a pasted log back into the pasted text.
						if (logPasteKey.getState(view.state)) {
							asText(view);
							event.preventDefault();
							return true;
						}
					}
					if (event.key !== "Enter" || event.altKey) return false;
					const shift =
						event.shiftKey ||
						(event.shiftKey === undefined && lastEnter.shift && Date.now() - lastEnter.at < 1000);
					// `⌘⇧↵` is the action of Send later: the key listener of the app takes it.
					if (mod && shift) return false;
					if (mod) {
						event.preventDefault();
						callbacks().onSubmit();
						return true;
					}
					if (shift) {
						event.preventDefault();
						return continueBlock(view.state, view.dispatch, view);
					}
					if (inCode(view)) return false;
					event.preventDefault();
					if (openFence(view)) return true;
					if (callbacks().enter === "newline")
						return continueBlock(view.state, view.dispatch, view);
					callbacks().onSubmit();
					return true;
				},
				handlePaste: (view, event) => {
					const data = event.clipboardData;
					const text = data?.getData("text/plain") ?? "";
					const html = data?.getData("text/html") ?? "";
					if (text === "") return false;
					// 1. Inside a code block the text goes in as it is.
					if (inCode(view)) {
						view.dispatch(view.state.tr.insertText(text).scrollIntoView().setMeta("paste", true));
						return true;
					}
					// 2. `⌘⇧V`: as text, nothing else applies.
					if (Date.now() < plainUntil) {
						plainUntil = 0;
						view.dispatch(view.state.tr.insertText(text).scrollIntoView().setMeta("paste", true));
						return true;
					}
					// An address over a selection makes the link.
					const { selection } = view.state;
					const address = linkTarget(text);
					if (!selection.empty && address && /^(?:https?:|mailto:)/i.test(text.trim())) {
						ctx.get(commandsCtx).call(setLinkCommand.key, { href: address });
						return true;
					}
					// 3. A log becomes a fenced block.
					if (looksLikeLog({ text, html })) {
						pasteLog(view, text);
						return true;
					}
					// 5. HTML with structure is read against our schema (the engine's own paste does it).
					if (html !== "" && /<(?:p|h[1-6]|ul|ol|li|table|blockquote|a)[\s>/]/i.test(html))
						return false;
					// 4. Other text is Markdown.
					// Read when it is needed: the parser is filled in after this plugin is made.
					const doc = ctx.get(parserCtx)(text);
					const single = doc.childCount === 1 && doc.firstChild?.type.name === "paragraph";
					const slice = single ? new Slice(doc.content, 1, 1) : new Slice(doc.content, 0, 0);
					view.dispatch(
						view.state.tr.replaceSelection(slice).scrollIntoView().setMeta("paste", true),
					);
					return true;
				},
			},
		});

		function asText(view: EditorView) {
			const offer = logPasteKey.getState(view.state);
			if (!offer) return;
			const node = view.state.doc.nodeAt(offer.block);
			if (!node) return;
			const tr = view.state.tr.setMeta(logPasteKey, null);
			tr.replaceWith(
				offer.block,
				offer.block + node.nodeSize,
				schema.node("paragraph", null, offer.text ? schema.text(offer.text) : undefined),
			);
			tr.setSelection(Selection.near(tr.doc.resolve(offer.block + 1 + offer.text.length)));
			view.dispatch(tr.scrollIntoView());
		}
	});
}

/** Reports the document as Markdown when it changes, and the text before the caret when either moves. */
function reporting(callbacks: () => RichCallbacks, state: { reported: string; silent: boolean }) {
	return $prose((ctx) => {
		return new Plugin({
			view: () => ({
				update: (view, previous) => {
					const docChanged = !view.state.doc.eq(previous.doc);
					if (docChanged && !state.silent) {
						const markdown = ctx.get(serializerCtx)(view.state.doc).replace(/\n$/, "");
						if (markdown !== state.reported) {
							state.reported = markdown;
							callbacks().onChange(markdown);
						}
					}
					if (docChanged || !view.state.selection.eq(previous.selection)) {
						callbacks().onCaretText(caretBefore(view));
					}
				},
			}),
		});
	});
}

/**
 * Refuses an edit that would take the Markdown over `maxLength`, as a textarea's `maxlength` does (a person's edits only: the
 * document the owner sets, a draft that is already longer, is let in, and an edit that shortens it too).
 */
function limiting(callbacks: () => RichCallbacks, state: { reported: string; silent: boolean }) {
	return $prose((ctx) => {
		return new Plugin({
			filterTransaction: (tr) => {
				const max = callbacks().maxLength;
				if (max === undefined || !tr.docChanged || state.silent) return true;
				const markdown = ctx.get(serializerCtx)(tr.doc).replace(/\n$/, "");
				return markdown.length <= max || markdown.length <= state.reported.length;
			},
		});
	});
}

/**
 * The keys no preset has: strikethrough, the link (`⌘⇧K`, `⌘K` is the command centre) and the lists and the quote, which
 * the presets bind to digit chords (`⌘⌥8`, `⌘⇧B`) that are other keys on other layouts: `⌘⌥L`, `⌘⌥O` and `⌘⌥Q` instead.
 */
function shortcuts(onLink: () => void) {
	return $shortcut((ctx) => ({
		"Mod-Alt-l": {
			key: "Mod-Alt-l",
			priority: 100,
			onRun: () => () => ctx.get(commandsCtx).call(toggleBulletListCommand.key),
		},
		"Mod-Alt-o": {
			key: "Mod-Alt-o",
			priority: 100,
			onRun: () => () => ctx.get(commandsCtx).call(toggleOrderedListCommand.key),
		},
		"Mod-Alt-q": {
			key: "Mod-Alt-q",
			priority: 100,
			onRun: () => () => ctx.get(commandsCtx).call(toggleBlockquoteCommand.key),
		},
		"Mod-Shift-x": {
			key: "Mod-Shift-x",
			priority: 100,
			onRun: () => () => ctx.get(commandsCtx).call(toggleStrikethroughCommand.key),
		},
		"Mod-Shift-k": {
			key: "Mod-Shift-k",
			priority: 100,
			onRun: () => () => {
				onLink();
				return true;
			},
		},
	}));
}

/** A fence with any info word turns into a code block when the space after it is typed (the preset's rule takes `a-z` only). */
const fenceInputRule = $inputRule((ctx) => {
	const codeBlock = ctx.get(schemaCtx).nodes.code_block;
	if (!codeBlock) throw new Error("the editor's schema has no code block");
	return textblockTypeInputRule(/^```(?<language>[^\s`]*)[ ]$/, codeBlock, (match) => ({
		language: match.groups?.language ?? "",
		meta: "",
	}));
});

export interface RichEditorOptions {
	readonly root: HTMLElement;
	readonly value: string;
	readonly editable: boolean;
	readonly callbacks: () => RichCallbacks;
	/** `⌘⇧K` was pressed in the editor. */
	readonly onLink: () => void;
}

/** Starts the editor in `root`. The returned promise resolves once the view exists. */
export async function createRichEditor(options: RichEditorOptions): Promise<RichEditor> {
	const state = { reported: options.value, silent: false };
	const editor = await configureStringify(
		Editor.make().config((ctx) => {
			ctx.set(rootCtx, options.root);
			ctx.set(defaultValueCtx, options.value);
			ctx.update(editorViewOptionsCtx, (previous) => ({
				...previous,
				editable: () => options.editable,
			}));
		}),
	)
		.use(engineParts())
		.use(history)
		.use(keysAndPaste(options.callbacks))
		.use(limiting(options.callbacks, state))
		.use(reporting(options.callbacks, state))
		.use(shortcuts(options.onLink))
		.use(fenceInputRule)
		.create();

	const read = <T>(run: (ctx: Ctx, view: EditorView) => T): T =>
		editor.action((ctx) => run(ctx, ctx.get(editorViewCtx)));
	let editable = options.editable;
	return {
		dom: read((_ctx, view) => view.dom),
		setMarkdown: (markdown) =>
			read((ctx, view) => {
				if (markdown === state.reported) return;
				state.reported = markdown;
				state.silent = true;
				try {
					const doc = ctx.get(parserCtx)(markdown);
					const tr = view.state.tr.replaceWith(0, view.state.doc.content.size, doc.content);
					tr.setSelection(Selection.atEnd(tr.doc)).setMeta("addToHistory", false);
					view.dispatch(tr);
				} finally {
					state.silent = false;
				}
			}),
		focus: (atEnd) =>
			read((_ctx, view) => {
				if (atEnd) view.dispatch(view.state.tr.setSelection(Selection.atEnd(view.state.doc)));
				view.focus();
			}),
		newParagraph: () =>
			read((ctx, view) => {
				const item = ctx.get(schemaCtx).nodes.list_item;
				if (item) continueCommand(item)(view.state, view.dispatch, view);
				view.focus();
			}),
		setEditable: (next) =>
			read((_ctx, view) => {
				editable = next;
				view.setProps({ editable: () => editable });
				view.dom.setAttribute("contenteditable", String(next));
			}),
		replaceBeforeCaret: (length, text) =>
			read((_ctx, view) => {
				const { from, to } = view.state.selection;
				const start = Math.max(view.state.selection.$from.start(), from - length);
				view.dispatch(view.state.tr.insertText(text, start, to).scrollIntoView());
				view.focus();
			}),
		format: (kind) =>
			read((ctx, view) => {
				const commands = ctx.get(commandsCtx);
				switch (kind) {
					case "bold":
						commands.call(toggleStrongCommand.key);
						break;
					case "italic":
						commands.call(toggleEmphasisCommand.key);
						break;
					case "code":
						commands.call(toggleInlineCodeCommand.key);
						break;
					case "strike":
						commands.call(toggleStrikethroughCommand.key);
						break;
					case "bulletList":
						commands.call(toggleBulletListCommand.key);
						break;
					case "orderedList":
						commands.call(toggleOrderedListCommand.key);
						break;
					case "quote":
						commands.call(toggleBlockquoteCommand.key);
						break;
					case "codeBlock": {
						const { $from } = view.state.selection;
						if ($from.parent.type.name === "code_block") {
							const paragraph = ctx.get(schemaCtx).nodes.paragraph;
							if (paragraph) {
								view.dispatch(view.state.tr.setBlockType($from.before(), $from.after(), paragraph));
							}
						} else {
							commands.call(createCodeBlockCommand.key);
						}
						break;
					}
				}
				view.focus();
			}),
		linkAtSelection: () =>
			read((ctx, view) => {
				const type = ctx.get(schemaCtx).marks.link;
				const found = type ? findLink(view.state, type) : undefined;
				return { href: found?.href ?? "", isLink: found !== undefined };
			}),
		setLink: (address) =>
			read((ctx, view) => {
				const commands = ctx.get(commandsCtx);
				view.focus();
				if (address === null) return commands.call(removeLinkCommand.key);
				const href = linkTarget(address);
				return href !== null && commands.call(setLinkCommand.key, { href });
			}),
		destroy: () => editor.destroy().then(() => undefined),
	};
}
