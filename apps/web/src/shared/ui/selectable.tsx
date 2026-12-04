import { type ComponentProps, useEffect, useRef } from "react";
import { cx } from "../lib/cx";

export interface SelectableProps extends ComponentProps<"li"> {
	/** Whether this item is the one the list's selection model has selected. */
	readonly selected: boolean;
	/** Focus or a click arrived inside the item: the list's selection should follow it. */
	readonly onSelect: () => void;
	/** Move DOM focus to the item and scroll it into view when it becomes selected (default). Off for static specimens. */
	readonly follow?: boolean;
}

/**
 * The focus primitive of every list (#222): an item that follows the list's selection. The selection model (a
 * view-scoped command) decides which item is selected; this makes it visible (`data-selected`, `aria-current`) and
 * moves DOM focus there, so a screen reader reads it and the focus ring shows, and it scrolls into view. Focus or a
 * click inside the item tells the list to select it, so the keyboard and the pointer share one selection. It never
 * steals focus from something inside the item (the button just clicked).
 */
export function Selectable({
	selected,
	onSelect,
	follow = true,
	className,
	onFocus,
	children,
	...props
}: SelectableProps) {
	const ref = useRef<HTMLLIElement>(null);
	useEffect(() => {
		const element = ref.current;
		if (!selected || !follow || !element) {
			return;
		}
		if (!element.contains(document.activeElement)) {
			element.focus({ preventScroll: true });
		}
		element.scrollIntoView?.({ block: "nearest" });
	}, [selected, follow]);
	return (
		<li
			ref={ref}
			tabIndex={-1}
			data-selected={selected}
			aria-current={selected ? "true" : undefined}
			onFocus={(event) => {
				onFocus?.(event);
				onSelect();
			}}
			className={cx(
				"outline-none focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2",
				className,
			)}
			{...props}
		>
			{children}
		</li>
	);
}
