import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { withIdempotencyKey } from "@/core/commands/command";
import type { ISessionAdapter } from "../../adapters/session.adapter";
import { createSetMeHandler, SetMeCommand } from "../set-me.command";

describe("SetMeCommand handler", () => {
	it("is the remote set_me command", () => {
		expect(SetMeCommand({ displayName: "Anna", version: 1 })).toMatchObject({
			type: "set_me",
			kind: "remote",
		});
	});

	it("sends the name with its version and key, and dispatches nothing (user.profile_updated changes the name)", async () => {
		const sent: unknown[] = [];
		const dispatched: UnknownAction[] = [];
		const adapter: ISessionAdapter = {
			getBootstrap: async () => null,
			createDevSession: async () => {},
			deleteSession: async () => {},
			getMe: () => Promise.reject(new Error("unused")),
			setMe: async (displayName, version, key) => {
				sent.push({ displayName, version, key });
			},
		};
		await createSetMeHandler(adapter)(
			withIdempotencyKey(SetMeCommand({ displayName: "Anna de Vries", version: 3 }), "k1"),
			{ dispatch: (action) => dispatched.push(action) },
		);
		expect(sent).toEqual([{ displayName: "Anna de Vries", version: 3, key: "k1" }]);
		expect(dispatched).toHaveLength(0);
	});
});
