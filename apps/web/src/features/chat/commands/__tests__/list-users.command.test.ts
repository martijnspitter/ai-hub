import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { fakeChatAdapter } from "../../adapters/chat.adapter.fake";
import { peopleLoaded } from "../../store/snapshots";
import { createListUsersHandler, ListUsersCommand } from "../list-users.command";

describe("ListUsersCommand handler", () => {
	it("is the remote list_users command", () => {
		expect(ListUsersCommand()).toMatchObject({ type: "list_users", kind: "remote" });
	});

	it("dispatches the people exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const people = [{ id: "usr_bob", handle: "bob", displayName: "Bob" }];
		await createListUsersHandler(fakeChatAdapter({ listUsers: async () => people }))(
			ListUsersCommand(),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(dispatched).toEqual([peopleLoaded(people)]);
	});
});
