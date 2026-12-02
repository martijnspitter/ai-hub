import { type ComponentProps, useLayoutEffect, useRef } from "react";

export interface TextareaProps extends ComponentProps<"textarea"> {
	/**
	 * Focus and put the caret here once `value` has rendered (e.g. after a completed mention); null leaves the caret
	 * where the person put it.
	 */
	readonly caret?: number | null;
}

/** A controlled textarea whose caret can be placed after the value changes. */
export function Textarea({ caret = null, value, ...props }: TextareaProps) {
	const ref = useRef<HTMLTextAreaElement>(null);

	useLayoutEffect(() => {
		const element = ref.current;
		if (caret !== null && element && element.value === value) {
			element.focus();
			element.setSelectionRange(caret, caret);
		}
	}, [caret, value]);

	return <textarea ref={ref} value={value} {...props} />;
}
