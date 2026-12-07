import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { infoRaised, noticeRaised } from "@/core/store/notices.slice";
import { CopySessionTailCommand, createCopySessionTailHandler } from "../copy-session-tail.command";

async function run(ok: boolean, runnerName: string) {
	const dispatched: UnknownAction[] = [];
	const copied: string[] = [];
	const handler = createCopySessionTailHandler({
		writeText: async (text) => {
			copied.push(text);
			return ok;
		},
	});
	const result = await handler(CopySessionTailCommand({ sessionId: "ses_1", runnerName }), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched, copied };
}

describe("CopySessionTailCommand handler", () => {
	it("copies exactly the tail command and confirms with one toast naming the runner", async () => {
		const { result, dispatched, copied } = await run(true, "anna-mbp");
		expect(result).toBe(true);
		expect(copied).toEqual(["hub session tail ses_1 --follow"]);
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toMatchObject({
			type: infoRaised.type,
			payload: { failure: { title: "Copied. Run it on anna-mbp" } },
		});
	});

	it("drops the runner when it is unknown", async () => {
		const { dispatched } = await run(true, "");
		expect(dispatched[0]).toMatchObject({ payload: { failure: { title: "Copied. Run it" } } });
	});

	it("says so when the browser refused", async () => {
		const { result, dispatched } = await run(false, "anna-mbp");
		expect(result).toBe(false);
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]?.type).toBe(noticeRaised.type);
	});
});
