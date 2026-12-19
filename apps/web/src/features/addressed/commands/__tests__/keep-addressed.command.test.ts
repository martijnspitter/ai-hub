import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { createKeepAddressedHandler, KeepAddressedCommand } from "../keep-addressed.command";

describe("KeepAddressedCommand handler", () => {
	it("keeps the handles for the tab and dispatches nothing", () => {
		const saved: Array<[string, readonly string[]]> = [];
		const dispatched: UnknownAction[] = [];

		void createKeepAddressedHandler({
			load: () => [],
			save: (id, handles) => void saved.push([id, handles]),
		})(KeepAddressedCommand({ conversationId: "spc_dm", handles: ["anna/agent"] }), {
			dispatch: (action) => dispatched.push(action),
		});

		expect(saved).toEqual([["spc_dm", ["anna/agent"]]]);
		expect(dispatched).toEqual([]);
	});
});
