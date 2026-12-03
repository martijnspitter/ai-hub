import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { runnersLoaded } from "../../store/agent.slice";
import type { Runner } from "../../types/agent.types";
import { createListRunnersHandler, ListRunnersCommand } from "../list-runners.command";

const runner: Runner = {
	id: "run_1",
	name: "laptop",
	presence: "idle",
	presenceChangedAt: "2026-12-01T10:00:00Z",
	harnesses: ["pi"],
	repos: ["github.com/acme/web-app"],
	isolation: { name: "none", version: "" },
};

describe("ListRunnersCommand handler", () => {
	it("is the remote list_runners command", () => {
		expect(ListRunnersCommand()).toMatchObject({ type: "list_runners", kind: "remote" });
	});

	it("dispatches the runners exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const handler = createListRunnersHandler({
			getAgentPresence: () => Promise.reject(new Error("unused")),
			listRunners: async () => [runner],
			listThreadSessions: async () => [],
			listWakeGrants: async () => [],
			revokeWakeGrant: async () => {},
		});
		await expect(
			handler(ListRunnersCommand(), { dispatch: (a) => dispatched.push(a) }),
		).resolves.toEqual([runner]);
		expect(dispatched).toEqual([runnersLoaded([runner])]);
	});
});
