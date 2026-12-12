import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { NeedsThreadCommand, needsThreadHandler } from "../needs-thread.command";

describe("NeedsThreadCommand handler", () => {
	it("raises one notice that a command needs a thread", async () => {
		const dispatched: UnknownAction[] = [];
		await needsThreadHandler(NeedsThreadCommand(), { dispatch: (a) => dispatched.push(a) });
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toMatchObject({
			payload: { failure: { code: "command_needs_thread" } },
		});
	});
});
