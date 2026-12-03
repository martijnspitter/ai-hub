import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { wakeGrantsLoaded } from "../../store/agent.slice";
import type { WakeGrant } from "../../types/agent.types";
import { createListWakeGrantsHandler, ListWakeGrantsCommand } from "../list-wake-grants.command";

const grant: WakeGrant = {
	id: "wgr_1",
	threadId: "msg_1",
	sender: { id: "usr_bob", handle: "bob", displayName: "Bob" },
	createdAt: "2026-12-01T10:00:00Z",
	expiresAt: "2026-12-02T10:00:00Z",
};

describe("ListWakeGrantsCommand handler", () => {
	it("is the remote list_wake_grants command", () => {
		expect(ListWakeGrantsCommand()).toMatchObject({ type: "list_wake_grants", kind: "remote" });
	});

	it("dispatches the grants exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createListWakeGrantsHandler({
			getAgentPresence: () => Promise.reject(new Error("unused")),
			listRunners: async () => [],
			listThreadSessions: async () => [],
			listWakeGrants: async () => [grant],
			revokeWakeGrant: async () => {},
		});
		await expect(
			handler(ListWakeGrantsCommand(), { dispatch: (a) => dispatched.push(a) }),
		).resolves.toEqual([grant]);
		expect(dispatched).toEqual([wakeGrantsLoaded([grant])]);
	});
});
