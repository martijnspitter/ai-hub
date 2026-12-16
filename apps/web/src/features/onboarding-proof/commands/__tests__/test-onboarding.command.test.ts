import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import { createTestOnboardingHandler, TestOnboardingCommand } from "../test-onboarding.command";

describe("TestOnboardingCommand handler", () => {
	it("sends the message with the command's key and dispatches nothing: the proof moves with the event stream", async () => {
		const sent: { body: string; key: string }[] = [];
		const dispatched: UnknownAction[] = [];
		const handler = createTestOnboardingHandler({
			getProof: () => Promise.reject(new Error("unused")),
			sendTestMessage: async (body, key) => {
				sent.push({ body, key });
			},
		});
		await handler(withIdempotencyKey(TestOnboardingCommand({ body: "Hello" }), "k1"), {
			dispatch: (a) => dispatched.push(a),
		});
		expect(sent).toEqual([{ body: "Hello", key: "k1" }]);
		expect(dispatched).toEqual([]);
		expect(TestOnboardingCommand({ body: "x" }).kind).toBe("remote");
	});
});
