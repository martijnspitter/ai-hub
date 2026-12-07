import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { meRefreshed } from "@/core/store/session";
import type { ISessionAdapter } from "../../adapters/session.adapter";
import type { Me } from "../../types/session.types";
import { createGetMeHandler, GetMeCommand } from "../get-me.command";

const me: Me = {
	user: {
		id: "usr_anna",
		handle: "anna",
		display_name: "Anna",
		email: "anna@acme.test",
		role: "member",
		version: 4,
		created_at: "2026-12-01T10:00:00Z",
	},
	agent: {
		id: "agt_anna",
		kind: "personal",
		handle: "anna/agent",
		display_name: "Anna's agent",
		created_at: "2026-12-01T10:00:00Z",
	},
	acting_as: { type: "user", id: "usr_anna", handle: "anna", display_name: "Anna" },
};

describe("GetMeCommand handler", () => {
	it("is the remote get_me command", () => {
		expect(GetMeCommand()).toMatchObject({ type: "get_me", kind: "remote" });
	});

	it("dispatches meRefreshed exactly once", async () => {
		const dispatched: UnknownAction[] = [];
		const adapter: ISessionAdapter = {
			getBootstrap: async () => null,
			createDevSession: async () => {},
			deleteSession: async () => {},
			getMe: async () => me,
			setMe: () => Promise.reject(new Error("unused")),
		};
		await createGetMeHandler(adapter)(GetMeCommand(), { dispatch: (a) => dispatched.push(a) });
		expect(dispatched).toEqual([meRefreshed(me)]);
	});
});
