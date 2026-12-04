import { describe, expect, it } from "vitest";
import { chordOf, formatBinding, parseBinding } from "../chord";

const key = (
	k: string,
	mods: Partial<Record<"meta" | "ctrl" | "alt" | "shift", boolean>> = {},
) => ({
	key: k,
	metaKey: mods.meta ?? false,
	ctrlKey: mods.ctrl ?? false,
	altKey: mods.alt ?? false,
	shiftKey: mods.shift ?? false,
});

describe("parseBinding", () => {
	it("splits a sequence into chords and normalises them", () => {
		expect(parseBinding("g i")).toEqual(["g", "i"]);
		expect(parseBinding("Mod+K")).toEqual(["mod+k"]);
		expect(parseBinding("shift+mod+k")).toEqual(["mod+shift+k"]);
		expect(parseBinding("Escape")).toEqual(["escape"]);
		expect(parseBinding("?")).toEqual(["?"]);
		expect(parseBinding("[")).toEqual(["["]);
	});

	it("rejects an empty binding and a chord without a key", () => {
		expect(() => parseBinding("")).toThrow();
		expect(() => parseBinding("mod+")).toThrow();
		expect(() => parseBinding("mod+shift")).toThrow();
	});
});

describe("chordOf", () => {
	it("names a plain key by itself", () => {
		expect(chordOf(key("g"))).toBe("g");
		expect(chordOf(key("Escape"))).toBe("escape");
		expect(chordOf(key("["))).toBe("[");
	});

	it("lets shift be implied for symbols but names it for letters", () => {
		expect(chordOf(key("?", { shift: true }))).toBe("?");
		expect(chordOf(key("X", { shift: true }))).toBe("shift+x");
	});

	it("treats the command key and the control key as mod", () => {
		expect(chordOf(key("k", { meta: true }))).toBe("mod+k");
		expect(chordOf(key("k", { ctrl: true }))).toBe("mod+k");
		expect(chordOf(key("k", { ctrl: true, alt: true }))).toBe("mod+alt+k");
	});

	it("is null for a lone modifier", () => {
		expect(chordOf(key("Shift", { shift: true }))).toBeNull();
		expect(chordOf(key("Meta", { meta: true }))).toBeNull();
	});
});

describe("formatBinding", () => {
	it("shows keys as people read them", () => {
		expect(formatBinding("g i", false)).toEqual(["G", "I"]);
		expect(formatBinding("mod+k", false)).toEqual(["Ctrl K"]);
		expect(formatBinding("mod+k", true)).toEqual(["⌘K"]);
		expect(formatBinding("escape", false)).toEqual(["Esc"]);
		expect(formatBinding("shift+x", false)).toEqual(["Shift X"]);
	});
});
