import { type ComponentProps, useLayoutEffect, useRef } from "react";

export interface TextareaProps extends ComponentProps<"textarea"> {
	/**
	 * Focus and put the caret here once `value` has rendered (e.g. after a completed mention); null leaves the caret
	 * where the person put it.
	 */
	readonly caret?: number | null;
	/** Grow with the text, up to the textarea's `max-height`; it scrolls beyond that. */
	readonly grow?: boolean;
}

/** A controlled textarea whose caret can be placed after the value changes and which can grow with its text. */
export function Textarea({ caret = null, grow = false, value, ...props }: TextareaProps) {
	const ref = useRef<HTMLTextAreaElement>(null);

	useLayoutEffect(() => {
		const element = ref.current;
		if (caret !== null && element && element.value === value) {
			element.focus();
			element.setSelectionRange(caret, caret);
		}
	}, [caret, value]);

	useLayoutEffect(() => {
		const element = ref.current;
		if (!grow || !element || element.value !== value) {
			return;
		}
		// Measure from the natural height; min-height and max-height (CSS) bound the result.
		element.style.height = "auto";
		element.style.height = `${element.scrollHeight + element.offsetHeight - element.clientHeight}px`;
	}, [grow, value]);

	return <textarea ref={ref} value={value} {...props} />;
}
