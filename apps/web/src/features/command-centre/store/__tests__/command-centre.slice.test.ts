import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import {
	commandCentreChanged,
	commandCentreReducer,
	maxRecents,
	recentRemembered,
} from "../command-centre.slice";

const initial = commandCentreReducer(undefined, { type: "init" });

describe("command centre slice", () => {
	it("opens a panel with an empty search and closes it again", () => {
		const searching = commandCentreReducer(initial, commandCentreChanged({ query: "inb" }));
		expect(searching.query).toBe("inb");

		const closed = commandCentreReducer(searching, commandCentreChanged({ panel: null }));
		expect(closed).toMatchObject({ panel: null, query: "" });

		const opened = commandCentreReducer(searching, commandCentreChanged({ panel: "search" }));
		expect(opened).toMatchObject({ panel: "search", query: "" });
	});

	it("keeps the latest recents first, once each, up to a limit", () => {
		let state = initial;
		for (const id of ["a", "b", "c", "a"]) {
			state = commandCentreReducer(state, recentRemembered(id));
		}
		expect(state.recents).toEqual(["a", "c", "b"]);

		for (let n = 0; n < 10; n++) {
			state = commandCentreReducer(state, recentRemembered(`x${n}`));
		}
		expect(state.recents).toHaveLength(maxRecents);
		expect(state.recents[0]).toBe("x9");
	});

	it("starts over when the person signs out", () => {
		const state = commandCentreReducer(initial, recentRemembered("a"));
		expect(commandCentreReducer(state, signedOut())).toEqual(initial);
	});
});
