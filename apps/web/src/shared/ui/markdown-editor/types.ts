// What the frame (`markdown-editor.tsx`) and the two fields (the textarea and the rich one) agree on.
import type { Ref } from "react";
import type { FormatKind } from "./format";

/** Translated copy for the toolbar, the link bar and the paste notice: no copy lives in `shared/ui` (ADR-0019). */
export interface MarkdownEditorLabels {
	/** The toolbar's name: "Formatting". */
	readonly toolbar: string;
	readonly bold: string;
	readonly italic: string;
	readonly code: string;
	readonly strike: string;
	readonly link: string;
	readonly bulletList: string;
	readonly orderedList: string;
	readonly quote: string;
	readonly codeBlock: string;
	/** A new paragraph, for a keyboard that has no `⇧↵` (a phone). */
	readonly newParagraph: string;
	/** The link bar's field, and its buttons. */
	readonly linkAddress: string;
	readonly linkApply: string;
	readonly linkRemove: string;
	readonly linkCancel: string;
	readonly linkInvalid: string;
	/** What a pasted log became, and the offer to undo it: "Pasted as a code block." / "Paste as text". */
	readonly pasteNotice: string;
	readonly pasteAsText: string;
}

export type AriaAttributes = Readonly<
	Partial<Record<`aria-${string}` | "role", string | boolean | undefined>>
>;

/** What both fields take; the frame owns the rest (toolbar, link bar, notice, which field is drawn). */
export interface FieldProps {
	readonly value: string;
	readonly onChange: (markdown: string) => void;
	readonly onSubmit: () => void;
	readonly onCaretText?: ((before: { text: string; atStart: boolean }) => void) | undefined;
	readonly onKeyDownCapture?: ((event: KeyboardEvent) => boolean) | undefined;
	readonly label: string;
	readonly placeholder?: string | undefined;
	readonly disabled?: boolean | undefined;
	readonly maxLines: number;
	/** The field is at least this many lines tall (2). */
	readonly minLines: number;
	/** The longest the Markdown may be (UTF-16 units, as a textarea's `maxlength` counts): an edit that goes over it is refused. */
	readonly maxLength?: number | undefined;
	/** What `↵` does: send (a chat), or continue like `⇧↵` while only `⌘↵` submits (a form). */
	readonly enter: "send" | "newline";
	/** The textarea takes the focus when it is drawn. */
	readonly autoFocus?: boolean | undefined;
	readonly aria?: AriaAttributes | undefined;
	/** Focus entered or left the field (not the toolbar): the frame swaps the textarea for the rich field only when it is out. */
	readonly onFocusChange: (focused: boolean) => void;
	readonly fieldRef: Ref<FieldHandle>;
}

/** What the rich field asks of the frame, and what the frame tells it when it is drawn in place of the textarea. */
export interface RichFieldProps extends FieldProps {
	/** `⌘⇧K` pressed in the field: open the link bar. */
	readonly onLinkRequest: () => void;
	/** A log was pasted as a code block (`asText` undoes it), or the offer ended (null). */
	readonly onLogPaste: (offer: { asText: () => void } | null) => void;
	/** The field was drawn in place of a focused textarea: take the focus once it exists. */
	readonly autoFocus: boolean;
	/** The engine could not start: the frame goes back to the textarea. */
	readonly onUnavailable: () => void;
}

/** The commands both fields run. */
export interface FieldHandle {
	focus(): void;
	replaceBeforeCaret(length: number, text: string): void;
	format(kind: Exclude<FormatKind, "link">): void;
	/** `⇧↵` as a button: a new paragraph, a new list item. */
	newParagraph(): void;
	/**
	 * The link bar: what the selection links to now. A field with no bar (the textarea) leaves it out and `format("link")`
	 * on the frame inserts the syntax instead.
	 */
	linkAtSelection?(): { href: string; isLink: boolean };
	setLink?(address: string | null): boolean;
	insertLinkSyntax?(): void;
}
