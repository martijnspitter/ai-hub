import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { mentionStarted } from "../../store/drafts.slice";
import { StartMentionCommand, startMentionHandler } from "../start-mention.command";

describe("StartMentionCommand handler", () => {
	it("is a local command that dispatches mentionStarted exactly once", () => {
		const command = StartMentionCommand({ scope: "c1" });
		expect(command).toMatchObject({ type: "start_mention", kind: "local" });
		const dispatched: UnknownAction[] = [];
		void startMentionHandler(command, { dispatch: (action) => dispatched.push(action) });
		expect(dispatched).toEqual([mentionStarted({ scope: "c1" })]);
	});
});
