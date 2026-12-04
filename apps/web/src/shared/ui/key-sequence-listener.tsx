import { useEffect, useRef } from "react";
import { chordOf } from "../lib/chord";

/** What the handler says about the keys pressed so far: they run something, may start a binding, or mean nothing. */
export type SequenceResult = "match" | "prefix" | "none";

export interface KeySequenceListenerProps {
	/** Called with the chords pressed so far (`["g", "i"]`) and whether the person is typing in a field. */
	readonly onSequence: (sequence: readonly string[], typing: boolean) => SequenceResult;
}

/** How long the keys of a sequence may be apart. */
const sequenceTimeoutMs = 1500;

function isEditable(target: EventTarget | null): boolean {
	return (
		target instanceof HTMLElement &&
		(target.isContentEditable || ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName))
	);
}

/** Something that already does its own thing on `enter` (a link, a button): the key is theirs, not a binding. */
function activatesOnEnter(target: EventTarget | null): boolean {
	return (
		target instanceof HTMLElement &&
		(["A", "BUTTON", "SUMMARY"].includes(target.tagName) ||
			["button", "link", "menuitem", "option", "tab", "checkbox", "switch"].includes(
				target.getAttribute("role") ?? "",
			))
	);
}

/**
 * Page-wide keys while mounted: turns key presses into chords and keeps the sequence being typed (`g` then `i`),
 * leaving what they mean to `onSequence`. Keys something else already handled, composition and lone modifiers are
 * ignored. A match swallows the key press. Renders nothing.
 */
export function KeySequenceListener({ onSequence }: KeySequenceListenerProps) {
	// The latest handler, so a new function on every render doesn't re-subscribe (and the sequence survives it).
	const latest = useRef(onSequence);
	latest.current = onSequence;
	const pending = useRef<string[]>([]);
	useEffect(() => {
		let timer: ReturnType<typeof setTimeout> | undefined;
		const reset = () => {
			pending.current = [];
			clearTimeout(timer);
		};
		const onKeyDown = (event: KeyboardEvent) => {
			const chord = chordOf(event);
			if (chord === null || event.defaultPrevented || event.isComposing) {
				return;
			}
			if (chord === "enter" && activatesOnEnter(event.target)) {
				return;
			}
			const typing = isEditable(event.target);
			let result = latest.current([...pending.current, chord], typing);
			let sequence = [...pending.current, chord];
			if (result === "none" && pending.current.length > 0) {
				// The key broke the sequence: it may still be a binding of its own.
				sequence = [chord];
				result = latest.current(sequence, typing);
			}
			clearTimeout(timer);
			if (result === "prefix") {
				pending.current = sequence;
				timer = setTimeout(reset, sequenceTimeoutMs);
				return;
			}
			pending.current = [];
			if (result === "match") {
				event.preventDefault();
			}
		};
		document.addEventListener("keydown", onKeyDown);
		return () => {
			document.removeEventListener("keydown", onKeyDown);
			reset();
		};
	}, []);
	return null;
}
