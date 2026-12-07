import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { threadSessionsLoaded } from "../../store/agent.slice";
import type { AgentSession } from "../../types/agent.types";
import {
	createListThreadSessionsHandler,
	ListThreadSessionsCommand,
} from "../list-thread-sessions.command";

const session: AgentSession = {
	id: "ses_1",
	agentId: "agt_me",
	runnerId: "run_1",
	threadId: "msg_1",
	harness: "claude-code",
	mode: "talk",
	state: "idle",
	holder: null,
	heldUntil: null,
	repo: null,
	note: null,
	createdAt: "2026-12-01T10:00:00Z",
	updatedAt: "2026-12-01T10:01:00Z",
};

describe("ListThreadSessionsCommand handler", () => {
	it("is the remote list_thread_sessions command", () => {
		expect(ListThreadSessionsCommand()).toMatchObject({
			type: "list_thread_sessions",
			kind: "remote",
		});
	});

	it("dispatches the sessions exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createListThreadSessionsHandler({
			getAgentPresence: () => Promise.reject(new Error("unused")),
			listRunners: async () => [],
			listThreadSessions: async () => [session],
			listWakeGrants: async () => [],
			revokeWakeGrant: async () => {},
		});
		await expect(
			handler(ListThreadSessionsCommand(), { dispatch: (a) => dispatched.push(a) }),
		).resolves.toEqual([session]);
		expect(dispatched).toEqual([threadSessionsLoaded([session])]);
	});
});
