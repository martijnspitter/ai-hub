import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import {
	commandCentreChanged,
	commandCentreReducer,
	maxRecents,
	recentRemembered,
	resumeWindowMs,
} from "../command-centre.slice";

const initial = commandCentreReducer(undefined, { type: "init" });

describe("command centre slice", () => {
	it("opens a panel with an empty search and closes it again", () => {
		const searching = commandCentreReducer(initial, commandCentreChanged({ query: "inb" }));
		expect(searching.query).toBe("inb");

		const closed = commandCentreReducer(searching, commandCentreChanged({ panel: null }));
		expect(closed).toMatchObject({ panel: null, query: "inb" });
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

	it("a view opened straight into has the root under it: Esc goes back to the root, then closes (#687)", () => {
		let state = commandCentreReducer(
			initial,
			commandCentreChanged({ panel: "search", view: "search", query: "mig" }),
		);
		state = commandCentreReducer(state, commandCentreChanged({ escape: true }));
		expect(state).toMatchObject({ panel: "search", query: "", stack: [] });

		state = commandCentreReducer(state, commandCentreChanged({ escape: true }));
		expect(state).toMatchObject({ panel: null, query: "", stack: [] });
	});

	it("back goes one view down, to the root at most, and never closes (#687)", () => {
		let state = commandCentreReducer(
			initial,
			commandCentreChanged({ panel: "search", view: "search" }),
		);
		state = commandCentreReducer(state, commandCentreChanged({ back: true }));
		expect(state).toMatchObject({ panel: "search", stack: [] });

		state = commandCentreReducer(state, commandCentreChanged({ back: true }));
		expect(state).toMatchObject({ panel: "search", stack: [] });
	});

	it("pushes a view carrying the text over; Esc goes back to the text the root had, then closes", () => {
		let state = commandCentreReducer(initial, commandCentreChanged({ panel: "search" }));
		state = commandCentreReducer(state, commandCentreChanged({ query: "mig" }));
		state = commandCentreReducer(state, commandCentreChanged({ push: { view: "search" } }));
		expect(state).toMatchObject({ query: "mig", stack: [{ view: "search" }] });

		state = commandCentreReducer(state, commandCentreChanged({ query: "migration" }));
		state = commandCentreReducer(state, commandCentreChanged({ escape: true }));
		expect(state).toMatchObject({ panel: "search", query: "mig", stack: [] });

		state = commandCentreReducer(state, commandCentreChanged({ escape: true }));
		expect(state).toMatchObject({ panel: null, query: "", stack: [] });
	});

	describe("resuming where the person left off (#648)", () => {
		const resumable = ["search", "chat.direct"];
		const at = (now: number) => ({ at: now, resumable });
		const open = (state: typeof initial, now: number, rest = {}) =>
			commandCentreReducer(state, commandCentreChanged({ panel: "search", ...at(now), ...rest }));
		const close = (state: typeof initial, now: number, rest = {}) =>
			commandCentreReducer(state, commandCentreChanged({ panel: null, ...at(now), ...rest }));
		/** Search, a query, the "where" choice and a highlighted row, closed at t=1000. */
		const leftInSearch = () => {
			let state = open(initial, 0);
			state = commandCentreReducer(state, commandCentreChanged({ push: { view: "search" } }));
			state = commandCentreReducer(
				state,
				commandCentreChanged({
					query: "migration in:#dev",
					accessory: "direct",
					highlighted: "t2",
				}),
			);
			return close(state, 1000);
		};

		it("closing keeps the stack, the text and the highlight; opening restores them", () => {
			const closed = leftInSearch();
			expect(closed).toMatchObject({
				panel: null,
				query: "migration in:#dev",
				highlighted: "t2",
				stack: [{ view: "search", accessory: "direct" }],
			});

			expect(open(closed, 1000 + resumeWindowMs)).toMatchObject({
				panel: "search",
				query: "migration in:#dev",
				highlighted: "t2",
				stack: [{ view: "search", accessory: "direct" }],
			});
		});

		it("search opened with / and closed by clicking outside resumes in search, and Esc reaches the root (#687)", () => {
			let state = open(initial, 0, { view: "search" });
			state = commandCentreReducer(
				state,
				commandCentreChanged({ query: "mig", highlighted: "t1" }),
			);
			state = close(state, 10);
			const resumed = open(state, 20);
			expect(resumed).toMatchObject({
				query: "mig",
				highlighted: "t1",
				stack: [{ view: "search" }],
			});
			const atRoot = commandCentreReducer(resumed, commandCentreChanged({ escape: true }));
			expect(atRoot).toMatchObject({ panel: "search", query: "", stack: [] });
		});

		it("starts at the root after more than 90 seconds closed", () => {
			const reopened = open(leftInSearch(), 1000 + resumeWindowMs + 1);
			expect(reopened).toMatchObject({ panel: "search", query: "", stack: [], highlighted: null });
		});

		it("starts at the root after an item ran and closed it", () => {
			const closed = close(open(leftInSearch(), 2000), 3000, { reset: true });
			expect(open(closed, 3500)).toMatchObject({ query: "", stack: [], highlighted: null });
		});

		it("resumes an explicit view that is on top, and starts fresh in it otherwise", () => {
			const resumed = open(leftInSearch(), 2000, { view: "search" });
			expect(resumed).toMatchObject({
				query: "migration in:#dev",
				highlighted: "t2",
				stack: [{ view: "search", accessory: "direct" }],
			});

			const fresh = open(leftInSearch(), 2000, { view: "chat.direct" });
			expect(fresh).toMatchObject({
				query: "",
				highlighted: null,
				stack: [{ view: "chat.direct", accessory: null }],
			});
		});

		it("a deep link's own query replaces the remembered one", () => {
			const linked = open(leftInSearch(), 2000, { view: "search", query: "release" });
			expect(linked).toMatchObject({
				query: "release",
				highlighted: null,
				stack: [{ view: "search" }],
			});
		});

		it("drops views that read what is on screen, from the top down, to the root when none is left", () => {
			let state = open(initial, 0);
			state = commandCentreReducer(state, commandCentreChanged({ push: { view: "search" } }));
			state = commandCentreReducer(
				state,
				commandCentreChanged({ push: { view: "references.linkIssue" }, highlighted: "x" }),
			);
			state = commandCentreReducer(state, commandCentreChanged({ query: "ENG" }));
			const closed = close(state, 10);
			// The view left on top is dropped, and with it its text: search gets back the text it had.
			expect(open(closed, 20)).toMatchObject({
				stack: [{ view: "search" }],
				query: "",
				highlighted: null,
			});

			const onlyBound = close(
				commandCentreReducer(
					open(initial, 0),
					commandCentreChanged({ push: { view: "references.linkIssue" } }),
				),
				10,
			);
			expect(open(onlyBound, 20)).toMatchObject({ stack: [] });
		});

		it("an explicit context-bound view starts fresh, never resumed", () => {
			const closed = close(
				commandCentreReducer(
					open(initial, 0),
					commandCentreChanged({ push: { view: "references.linkIssue" }, query: "ENG" }),
				),
				10,
			);
			expect(open(closed, 20, { view: "references.linkIssue" })).toMatchObject({
				query: "",
				stack: [{ view: "references.linkIssue" }],
			});
		});

		it("the keyboard help closing doesn't touch what was remembered", () => {
			const toHelp = commandCentreReducer(
				leftInSearch(),
				commandCentreChanged({ panel: "help", at: 1500 }),
			);
			const closedHelp = commandCentreReducer(
				toHelp,
				commandCentreChanged({ panel: null, at: 1600 }),
			);
			expect(open(closedHelp, 1700)).toMatchObject({ stack: [{ view: "search" }] });
		});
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
		state = commandCentreReducer(state, commandCentreChanged({ back: true }));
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
