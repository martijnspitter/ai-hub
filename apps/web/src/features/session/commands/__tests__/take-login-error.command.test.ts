import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import type { ILoginAdapter } from "../../adapters/login.adapter";
import { createTakeLoginErrorHandler, TakeLoginErrorCommand } from "../take-login-error.command";

function run(code: string | null) {
	const adapter: ILoginAdapter = { listLoginProviders: async () => [], takeLoginError: () => code };
	const dispatched: UnknownAction[] = [];
	const result = createTakeLoginErrorHandler(adapter)(TakeLoginErrorCommand(), {
		dispatch: (action) => dispatched.push(action),
	});
	return { result, dispatched };
}

describe("TakeLoginErrorCommand handler", () => {
	it("is the local take_login_error command", () => {
		expect(TakeLoginErrorCommand()).toMatchObject({ type: "take_login_error", kind: "local" });
	});

	it("raises one notice for the problem code the hub sent back", () => {
		const { result, dispatched } = run("sign_in_not_allowed");

		expect(result).toBe("sign_in_not_allowed");
		expect(dispatched).toHaveLength(1);
		expect(dispatched[0]).toMatchObject({
			type: "notices/noticeRaised",
			payload: { failure: { code: "sign_in_not_allowed", title: "sign_in_not_allowed" } },
		});
	});

	it("dispatches nothing without one", () => {
		const { result, dispatched } = run(null);

		expect(result).toBeNull();
		expect(dispatched).toHaveLength(0);
	});
});
