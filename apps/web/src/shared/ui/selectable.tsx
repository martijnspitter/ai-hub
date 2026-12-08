import { type ComponentProps, type MouseEvent, useEffect, useRef } from "react";
import { cx } from "../lib/cx";
import { Icon } from "./icon";

export interface SelectableProps extends ComponentProps<"li"> {
	/** Whether this item is the one the list's selection model has selected. */
	readonly selected: boolean;
	/** Focus or a click arrived inside the item: the list's selection should follow it. */
	readonly onSelect: () => void;
	/** Move DOM focus to the item and scroll it into view when it becomes selected (default). Off for static specimens. */
	readonly follow?: boolean;
	/** Makes the whole row a pointer target (#552): a plain click on it, outside its interactive children, calls this. */
	readonly onOpen?: () => void;
	/** Where the row leads: `⌘`/`ctrl`-click and a middle click open it in a new tab. Pair it with a real link in the row. */
	readonly openHref?: string;
	/** A subtle "Open thread" hint, shown on hover and selection (the caller passes the words). */
	readonly openLabel?: string;
}

/** What does its own thing when clicked, so a click on it (or inside it) never opens the row. */
const INTERACTIVE =
	"a,button,input,select,textarea,summary,label,[contenteditable=true],[role=button],[role=link],[role=checkbox],[role=switch],[role=menuitem],[role=tab],[data-no-row-open]";

/** Two clicks of a double click arrive within this; the row opens only once it's clear the click is a single one. */
const SINGLE_CLICK_MS = 220;

function selectedTextIn(element: HTMLElement): boolean {
	const selection = window.getSelection();
	if (!selection || selection.isCollapsed || selection.toString() === "") {
		return false;
	}
	return element.contains(selection.anchorNode) || element.contains(selection.focusNode);
}

function onInteractive(event: MouseEvent<HTMLElement>): boolean {
	const target = event.target;
	if (!(target instanceof Element)) {
		return false;
	}
	const hit = target.closest(INTERACTIVE);
	return hit !== null && event.currentTarget.contains(hit);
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
	onOpen,
	openHref,
	openLabel,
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
	const timer = useRef<ReturnType<typeof setTimeout> | null>(null);
	const cancelOpen = () => {
		if (timer.current !== null) {
			clearTimeout(timer.current);
			timer.current = null;
		}
	};
	useEffect(
		() => () => {
			if (timer.current !== null) {
				clearTimeout(timer.current);
			}
		},
		[],
	);
	const openInNewTab = () => {
		if (openHref) {
			window.open(openHref, "_blank", "noopener");
		}
	};
	const whole = onOpen
		? {
				onClick: (event: MouseEvent<HTMLLIElement>) => {
					if (event.defaultPrevented || onInteractive(event) || event.shiftKey || event.altKey) {
						return;
					}
					if (event.metaKey || event.ctrlKey) {
						openInNewTab();
						return;
					}
					cancelOpen();
					const element = event.currentTarget;
					// A second or third click (a word or line selection) is not an open.
					if (event.detail > 1 || selectedTextIn(element)) {
						return;
					}
					timer.current = setTimeout(() => {
						timer.current = null;
						if (!selectedTextIn(element)) {
							onOpen();
						}
					}, SINGLE_CLICK_MS);
				},
				onAuxClick: (event: MouseEvent<HTMLLIElement>) => {
					if (event.button === 1 && !onInteractive(event)) {
						event.preventDefault();
						openInNewTab();
					}
				},
			}
		: {};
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
				onOpen && "group/row relative cursor-pointer",
				"outline-none focus-visible:outline-2 focus-visible:outline-focus focus-visible:-outline-offset-2",
				className,
			)}
			{...whole}
			{...props}
		>
			{children}
			{onOpen && openLabel && (
				<span
					aria-hidden="true"
					className="pointer-events-none absolute right-2 bottom-3 flex items-center gap-0.5 text-ink-muted text-xs opacity-0 group-hover/row:opacity-100 group-data-[selected=true]/row:opacity-100"
				>
					{openLabel}
					<Icon name="chevronRight" />
				</span>
			)}
		</li>
	);
}
