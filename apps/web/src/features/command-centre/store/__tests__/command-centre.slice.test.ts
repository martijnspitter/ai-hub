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

	it("opens directly in a view, with the text", () => {
		const opened = commandCentreReducer(
			initial,
			commandCentreChanged({ panel: "search", view: "search", query: "in:#dev" }),
		);
		expect(opened).toMatchObject({
			panel: "search",
			query: "in:#dev",
			stack: [{ view: "search", accessory: null }],
		});
	});

	it("Esc closes from a view the command centre opened straight into", () => {
		let state = commandCentreReducer(
			initial,
			commandCentreChanged({ panel: "search", view: "search" }),
		);
		state = commandCentreReducer(state, commandCentreChanged({ escape: true }));
		expect(state).toMatchObject({ panel: null, stack: [] });
	});

	it("pushes a view carrying the text over, and Esc pops it before closing", () => {
		let state = commandCentreReducer(initial, commandCentreChanged({ panel: "search" }));
		state = commandCentreReducer(state, commandCentreChanged({ query: "mig" }));
		state = commandCentreReducer(state, commandCentreChanged({ push: { view: "search" } }));
		expect(state).toMatchObject({ query: "mig", stack: [{ view: "search" }] });

		state = commandCentreReducer(state, commandCentreChanged({ query: "migration" }));
		state = commandCentreReducer(state, commandCentreChanged({ escape: true }));
		expect(state).toMatchObject({ panel: "search", query: "migration", stack: [] });

		state = commandCentreReducer(state, commandCentreChanged({ escape: true }));
		expect(state).toMatchObject({ panel: null, query: "", stack: [] });
	});

	it("keeps the accessory option of the view on top, and forgets what was highlighted when the view changes", () => {
		let state = commandCentreReducer(
			initial,
			commandCentreChanged({ panel: "search", view: "search" }),
		);
		state = commandCentreReducer(
			state,
			commandCentreChanged({ accessory: "direct", highlighted: "t1", actions: true }),
		);
		expect(state).toMatchObject({
			stack: [{ view: "search", accessory: "direct" }],
			highlighted: "t1",
			actionsOpen: true,
		});
		state = commandCentreReducer(state, commandCentreChanged({ pop: true }));
		expect(state).toMatchObject({ stack: [], highlighted: null, actionsOpen: false });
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
