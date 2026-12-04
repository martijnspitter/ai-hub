// Key chords as strings (`g i`, `mod+k`, `escape`, `?`): the grammar every keybinding uses. `mod` is the command key
// or the control key, whichever the person pressed. Pure: the engine and the help overlay build on it.

/** The parts of a `KeyboardEvent` a chord needs. */
export interface KeyEventLike {
	readonly key: string;
	readonly metaKey: boolean;
	readonly ctrlKey: boolean;
	readonly altKey: boolean;
	readonly shiftKey: boolean;
}

const modifierOrder = ["mod", "alt", "shift"] as const;
const modifierKeys = new Set(["meta", "control", "alt", "shift", "altgraph", "os"]);
const keyNames: Readonly<Record<string, string>> = { " ": "space" };

function normalizeKey(key: string): string {
	return keyNames[key] ?? key.toLowerCase();
}

function normalizeChord(chord: string): string {
	// A chord's key may itself be `+`: split on a plus that isn't the whole chord or the trailing key.
	const parts =
		chord.length > 1 && chord.endsWith("+")
			? [...chord.slice(0, -2).split("+"), "+"]
			: chord.split("+");
	const key = parts.at(-1) ?? "";
	const modifiers = parts.slice(0, -1).map((part) => part.toLowerCase());
	const unknown = modifiers.filter((m) => !(modifierOrder as readonly string[]).includes(m));
	if (key === "" || unknown.length > 0 || modifierKeys.has(key.toLowerCase())) {
		throw new Error(
			`keybinding: "${chord}" is not a chord (a key, with mod+, alt+ or shift+ before it)`,
		);
	}
	const ordered = modifierOrder.filter((m) => modifiers.includes(m));
	return [...ordered, normalizeKey(key)].join("+");
}

/** `"g i"` → `["g", "i"]`: the chords to press one after the other. Throws on anything that is not a binding. */
export function parseBinding(binding: string): string[] {
	const chords = binding.trim().split(/\s+/).filter(Boolean);
	if (chords.length === 0) {
		throw new Error("keybinding: a binding needs at least one chord");
	}
	return chords.map(normalizeChord);
}

/** The chord a key press is, or null for a lone modifier. Shift is named only with a letter (`shift+x`, but `?`). */
export function chordOf(event: KeyEventLike): string | null {
	if (modifierKeys.has(event.key.toLowerCase())) {
		return null;
	}
	const key = normalizeKey(event.key);
	const modifiers: string[] = [];
	if (event.metaKey || event.ctrlKey) {
		modifiers.push("mod");
	}
	if (event.altKey) {
		modifiers.push("alt");
	}
	const isLetter = key.length === 1 && key.toLowerCase() !== key.toUpperCase();
	if (event.shiftKey && (isLetter || key.length > 1)) {
		modifiers.push("shift");
	}
	return [...modifiers, key].join("+");
}

const keyLabels: Readonly<Record<string, string>> = {
	escape: "Esc",
	enter: "Enter",
	space: "Space",
	arrowup: "↑",
	arrowdown: "↓",
	arrowleft: "←",
	arrowright: "→",
};

/** A binding as its key caps: one entry per chord (`["G", "I"]`, `["Ctrl K"]`, on a Mac `["⌘K"]`). */
export function formatBinding(binding: string, mac: boolean): string[] {
	return parseBinding(binding).map((chord) => {
		const parts = chord.split("+");
		const key = parts.at(-1) ?? "";
		const label = keyLabels[key] ?? key.toUpperCase();
		const modifiers = parts.slice(0, -1);
		if (mac) {
			const symbols = { mod: "⌘", alt: "⌥", shift: "⇧" } as const;
			return modifiers.map((m) => symbols[m as keyof typeof symbols]).join("") + label;
		}
		const names = { mod: "Ctrl", alt: "Alt", shift: "Shift" } as const;
		return [...modifiers.map((m) => names[m as keyof typeof names]), label].join(" ");
	});
}
