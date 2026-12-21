import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { composerActions } from "../composer.action";

describe("composer.mention", () => {
	const mention = composerActions[0];

	it("starts a mention in the published composer's draft", () => {
		expect(mention?.where).toBe("composer");
		expect(mention?.command(contextOf({ scope: "c1" }))).toMatchObject({
			type: "append_to_draft",
			payload: { scope: "c1", text: "@", separator: " " },
		});
	});

	it("does nothing without a composer", () => {
		expect(mention?.command(contextOf({}))).toBeNull();
	});
});

describe("composer.quote (#752)", () => {
	const quote = composerActions.find((a) => a.id === "composer.quote");

	it("ends the published composer's draft with the quote, after a blank line", () => {
		expect(quote?.where).toBe("composer");
		expect(quote?.command(contextOf({ scope: "c1", quote: "> a finding\n\n" }))).toMatchObject({
			type: "append_to_draft",
			payload: { scope: "c1", text: "> a finding\n\n", separator: "\n\n" },
		});
		expect(quote?.command(contextOf({ quote: "> a finding" }))).toBeNull();
		expect(quote?.command(contextOf({ scope: "c1" }))).toBeNull();
	});
});

describe("message.toggleAnswer", () => {
	const toggle = composerActions.find((a) => a.id === "message.toggleAnswer");

	it("flips the draft's 'reply without answering' (#271)", () => {
		expect(toggle?.where).toBe("composer-ask");
		expect(toggle?.command(contextOf({ scope: "c1", withoutAnswer: "false" }))).toMatchObject({
			type: "change_draft",
			payload: { scope: "c1", change: { withoutAnswer: true } },
		});
		expect(toggle?.command(contextOf({ scope: "c1", withoutAnswer: "true" }))).toMatchObject({
			payload: { change: { withoutAnswer: false } },
		});
		expect(toggle?.command(contextOf({}))).toBeNull();
	});
});

describe("the format actions (ADR-0040 decision 6)", () => {
	const formats: [string, string, string][] = [
		["composer.bold", "bold", "mod+b"],
		["composer.italic", "italic", "mod+i"],
		["composer.code", "code", "mod+e"],
		["composer.strike", "strike", "mod+shift+x"],
		["composer.link", "link", "mod+shift+k"],
		["composer.bulletList", "bulletList", "mod+alt+l"],
		["composer.orderedList", "orderedList", "mod+alt+o"],
		["composer.blockquote", "quote", "mod+alt+q"],
		["composer.codeBlock", "codeBlock", "mod+alt+c"],
	];

	it.each(formats)("%s formats the published composer's draft as %s, on %s", (id, kind, key) => {
		const action = composerActions.find((a) => a.id === id);
		expect(action?.where).toBe("composer");
		expect(action?.group).toBe("composer");
		expect(action?.keybinding).toBe(key);
		expect(action?.whileTyping).toBe("composer");
		expect(action?.command(contextOf({ scope: "c1" }))).toMatchObject({
			type: "format_draft",
			payload: { scope: "c1", kind },
		});
		expect(action?.command(contextOf({}))).toBeNull();
	});

	it("keeps `composer.quote` for quoting a command's result, not the block quote", () => {
		expect(composerActions.filter((a) => a.id === "composer.quote")).toHaveLength(1);
	});
});
