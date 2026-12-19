import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import {
	addressedChanged,
	addressedOpened,
	addressedReducer,
	addressedRestored,
	selectAddressed,
} from "../addressed.slice";

const read = (state: ReturnType<typeof addressedReducer>, id: string) =>
	selectAddressed({ addressed: state }, id);
const initial = addressedReducer(undefined, { type: "init" });

describe("addressed slice", () => {
	it("knows nothing about a conversation that was not opened through an agent", () => {
		expect(read(initial, "spc_dm")).toBeUndefined();
	});

	it("keeps the agents a conversation was opened through, per conversation", () => {
		const state = addressedReducer(
			initial,
			addressedOpened({ conversationId: "spc_dm", handles: ["anna/agent"] }),
		);

		expect(read(state, "spc_dm")).toEqual(["anna/agent"]);
		expect(read(state, "spc_other")).toBeUndefined();
	});

	it("opening it again through the agent brings the chip back after it was removed", () => {
		let state = addressedReducer(
			initial,
			addressedOpened({ conversationId: "spc_dm", handles: ["anna/agent"] }),
		);
		state = addressedReducer(state, addressedChanged({ conversationId: "spc_dm", handles: [] }));
		expect(read(state, "spc_dm")).toEqual([]);

		state = addressedReducer(
			state,
			addressedOpened({ conversationId: "spc_dm", handles: ["anna/agent"] }),
		);
		expect(read(state, "spc_dm")).toEqual(["anna/agent"]);
	});

	it("a restore after a reload fills a gap but never undoes a removal", () => {
		const restored = addressedReducer(
			initial,
			addressedRestored({ conversationId: "spc_dm", handles: ["anna/agent"] }),
		);
		expect(read(restored, "spc_dm")).toEqual(["anna/agent"]);

		const removed = addressedReducer(
			restored,
			addressedChanged({ conversationId: "spc_dm", handles: [] }),
		);
		expect(
			read(
				addressedReducer(
					removed,
					addressedRestored({ conversationId: "spc_dm", handles: ["anna/agent"] }),
				),
				"spc_dm",
			),
		).toEqual([]);
	});

	it("forgets everything when you sign out", () => {
		const state = addressedReducer(
			initial,
			addressedOpened({ conversationId: "spc_dm", handles: ["anna/agent"] }),
		);

		expect(read(addressedReducer(state, signedOut()), "spc_dm")).toBeUndefined();
	});
});
