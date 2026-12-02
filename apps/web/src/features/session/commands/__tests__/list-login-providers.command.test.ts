import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { ILoginAdapter } from "../../adapters/login.adapter";
import { loginProvidersReceived } from "../../store/session.slice";
import {
	createListLoginProvidersHandler,
	ListLoginProvidersCommand,
} from "../list-login-providers.command";

describe("ListLoginProvidersCommand handler", () => {
	it("is the remote list_login_providers command", () => {
		expect(ListLoginProvidersCommand()).toMatchObject({
			type: "list_login_providers",
			kind: "remote",
		});
	});

	it("dispatches the provider ids exactly once and returns the providers", async () => {
		const providers = [
			{ id: "dev", name: "Dev login" },
			{ id: "google", name: "Google" },
		];
		const adapter: ILoginAdapter = {
			listLoginProviders: async () => providers,
			takeLoginError: () => null,
		};
		const dispatched: UnknownAction[] = [];

		const result = await createListLoginProvidersHandler(adapter)(ListLoginProvidersCommand(), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(result).toEqual(providers);
		expect(dispatched).toEqual([loginProvidersReceived(["dev", "google"])]);
	});
});
