import { useEffect, useRef } from "react";

export interface KeyboardShortcutsProps {
	/** Handlers by `KeyboardEvent.key` (`"["`, `"Escape"`), active while this is mounted. */
	readonly keys: Readonly<Record<string, () => void>>;
}

/** Typing into a field (or anything editable) never triggers a shortcut. */
function isEditable(target: EventTarget | null): boolean {
	return (
		target instanceof HTMLElement &&
		(target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName))
	);
}

/**
 * Page-wide single-key shortcuts while mounted. Keys with a modifier, keys typed into a field and keys something else
 * already handled are left alone. Renders nothing.
 */
export function KeyboardShortcuts({ keys }: KeyboardShortcutsProps) {
	// The latest handlers, so a new `keys` object on every render doesn't re-subscribe.
	const latest = useRef(keys);
	latest.current = keys;
	useEffect(() => {
		const onKeyDown = (event: KeyboardEvent) => {
			const handler = latest.current[event.key];
			if (
				!handler ||
				event.defaultPrevented ||
				event.isComposing ||
				event.metaKey ||
				event.ctrlKey ||
				event.altKey ||
				isEditable(event.target)
			) {
				return;
			}
			event.preventDefault();
			handler();
		};
		document.addEventListener("keydown", onKeyDown);
		return () => document.removeEventListener("keydown", onKeyDown);
	}, []);
	return null;
}
