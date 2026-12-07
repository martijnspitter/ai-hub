import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { ISessionAdapter } from "../../adapters/session.adapter";
import type { DevLoginInput } from "../../types/session.types";
import {
	CreateDevSessionCommand,
	createCreateDevSessionHandler,
} from "../create-dev-session.command";

describe("CreateDevSessionCommand handler", () => {
	it("is the remote create_dev_session command", () => {
		expect(CreateDevSessionCommand({ email: "anna@acme.test", displayName: "" })).toMatchObject({
			type: "create_dev_session",
			kind: "remote",
		});
	});

	it("signs in through the adapter and dispatches nothing (the bootstrap brings the state)", async () => {
		const sent: DevLoginInput[] = [];
		const adapter: ISessionAdapter = {
			getBootstrap: async () => null,
			createDevSession: async (input) => {
				sent.push(input);
			},
			deleteSession: async () => {},
			getMe: () => Promise.reject(new Error("unused")),
			setMe: () => Promise.reject(new Error("unused")),
		};
		const dispatched: UnknownAction[] = [];
		const input = { email: "anna@acme.test", displayName: "Anna" };

		await createCreateDevSessionHandler(adapter)(CreateDevSessionCommand(input), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(sent).toEqual([input]);
		expect(dispatched).toHaveLength(0);
	});
});
