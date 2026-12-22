import {
	type ChangeEvent,
	type KeyboardEvent,
	useCallback,
	useImperativeHandle,
	useRef,
	useState,
} from "react";
import { isMacPlatform } from "@/shared/lib/platform";
import { Textarea } from "../textarea";
import {
	applyFormat,
	caretText,
	continueBlock,
	type FormatKind,
	inOpenFence,
	replaceBeforeCaret,
	type TextState,
} from "./format";
import type { FieldProps } from "./types";

/** The shortcuts of decision 6 the textarea runs itself. */
function formatOf(event: KeyboardEvent, mac: boolean): FormatKind | null {
	const mod = mac ? event.metaKey : event.ctrlKey;
	if (!mod || (mac ? event.ctrlKey : event.metaKey)) return null;
	const key = event.key.toLowerCase();
	if (event.altKey) {
		if (event.shiftKey) return null;
		return (
			({ KeyC: "codeBlock", KeyL: "bulletList", KeyO: "orderedList", KeyQ: "quote" } as const)[
				event.code as "KeyC"
			] ?? null
		);
	}
	if (event.shiftKey) return key === "x" ? "strike" : key === "k" ? "link" : null;
	return key === "b" ? "bold" : key === "i" ? "italic" : key === "e" ? "code" : null;
}

/**
 * The first implementation, and the fallback of the fallback (ADR-0040 decision 5): today's textarea, plus the same
 * formatting commands inserting Markdown around the selection. The text a person typed is already the Markdown.
 */
export function TextareaMarkdownEditor({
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
	autoFocus,
	aria,
	onFocusChange,
	fieldRef,
}: FieldProps) {
	const element = useRef<HTMLTextAreaElement>(null);
	const [caret, setCaret] = useState<number | null>(null);
	const mac = isMacPlatform();

	const stateOf = useCallback(
		(): TextState => ({
			value: element.current?.value ?? value,
			start: element.current?.selectionStart ?? value.length,
			end: element.current?.selectionEnd ?? value.length,
		}),
		[value],
	);
	const apply = useCallback(
		(next: TextState) => {
			setCaret(next.start === next.end ? next.start : null);
			onChange(next.value);
			onCaretText?.(caretText(next.value, next.start));
			// A selection survives the render: put it back once the new value is in.
			if (next.start !== next.end) {
				requestAnimationFrame(() => element.current?.setSelectionRange(next.start, next.end));
			}
		},
		[onChange, onCaretText],
	);
	const report = useCallback(() => {
		const textarea = element.current;
		if (textarea && onCaretText) onCaretText(caretText(textarea.value, textarea.selectionStart));
	}, [onCaretText]);

	useImperativeHandle(
		fieldRef,
		() => ({
			focus: () => element.current?.focus(),
			replaceBeforeCaret: (length, text) => apply(replaceBeforeCaret(stateOf(), length, text)),
			format: (kind) => {
				element.current?.focus();
				apply(applyFormat(kind, stateOf()));
			},
			newParagraph: () => {
				element.current?.focus();
				apply(continueBlock(stateOf()));
			},
			insertLinkSyntax: () => {
				element.current?.focus();
				apply(applyFormat("link", stateOf()));
			},
		}),
		[apply, stateOf],
	);

	const onKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
		if (onKeyDownCapture?.(event.nativeEvent)) {
			event.preventDefault();
			return;
		}
		// A composition owns its keys; `↵` only confirms it.
		if (event.nativeEvent.isComposing || event.keyCode === 229) return;
		const kind = formatOf(event, mac);
		if (kind) {
			event.preventDefault();
			apply(applyFormat(kind, stateOf()));
			return;
		}
		if (event.key !== "Enter" || event.altKey) return;
		const mod = mac ? event.metaKey : event.ctrlKey;
		// `⌘⇧↵` is the action of Send later: the key listener of the app takes it.
		if (mod && event.shiftKey) return;
		if (mod) {
			event.preventDefault();
			onSubmit();
		} else if (event.shiftKey) {
			event.preventDefault();
			apply(continueBlock(stateOf()));
		} else {
			const { value: text, start } = stateOf();
			// An open fence takes the line; everywhere else `↵` sends, or in a form continues the block.
			if (inOpenFence(text, start)) return;
			event.preventDefault();
			if (enter === "newline") apply(continueBlock(stateOf()));
			else onSubmit();
		}
	};

	return (
		<Textarea
			ref={element}
			caret={caret}
			grow
			rows={minLines}
			autoFocus={autoFocus}
			maxLength={maxLength}
			aria-label={label}
			placeholder={placeholder}
			disabled={disabled}
			value={value}
			{...(aria as Record<string, string | boolean | undefined> | undefined)}
			onChange={(event: ChangeEvent<HTMLTextAreaElement>) => {
				setCaret(null);
				onChange(event.target.value);
				onCaretText?.(caretText(event.target.value, event.target.selectionStart));
			}}
			onSelect={report}
			onKeyDown={onKeyDown}
			onFocus={() => onFocusChange(true)}
			onBlur={() => onFocusChange(false)}
			style={{ maxHeight: `calc(${maxLines}lh + 1rem)` }}
			className="min-h-12 w-full resize-none bg-transparent px-3 py-2 text-sm outline-none placeholder:text-ink-muted max-md:text-base"
		/>
	);
}
