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
