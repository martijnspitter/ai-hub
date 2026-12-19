import type { UnknownAction } from "@reduxjs/toolkit";
import { describe, expect, it } from "vitest";
import { addressedRestored } from "../../store/addressed.slice";
import {
	createRestoreAddressedHandler,
	RestoreAddressedCommand,
} from "../restore-addressed.command";

describe("RestoreAddressedCommand handler", () => {
	const run = (kept: readonly string[]) => {
		const dispatched: UnknownAction[] = [];
		void createRestoreAddressedHandler({ load: () => kept, save: () => {} })(
			RestoreAddressedCommand({ conversationId: "spc_dm" }),
			{ dispatch: (action) => dispatched.push(action) },
		);
		return dispatched;
	};

	it("brings the kept handles back in one dispatch", () => {
		expect(run(["anna/agent"])).toEqual([
			addressedRestored({ conversationId: "spc_dm", handles: ["anna/agent"] }),
		]);
	});

	it("dispatches nothing when nothing was kept", () => {
		expect(run([])).toEqual([]);
	});
});
