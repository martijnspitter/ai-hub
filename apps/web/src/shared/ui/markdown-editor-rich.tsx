// The rich field of the Markdown editor (ADR-0040 decisions 1 and 5): Milkdown on ProseMirror, loaded as its own chunk by
// `markdown-editor.tsx` (a dynamic import, like Mermaid and Shiki), so none of it is in the main bundle.
import { useEffect, useImperativeHandle, useLayoutEffect, useRef, useState } from "react";
import type { RichCallbacks, RichEditor } from "./markdown-editor/rich";
import { createRichEditor } from "./markdown-editor/rich";
import type { AriaAttributes, RichFieldProps } from "./markdown-editor/types";
import { ScrollArea } from "./scroll-area";

const noop = () => undefined;

/** What a person put the focus on: a field or a control. Anything else (a dialog's popup, the page) is not a choice. */
const takesFocus =
	"input, textarea, select, button, a[href], [contenteditable='true'], [tabindex]:not([tabindex='-1'])";

/**
 * Focus the editor that has just taken the place of a focused textarea, and keep it for a few frames. A dialog's focus manager
 * moves the focus to its popup when the textarea it holds is removed, and does so a frame later, after the editor has taken
 * it: so for a moment the editor takes it back from whatever is not a field or a control. Returns what stops it.
 */
function focusAfterSwap(editor: RichEditor, root: HTMLElement): () => void {
	editor.focus(true);
	let frames = 4;
	let frame = 0;
	const look = () => {
		const active = document.activeElement;
		if (
			!root.contains(active) &&
			(active === null || active === document.body || !active.matches(takesFocus))
		) {
			editor.focus();
		}
		if (--frames > 0) frame = requestAnimationFrame(look);
	};
	frame = requestAnimationFrame(look);
	return () => cancelAnimationFrame(frame);
}

/** Puts the aria props on the editable element, and takes off what an earlier render put there. */
function applyAttributes(
	element: HTMLElement,
	applied: Set<string>,
	attributes: Record<string, string | boolean | undefined>,
) {
	for (const name of applied) {
		if (!(name in attributes) || attributes[name] === undefined) element.removeAttribute(name);
	}
	applied.clear();
	for (const [name, value] of Object.entries(attributes)) {
		if (value === undefined) continue;
		element.setAttribute(name, String(value));
		applied.add(name);
	}
}

const ariaOf = (
	aria: AriaAttributes | undefined,
	label: string,
	placeholder: string | undefined,
	disabled: boolean,
) => ({
	"aria-label": label,
	"aria-multiline": "true",
	...(placeholder ? { "aria-placeholder": placeholder } : {}),
	...(disabled ? { "aria-disabled": "true" } : {}),
	...(aria ?? {}),
});

/** The rich field: the same props as the textarea's, a contenteditable behind them. */
export function RichMarkdownField({
	value,
	onChange,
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
	aria,
	onFocusChange,
	fieldRef,
	onLinkRequest,
	onLogPaste,
	autoFocus,
	onUnavailable,
}: RichFieldProps) {
	const root = useRef<HTMLDivElement>(null);
	const editor = useRef<RichEditor | null>(null);
	const applied = useRef(new Set<string>());
	const [ready, setReady] = useState(false);

	// The functions the editor calls are read when it calls, so they may change on every render without a new editor.
	const latest = useRef({
		value,
		disabled: disabled === true,
		autoFocus,
		onLinkRequest,
		onUnavailable,
	});
	const callbacks = useRef<RichCallbacks>({
		onChange,
		onSubmit,
		onCaretText: onCaretText ?? noop,
		onKeyDownCapture: onKeyDownCapture ?? (() => false),
		onLogPaste,
		enter,
		maxLength,
	});
	useLayoutEffect(() => {
		latest.current = {
			value,
			disabled: disabled === true,
			autoFocus,
			onLinkRequest,
			onUnavailable,
		};
		callbacks.current = {
			onChange,
			onSubmit,
			onCaretText: onCaretText ?? noop,
			onKeyDownCapture: onKeyDownCapture ?? (() => false),
			onLogPaste,
			enter,
			maxLength,
		};
	});

	useEffect(() => {
		const element = root.current;
		if (!element) return;
		let cancelled = false;
		let created: RichEditor | null = null;
		let stopFocus: () => void = noop;
		createRichEditor({
			root: element,
			value: latest.current.value,
			editable: !latest.current.disabled,
			callbacks: () => callbacks.current,
			onLink: () => latest.current.onLinkRequest(),
		}).then(
			(next) => {
				if (cancelled) {
					void next.destroy();
					return;
				}
				created = next;
				editor.current = next;
				if (latest.current.autoFocus) stopFocus = focusAfterSwap(next, element);
				setReady(true);
			},
			() => {
				if (!cancelled) latest.current.onUnavailable();
			},
		);
		return () => {
			cancelled = true;
			stopFocus();
			editor.current = null;
			setReady(false);
			const toDestroy = created;
			created = null;
			if (toDestroy) void toDestroy.destroy();
		};
	}, []);

	useEffect(() => {
		if (ready) editor.current?.setMarkdown(value);
	}, [ready, value]);

	useEffect(() => {
		if (ready) editor.current?.setEditable(disabled !== true);
	}, [ready, disabled]);

	useEffect(() => {
		if (!ready || !editor.current) return;
		applyAttributes(
			editor.current.dom,
			applied.current,
			ariaOf(aria, label, placeholder, disabled === true),
		);
	}, [ready, aria, label, placeholder, disabled]);

	useImperativeHandle(
		fieldRef,
		() => ({
			focus: () => editor.current?.focus(),
			replaceBeforeCaret: (length, text) => editor.current?.replaceBeforeCaret(length, text),
			format: (kind) => editor.current?.format(kind),
			newParagraph: () => editor.current?.newParagraph(),
			linkAtSelection: () => editor.current?.linkAtSelection() ?? { href: "", isLink: false },
			setLink: (address) => editor.current?.setLink(address) ?? false,
		}),
		[],
	);

	// Focus entering and leaving the field, for the frame's swap rule (it is not a control: it only watches).
	const wrapper = useRef<HTMLDivElement>(null);
	useEffect(() => {
		const element = wrapper.current;
		if (!element) return;
		const entered = () => onFocusChange(true);
		const left = (event: FocusEvent) => {
			if (!element.contains(event.relatedTarget as Node | null)) onFocusChange(false);
		};
		element.addEventListener("focusin", entered);
		element.addEventListener("focusout", left);
		return () => {
			element.removeEventListener("focusin", entered);
			element.removeEventListener("focusout", left);
		};
	}, [onFocusChange]);

	return (
		<div ref={wrapper} className="relative">
			{value === "" && placeholder && (
				<span
					aria-hidden="true"
					className="pointer-events-none absolute top-2 left-3 text-ink-muted text-sm max-md:text-base"
				>
					{placeholder}
				</span>
			)}
			<ScrollArea
				axis="y"
				style={{ maxHeight: `calc(${maxLines}lh + 1rem)`, minHeight: `calc(${minLines}lh + 1rem)` }}
				viewportClassName="px-3 py-2 text-sm max-md:text-base"
			>
				<div ref={root} data-markdown-field="rich" />
			</ScrollArea>
		</div>
	);
}
