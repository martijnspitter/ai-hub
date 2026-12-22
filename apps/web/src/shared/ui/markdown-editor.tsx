// One Markdown editor for every field that takes Markdown (ADR-0040): the value is the Markdown string, the API and the
// drafts do not change. A textarea is drawn first, always; a rich editor (Milkdown on ProseMirror, its own lazy chunk) is
// swapped in once it has loaded, and only while the field is empty or not focused, so nobody is moved mid-sentence.
// If the chunk fails to load the textarea stays and nothing breaks.
import { type Ref, useCallback, useEffect, useImperativeHandle, useRef, useState } from "react";
import { cx } from "../lib/cx";
import { Button } from "./button";
import type { FormatKind } from "./markdown-editor/format";
import { LinkBar } from "./markdown-editor/link-bar";
import { TextareaMarkdownEditor } from "./markdown-editor/textarea-field";
import { MarkdownToolbar } from "./markdown-editor/toolbar";
import type {
	AriaAttributes,
	FieldHandle,
	MarkdownEditorLabels,
	RichFieldProps,
} from "./markdown-editor/types";

export type { FormatKind, MarkdownEditorLabels };

export interface MarkdownEditorProps {
	/** The Markdown. The editor replaces its document only when this differs from what it last reported. */
	readonly value: string;
	readonly onChange: (markdown: string) => void;
	/** `↵` (outside a code block) and `⌘↵` (everywhere). The caller sends. Never called during IME composition. */
	readonly onSubmit: () => void;
	/** The text before the caret in the current block, as plain text; what `@` and `/` suggestions read. */
	readonly onCaretText?: (before: { text: string; atStart: boolean }) => void;
	/** Called first on every key; return true to consume it (the open suggestions take ArrowUp, ArrowDown, Tab, `↵`, `Esc`). */
	readonly onKeyDownCapture?: (event: KeyboardEvent) => boolean;
	/** The accessible name, translated by the caller (ADR-0019). */
	readonly label: string;
	/** The copy of the toolbar, the link bar and the paste notice, translated by the caller. */
	readonly labels: MarkdownEditorLabels;
	readonly placeholder?: string;
	readonly disabled?: boolean;
	/** Grows to this many lines, then scrolls (12). */
	readonly maxLines?: number;
	/** At least this many lines tall (2): a field of a form that wants room. */
	readonly minLines?: number;
	/** The longest the Markdown may be (UTF-16 units, as a textarea's `maxlength`): typing and pasting stop there. */
	readonly maxLength?: number;
	/**
	 * What `↵` does outside a code block. `send` (the default, a chat): `↵` calls `onSubmit`, `⇧↵` continues. `newline` (a form):
	 * `↵` continues like `⇧↵`, and only `⌘↵` calls `onSubmit`.
	 */
	readonly enter?: "send" | "newline";
	/** Take the focus when drawn (a field that opens to be written in). */
	readonly autoFocus?: boolean;
	/** The formatting toolbar; on a phone it sits below the field, above the keyboard. */
	readonly toolbar?: boolean;
	/** ARIA the suggestions need: role, aria-expanded, aria-controls, aria-activedescendant, aria-autocomplete. */
	readonly aria?: AriaAttributes;
	/**
	 * `textarea` keeps the textarea and never loads the rich editor: a caller's way to give a device (a phone, if the
	 * real-device pass says so, ADR-0040 decision 8) the textarea with the toolbar.
	 */
	readonly implementation?: "auto" | "textarea";
	readonly handle?: Ref<MarkdownEditorHandle>;
	readonly className?: string;
}

export interface MarkdownEditorHandle {
	focus(): void;
	/** Replace the last `length` characters before the caret with `text` (completing a mention). */
	replaceBeforeCaret(length: number, text: string): void;
	/** A formatting command: the same function a toolbar button, a shortcut and an action run. */
	format(kind: FormatKind): void;
}

type RichField = (props: RichFieldProps) => React.JSX.Element;

let loading: Promise<RichField | null> | null = null;

/** The rich field's chunk, requested once; null if it could not be loaded (and asked for again at the next mount). */
function loadRichField(): Promise<RichField | null> {
	loading ??= import("./markdown-editor-rich").then(
		(chunk) => chunk.RichMarkdownField,
		() => {
			loading = null;
			return null;
		},
	);
	return loading;
}

/** The chunk is wanted when the browser is idle, or on first focus when the person asked for less data. */
function saveData(): boolean {
	return (
		(navigator as Navigator & { connection?: { saveData?: boolean } }).connection?.saveData === true
	);
}

export function MarkdownEditor({
	value,
	onChange,
	onSubmit,
	onCaretText,
	onKeyDownCapture,
	label,
	labels,
	placeholder,
	disabled,
	maxLines = 12,
	minLines = 2,
	maxLength,
	enter = "send",
	autoFocus,
	toolbar = false,
	aria,
	implementation = "auto",
	handle,
	className,
}: MarkdownEditorProps) {
	const field = useRef<FieldHandle>(null);
	const [Rich, setRich] = useState<RichField | null>(null);
	const [rich, setRichActive] = useState(false);
	const [focused, setFocused] = useState(false);
	const [wanted, setWanted] = useState(false);
	// The engine failed to start: the textarea stays for good, as it does when the chunk does not load.
	const [failed, setBroken] = useState(false);
	const broken = implementation === "textarea" || failed;
	const focusOnSwap = useRef(false);
	const [link, setLink] = useState<{ href: string; isLink: boolean } | null>(null);
	const [pasted, setPasted] = useState<{ asText: () => void } | null>(null);

	// Ask for the chunk when the browser is idle (on first focus when Save-Data is on).
	useEffect(() => {
		if (wanted || Rich || broken) return;
		if (saveData()) {
			if (focused) setWanted(true);
			return;
		}
		if (typeof window.requestIdleCallback === "function") {
			const idle = window.requestIdleCallback(() => setWanted(true));
			return () => window.cancelIdleCallback(idle);
		}
		const timer = window.setTimeout(() => setWanted(true), 200);
		return () => window.clearTimeout(timer);
	}, [wanted, Rich, focused, broken]);
	useEffect(() => {
		if (!wanted || Rich || broken) return;
		let current = true;
		void loadRichField().then((loaded) => {
			if (current && loaded) setRich(() => loaded);
		});
		return () => {
			current = false;
		};
	}, [wanted, Rich, broken]);

	// The swap: only while the field is empty or out of focus, never mid-sentence. It waits for the send or the blur. A field
	// that opened with the focus (`autoFocus`, an edit with its text) is let swap until the first change: nobody has started.
	const edited = useRef(false);
	useEffect(() => {
		if (Rich && !rich && !broken && (value === "" || !focused || (autoFocus && !edited.current))) {
			focusOnSwap.current = focused;
			setRichActive(true);
		}
	}, [Rich, rich, broken, value, focused, autoFocus]);
	const changed = useCallback(
		(markdown: string) => {
			edited.current = true;
			onChange(markdown);
		},
		[onChange],
	);

	const openLink = useCallback(() => {
		const target = field.current?.linkAtSelection?.();
		if (target) setLink(target);
		else field.current?.insertLinkSyntax?.();
	}, []);

	const format = useCallback(
		(kind: FormatKind) => {
			if (kind === "link") openLink();
			else field.current?.format(kind);
		},
		[openLink],
	);

	useImperativeHandle(
		handle,
		() => ({
			focus: () => field.current?.focus(),
			replaceBeforeCaret: (length, text) => field.current?.replaceBeforeCaret(length, text),
			format,
		}),
		[format],
	);

	const common = {
		value,
		onChange: changed,
		onSubmit,
		onCaretText,
		onKeyDownCapture,
		label,
		placeholder,
		disabled,
		maxLines,
		minLines,
		maxLength,
		enter,
		autoFocus,
		aria,
		onFocusChange: setFocused,
		fieldRef: field,
	};

	const closeLink = () => {
		setLink(null);
		field.current?.focus();
	};

	return (
		<div
			data-markdown-editor=""
			data-implementation={rich && Rich ? "rich" : "textarea"}
			className={cx(
				"flex min-w-0 flex-col rounded-control border border-line bg-surface focus-within:outline-2 focus-within:outline-focus focus-within:-outline-offset-1",
				disabled && "pointer-events-none opacity-50",
				className,
			)}
		>
			{toolbar && (
				<MarkdownToolbar
					labels={labels}
					disabled={disabled === true}
					linkOpen={link !== null}
					onFormat={format}
					onNewParagraph={() => field.current?.newParagraph()}
				/>
			)}
			{link && (
				<LinkBar
					labels={labels}
					initial={link.href}
					isLink={link.isLink}
					onApply={(address) => field.current?.setLink?.(address) ?? false}
					onClose={closeLink}
				/>
			)}
			{rich && Rich ? (
				<Rich
					{...common}
					onLinkRequest={openLink}
					onLogPaste={setPasted}
					autoFocus={focusOnSwap.current}
					onUnavailable={() => {
						setBroken(true);
						setRichActive(false);
						setRich(null);
					}}
				/>
			) : (
				<TextareaMarkdownEditor {...common} />
			)}
			{pasted && (
				<p
					role="status"
					className="flex items-center gap-2 border-line border-t px-3 py-1 text-ink-muted text-xs"
				>
					<span>{labels.pasteNotice}</span>
					<Button
						type="button"
						variant="ghost"
						className="px-1.5 py-0.5 text-xs"
						onMouseDown={(event) => event.preventDefault()}
						onClick={() => {
							pasted.asText();
							setPasted(null);
						}}
					>
						{labels.pasteAsText}
					</Button>
				</p>
			)}
		</div>
	);
}
