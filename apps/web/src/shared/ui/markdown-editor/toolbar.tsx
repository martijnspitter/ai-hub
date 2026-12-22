import { type KeyboardEvent, useRef, useState } from "react";
import { formatBinding } from "@/shared/lib/chord";
import { isMacPlatform } from "@/shared/lib/platform";
import type { IconName } from "../icon";
import { IconButton } from "../icon-button";
import { ScrollArea } from "../scroll-area";
import type { FormatKind } from "./format";
import type { MarkdownEditorLabels } from "./types";

type Item =
	| { readonly kind: FormatKind; readonly icon: IconName; readonly keys?: string }
	| { readonly kind: "newParagraph"; readonly icon: IconName; readonly keys?: undefined };

const items: readonly Item[] = [
	{ kind: "bold", icon: "bold", keys: "mod+b" },
	{ kind: "italic", icon: "italic", keys: "mod+i" },
	{ kind: "strike", icon: "strikethrough", keys: "mod+shift+x" },
	{ kind: "code", icon: "code", keys: "mod+e" },
	{ kind: "link", icon: "link", keys: "mod+shift+k" },
	{ kind: "bulletList", icon: "list", keys: "mod+alt+l" },
	{ kind: "orderedList", icon: "listOrdered", keys: "mod+alt+o" },
	{ kind: "quote", icon: "quote", keys: "mod+alt+q" },
	{ kind: "codeBlock", icon: "codeBlock", keys: "mod+alt+c" },
	{ kind: "newParagraph", icon: "newParagraph" },
];

export interface MarkdownToolbarProps {
	readonly labels: MarkdownEditorLabels;
	readonly disabled: boolean;
	/** The link button's state: the link bar is open. */
	readonly linkOpen: boolean;
	readonly onFormat: (kind: FormatKind) => void;
	readonly onNewParagraph: () => void;
}

/**
 * The formatting toolbar (ADR-0040 decision 6): every shortcut has a button, and keys stay a shortcut, never the only way.
 * One tab stop, arrow keys move along it; the buttons never take the focus from the field (the selection stays). On a
 * phone it scrolls sideways and its buttons are 44px.
 */
export function MarkdownToolbar({
	labels,
	disabled,
	linkOpen,
	onFormat,
	onNewParagraph,
}: MarkdownToolbarProps) {
	const [active, setActive] = useState(0);
	const list = useRef<HTMLDivElement>(null);
	const mac = isMacPlatform();

	const move = (event: KeyboardEvent<HTMLDivElement>) => {
		const step = event.key === "ArrowRight" ? 1 : event.key === "ArrowLeft" ? -1 : 0;
		if (step === 0 && event.key !== "Home" && event.key !== "End") return;
		const buttons = [...(list.current?.querySelectorAll("button") ?? [])].filter((button) =>
			button.checkVisibility(),
		);
		const current = buttons.indexOf(document.activeElement as HTMLButtonElement);
		const next =
			event.key === "Home"
				? 0
				: event.key === "End"
					? buttons.length - 1
					: (current + step + buttons.length) % buttons.length;
		event.preventDefault();
		setActive(next);
		buttons[next]?.focus();
	};

	return (
		<ScrollArea
			axis="x"
			className="shrink-0 max-md:order-last max-md:border-line max-md:border-t md:border-line md:border-b"
			viewportClassName="flex items-center gap-0.5 px-1.5 py-1"
		>
			<div
				ref={list}
				role="toolbar"
				aria-label={labels.toolbar}
				aria-orientation="horizontal"
				onKeyDown={move}
				className="flex items-center gap-0.5"
			>
				{items.map((item, index) => {
					const label = labels[item.kind];
					const hint = item.keys ? `${label} · ${formatBinding(item.keys, mac).join("")}` : label;
					const button = (
						<IconButton
							key={item.kind}
							icon={item.icon}
							label={label}
							hint={hint}
							disabled={disabled}
							tabIndex={index === active ? 0 : -1}
							{...(item.kind === "link" ? { pressed: linkOpen } : {})}
							// A click must not move the focus out of the field: that would drop the selection a command is about.
							onMouseDown={(event) => event.preventDefault()}
							onFocus={() => setActive(index)}
							onClick={() =>
								item.kind === "newParagraph" ? onNewParagraph() : onFormat(item.kind)
							}
						/>
					);
					// A keyboard with no `⇧↵` (a phone) needs the button; one with it does not.
					return item.kind === "newParagraph" ? (
						<span key={item.kind} className="hidden max-md:contents pointer-coarse:contents">
							{button}
						</span>
					) : (
						button
					);
				})}
			</div>
		</ScrollArea>
	);
}
