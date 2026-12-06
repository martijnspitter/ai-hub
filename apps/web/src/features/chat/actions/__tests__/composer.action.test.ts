import { describe, expect, it } from "vitest";
import { contextOf } from "@/core/actions/action";
import { composerActions } from "../composer.action";

describe("composer.mention", () => {
	const mention = composerActions[0];

	it("starts a mention in the published composer's draft", () => {
		expect(mention?.where).toBe("composer");
		expect(mention?.command(contextOf({ scope: "c1" }))).toMatchObject({
			type: "start_mention",
			payload: { scope: "c1" },
		});
	});

	it("does nothing without a composer", () => {
		expect(mention?.command(contextOf({}))).toBeNull();
	});
});
