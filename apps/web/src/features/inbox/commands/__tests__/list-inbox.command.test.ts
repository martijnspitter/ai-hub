import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { HubUnreachable } from "@/core/adapters/hub-api.adapter";
import type { IInboxAdapter } from "../../adapters/inbox.adapter";
import { inboxLoaded } from "../../store/inbox.slice";
import { createListInboxHandler, ListInboxCommand } from "../list-inbox.command";

function run(listInbox: IInboxAdapter["listInbox"]) {
	const dispatched: UnknownAction[] = [];
	const adapter: IInboxAdapter = {
		listInbox,
		completeInboxItem: () => Promise.reject(new Error("not used")),
		markThreadRead: () => Promise.reject(new Error("not used")),
		answerAsk: () => Promise.reject(new Error("not used")),
	};
	const result = createListInboxHandler(adapter)(ListInboxCommand(), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("ListInboxCommand handler", () => {
	it("is the remote list_inbox command", () => {
		expect(ListInboxCommand()).toMatchObject({ type: "list_inbox", kind: "remote" });
	});

	it("dispatches the items exactly once", async () => {
		const { result, dispatched } = run(async () => []);
		await result;
		expect(dispatched).toEqual([inboxLoaded([])]);
	});

	it("dispatches nothing when the hub is unreachable", async () => {
		const unreachable = new HubUnreachable(new TypeError("Failed to fetch"));
		const { result, dispatched } = run(() => Promise.reject(unreachable));
		await expect(result).rejects.toBe(unreachable);
		expect(dispatched).toHaveLength(0);
	});
});
